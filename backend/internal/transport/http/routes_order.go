package http

// Orders/transactions, result entry and reporting transport surface.
// Service interfaces and handlers live in order_handler.go, result_handler.go and
// report_handler.go.
func (s *Server) registerOrderRoutes() {
	s.mux.HandleFunc("GET /api/orders", s.handleListOrders)
	s.mux.HandleFunc("POST /api/orders", s.handleCreateOrder)
	s.mux.HandleFunc("GET /api/orders/{id}", s.handleGetOrder)
	s.mux.HandleFunc("PUT /api/orders/{id}/status", s.handleUpdateOrderStatus)

	s.mux.HandleFunc("PUT /api/order-tests/{id}/result", s.handleEnterResult)

	s.mux.HandleFunc("GET /api/orders/{id}/report", s.handleGetReport)
	s.mux.HandleFunc("GET /api/orders/{id}/report.html", s.handleGetReportHTML)
}
