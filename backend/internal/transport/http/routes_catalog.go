package http

// Catalog transport surface: tests, reference ranges and panels.
// Service interfaces and handlers live in test_handler.go and panel_handler.go.
func (s *Server) registerCatalogRoutes() {
	s.mux.HandleFunc("GET /api/tests", s.handleListTests)
	s.mux.HandleFunc("POST /api/tests", s.handleCreateTest)
	s.mux.HandleFunc("GET /api/tests/{id}", s.handleGetTest)
	s.mux.HandleFunc("PUT /api/tests/{id}", s.handleUpdateTest)
	s.mux.HandleFunc("POST /api/tests/{id}/ranges", s.handleAddRange)
	s.mux.HandleFunc("PUT /api/tests/{id}/ranges/{rangeId}", s.handleUpdateRange)
	s.mux.HandleFunc("DELETE /api/tests/{id}/ranges/{rangeId}", s.handleDeleteRange)

	s.mux.HandleFunc("GET /api/panels", s.handleListPanels)
	s.mux.HandleFunc("POST /api/panels", s.handleCreatePanel)
	s.mux.HandleFunc("GET /api/panels/{id}", s.handleGetPanel)
	s.mux.HandleFunc("PUT /api/panels/{id}", s.handleUpdatePanel)
}
