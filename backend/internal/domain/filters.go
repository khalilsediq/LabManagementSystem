package domain

import "github.com/google/uuid"

// TestFilter parameterizes test-catalog listing.
type TestFilter struct {
	Search          string // matches code or name (case-insensitive)
	IncludeInactive bool
	Limit           int
	Offset          int
}

// PanelFilter parameterizes panel listing.
type PanelFilter struct {
	Search          string
	IncludeInactive bool
	Limit           int
	Offset          int
}

// OrderFilter parameterizes order listing.
type OrderFilter struct {
	PatientID *uuid.UUID
	Status    string
	Limit     int
	Offset    int
}

// ResultContext is a read model assembled by the repository for the service to
// flag a result: it bundles the order line item with everything needed to pick a
// reference range (patient sex/age, order date, the test and its ranges).
type ResultContext struct {
	OrderTest OrderTest
	Order     Order
	Patient   Patient
	Test      Test // includes ReferenceRanges
}
