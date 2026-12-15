package engine

import (
	"monkey-go/src/token"
	"monkey-go/src/typecheck"
)

// AnalyzeModule checks a root-relative import using the normal export rules.
// Accepted dependencies and identities stay pinned to this session. Use a
// fresh session after changing the source provider's contents.
func (s *TypeSession) AnalyzeModule(path string) *typecheck.Result {
	if s.modules == nil {
		*s = *NewTypeSession()
	}
	staged := s.modules.stage()
	layout, reports := staged.importer("")(path, token.Span{})
	if len(reports) > 0 {
		return &typecheck.Result{Diagnostics: reports}
	}
	s.modules = staged
	return staged.plans[modulePath(layout.ModulePath())].checked
}
