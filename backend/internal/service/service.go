// Package service is the business-logic layer. It depends only on repository
// interfaces (declared here) and domain types — never on HTTP or SQL. The
// transport layer calls into these services; main.go injects the concrete
// PostgreSQL repositories.
package service

import "strings"

// Pagination defaults and bounds applied by list endpoints.
const (
	DefaultLimit = 20
	MaxLimit     = 200
)

// clampLimit normalizes a requested page size into [1, MaxLimit].
func clampLimit(limit int) int {
	if limit <= 0 {
		return DefaultLimit
	}
	if limit > MaxLimit {
		return MaxLimit
	}
	return limit
}

// clampOffset ensures a non-negative offset.
func clampOffset(offset int) int {
	if offset < 0 {
		return 0
	}
	return offset
}

// trimPtr trims surrounding whitespace and returns nil for empty strings, so
// optional text fields are stored as SQL NULL rather than "".
func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}
