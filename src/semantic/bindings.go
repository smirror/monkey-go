package semantic

import "monkey-go/src/ast"

type declaration struct {
	name      *ast.Identifier
	kind      BindingKind
	mutable   bool
	recursive bool
}

func (r *resolver) declare(d declaration, ctx context) BindingID {
	owner := ctx.scope.owner(d.name.Symbol())
	frame := r.result.Frames[owner.info.Frame]
	if owner.info.Kind == ArgumentScope && r.markCandidateBoundary(frame.ID) {
		r.errorAt(d.name.Span(), "argument declaration requires a resolved evaluation mode")
	}
	kind := d.kind
	if kind == LocalBinding && owner.info.ID == rootScopeID {
		kind = GlobalBinding
	}
	r.state.ids.binding++
	id := r.state.ids.binding
	binding := Binding{
		ID: id, Symbol: d.name.Symbol(), Span: d.name.Span(), Kind: kind,
		Scope: owner.info.ID, Frame: frame.ID, Slot: frame.Slots,
		Mutable: d.mutable, ByName: d.name.ByName, Recursive: d.recursive,
	}
	frame.Slots++
	owner.names[binding.Symbol] = id
	r.result.Bindings[id] = binding
	r.result.Declarations[d.name] = id
	return id
}

func (r *resolver) let(node *ast.LetStatement, ctx context) {
	if node.AssociatedType != nil {
		root := false
		for _, stmt := range r.result.Program.Statements {
			if stmt == node {
				root = true
				break
			}
		}
		if !root {
			r.errorAt(node.Span(), "associated declaration must be at the top level")
			return
		}
		r.typeSyntax(node.AssociatedType, ctx)
	}
	r.typeSyntax(node.Name.Annotation, ctx)
	d := declaration{name: node.Name, kind: LocalBinding, mutable: node.Mutable && !node.Constant}
	if node.Constant {
		if _, macro := node.Value.(*ast.MacroLiteral); macro {
			r.errorAt(node.Value.Span(), "macro declarations are not allowed in a constant expression")
			return
		}
		r.expression(node.Value, ctx)
		r.declare(d, ctx)
		return
	}
	if fn, ok := node.Value.(*ast.FunctionLiteral); ok {
		d.recursive = true
		id := r.declare(d, ctx)
		r.recordSignature(id, r.functionSignature(fn))
		r.recordAnnotatedSignature(id, node.Name.Annotation)
		r.function(fn, ctx)
		return
	}
	r.expression(node.Value, ctx)
	if r.isModuleImport(node.Value) {
		d.kind = ModuleBinding
	}
	id := r.declare(d, ctx)
	r.recordSignature(id, r.callableSignature(node.Value))
	r.recordAnnotatedSignature(id, node.Name.Annotation)
}

func (r *resolver) recordSignature(id BindingID, sig signature) {
	if !r.result.Bindings[id].Mutable && sig.known {
		r.state.signatures[id] = sig
	}
}

func (r *resolver) lookup(name *ast.Identifier, ctx context) BindingID {
	if name.ModuleImport {
		return r.state.builtins["import"]
	}
	id, found := ctx.scope.resolve(name.Symbol())
	if found {
		if id == 0 {
			r.errorAt(name.Span(), "path-dependent binding: %s", name.Value)
		}
		return id
	}
	if name.Value == "import" {
		r.errorAt(name.Span(), ast.ImportMigration)
		return 0
	}
	if id = r.state.builtins[name.Value]; id != 0 {
		return id
	}
	if name == ctx.spacedTypeArgument {
		r.errorAt(name.Span(), "identifier not found: %s; for a generic call remove the space before '<' (a space starts a comparison)", name.Value)
		return 0
	}
	r.errorAt(name.Span(), "identifier not found: %s", name.Value)
	return 0
}

func (r *resolver) reference(name *ast.Identifier, use Use, ctx context) {
	id := r.lookup(name, ctx)
	if id == 0 {
		return
	}
	b := r.result.Bindings[id]
	if ctx.contract && b.Kind != ParameterBinding {
		r.errorAt(name.Span(), "contract cannot reference %s outside its parameters", name.Value)
		return
	}
	if use != Read && !b.Mutable {
		r.errorAt(name.Span(), "cannot assign to immutable binding: %s", name.Value)
	}
	access := r.access(b, ctx.scope.info.Frame)
	r.result.References[name] = Reference{Binding: id, Access: access, Use: use}
}

func (r *resolver) access(b Binding, frame FrameID) Access {
	if b.Kind == BuiltinBinding {
		return BuiltinAccess
	}
	if b.Frame != frame {
		r.capture(b, frame)
		return CaptureAccess
	}
	switch b.Kind {
	case GlobalBinding:
		return GlobalAccess
	case ModuleBinding:
		return ModuleAccess
	default:
		return LocalAccess
	}
}

// Each intermediate closure must forward a cell/value to nested closures,
// even when it never reads that name itself.
func (r *resolver) capture(b Binding, frame FrameID) {
	for frame != b.Frame && frame != 0 {
		f := r.result.Frames[frame]
		capture := Capture{Binding: b.ID, ByCell: b.Mutable || b.Recursive || b.ByName}
		f.Captures[b.ID] = capture
		frame = f.Parent
	}
}

func (r *resolver) isModuleImport(expr ast.Expression) bool {
	call, ok := expr.(*ast.CallExpression)
	if !ok {
		return false
	}
	name, ok := call.Function.(*ast.Identifier)
	if !ok {
		return false
	}
	binding := r.result.Bindings[r.result.References[name].Binding]
	return binding.Kind == BuiltinBinding && binding.Symbol.Name == "import"
}
