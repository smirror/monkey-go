package engine

import "testing"

func editSurfacePlans(t *testing.T, files map[string]string) map[modulePath]*checkedModule {
	t.Helper()
	s := NewTypeSessionWithModules(editOptions(files))
	if root := s.Analyze("main.mk", files["main.mk"]); len(root.Diagnostics) != 0 {
		t.Fatal(root.Diagnostics)
	}
	return s.modules.plans
}

func TestEditSurfaceBodyChanges(t *testing.T) {
	old := editSurfacePlans(t, editProject("none"))
	for _, edit := range []string{"none", "leaf", "shared"} {
		next := editSurfacePlans(t, editProject(edit))
		for _, name := range []modulePath{"leaf.mk", "shared.mk", "left.mk", "right.mk"} {
			if !sameEditSurface(old[name], next[name]) {
				t.Errorf("%s: rejected %s", edit, name)
			}
		}
	}
	if sameEditSurface(old["left.mk"], old["right.mk"]) {
		t.Error("matched different module paths")
	}
}

func editSurfacePlan(t *testing.T, source string) *checkedModule {
	t.Helper()
	return editSurfacePlans(t, map[string]string{
		"main.mk": `import lib as l; 42`,
		"lib.mk":  source,
		"dep.mk":  `fn f()->i64 {1}; {"f":f}`,
	})["lib.mk"]
}

func TestEditSurfaceLayout(t *testing.T) {
	const funcs = `fn f()->i64 {1}; fn g()->i64 {2}; `
	const exports = `{"f":f,"g":g}`
	old := editSurfacePlan(t, funcs+exports)
	for _, source := range []string{
		`fn f(x:String)->i64 {1}; fn g()->i64 {2}; ` + exports,
		funcs + `{"g":g,"f":f}`,
		funcs + `{"f":f}`,
	} {
		next := editSurfacePlan(t, source)
		if !editSurfaceEligible(next) || sameEditSurface(old, next) {
			t.Errorf("expected eligible but distinct surface: %s", source)
		}
	}
}

func TestEditSurfaceUnsupported(t *testing.T) {
	const direct = `fn f()->i64 {1}; {"f":f}`
	for name, source := range map[string]string{
		"alias":         `fn f()->i64 {1}; fn g()->i64 {2}; {"f":g}`,
		"binding alias": `fn g()->i64 {1}; let f=g; {"f":f}`,
		"reexport":      `import dep as d; {"f":d.f}`,
		"generic":       `fn f<T>(x:T)->T {x}; {"f":f}`,
		"lazy":          `fn f(lazy x:i64)->i64 {x}; {"f":f}`,
		"constant":      `const n=1; ` + direct,
		"global":        `let n=1; ` + direct,
		"mutable":       `let mut n=1; ` + direct,
		"type":          `struct Box{x:i64}; fn f()->i64 {1}; {"f":f,"Box":Box}`,
		"nominal":       `struct Box{x:i64}; ` + direct,
	} {
		t.Run(name, func(t *testing.T) {
			plan := editSurfacePlan(t, source)
			if plan == nil {
				t.Fatal("missing checked plan")
			}
			requireIneligibleSurface(t, plan)
			if sameEditSurface(plan, plan) {
				t.Error("matched an unsupported plan")
			}
		})
	}
}

func TestEditSurfaceNil(t *testing.T) {
	plan := editSurfacePlan(t, `fn f()->i64 {1}; {"f":f}`)
	for _, missing := range []*checkedModule{nil, {}} {
		requireIneligibleSurface(t, missing)
		if sameEditSurface(missing, plan) || sameEditSurface(plan, missing) {
			t.Error("matched an incomplete plan")
		}
	}
}

func requireIneligibleSurface(t *testing.T, invalid *checkedModule) {
	t.Helper()
	if editSurfaceEligible(invalid) {
		t.Error("unexpectedly eligible plan")
	}
}
