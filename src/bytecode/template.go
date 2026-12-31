package bytecode

import (
	"fmt"
	"monkey-go/src/types"
	"slices"
)

// Instances maps checked use-site signatures to precompiled functions.
// An owner-bound member keeps the original template's captures and identity.
type Template struct {
	Display   string
	Captures  []uint32
	Signature *types.Type
	Parent    uint32 // one-based
	Owner     *types.Type
	Instances map[types.ID]uint32
}

func (p *Program) validateTemplates() error {
	if len(p.Templates) > MaxSlots {
		return fmt.Errorf("generic template table limit exceeded")
	}
	for i, t := range p.Templates {
		if len(t.Captures) > MaxSlots {
			return fmt.Errorf("template capture limit exceeded")
		}
		if err := p.validateOwner(i, t); err != nil {
			return err
		}
		if err := p.validateDispatch(uint32(i), t); err != nil {
			return err
		}
	}
	return nil
}

func (p *Program) validateDispatch(template uint32, t Template) error {
	for key, index := range t.Instances {
		if err := p.validateInstance(template, key, index); err != nil {
			return err
		}
	}
	return nil
}

func (t Template) validSignature() bool {
	if t.Signature == nil {
		return t.Parent == 0 && len(t.Instances) == 0
	}
	return t.Signature.Kind() == types.Quantified && types.Concrete(t.Signature)
}

func (p *Program) validateOwner(i int, t Template) error {
	if !t.validSignature() {
		return fmt.Errorf("invalid template signature")
	}
	if t.Parent == 0 {
		if t.Owner != nil {
			return fmt.Errorf("missing parent template")
		}
		return nil
	}
	if t.Parent > uint32(i) {
		return fmt.Errorf("invalid parent template")
	}
	parent := p.Templates[t.Parent-1]
	if parent.Parent != 0 || !slices.Equal(parent.Captures, t.Captures) {
		return fmt.Errorf("incompatible parent template")
	}
	_, err := types.BindMemberSpecialization(parent.Signature, t.Signature, t.Owner)
	return err
}

func (p *Program) validateInstance(template uint32, key types.ID, index uint32) error {
	if uint64(index) >= uint64(len(p.Functions)) {
		return fmt.Errorf("invalid generic function index")
	}
	fn := p.Functions[index]
	if fn.Template != template+1 || fn.Signature.ID() != key {
		return fmt.Errorf("invalid generic dispatch target")
	}
	_, err := types.BindSpecialization(p.Templates[template].Signature, fn.Signature)
	return err
}
