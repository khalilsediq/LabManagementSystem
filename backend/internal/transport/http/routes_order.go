package http

// Orders/transactions, result entry and reporting transport surface.
// Phase 0 ships an empty surface; Phase 1 implements the handlers below.

type orderService interface{}
type resultService interface{}
type reportService interface{}

func (s *Server) registerOrderRoutes() {
	// Implemented in Phase 1 (order_handler.go, result_handler.go, report_handler.go).
}
