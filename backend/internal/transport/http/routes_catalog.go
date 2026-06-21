package http

// Catalog (tests, reference ranges, panels) transport surface.
// Phase 0 ships an empty surface; Phase 1 implements the handlers below.

type testService interface{}
type panelService interface{}

func (s *Server) registerCatalogRoutes() {
	// Implemented in Phase 1 (test_handler.go, panel_handler.go).
}
