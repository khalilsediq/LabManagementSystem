package domain

import (
	"time"

	"github.com/google/uuid"
)

// Order (a.k.a. transaction / visit) lifecycle states.
const (
	OrderStatusOrdered    = "ordered"
	OrderStatusCollected  = "collected"
	OrderStatusInProgress = "in_progress"
	OrderStatusCompleted  = "completed"
	OrderStatusCancelled  = "cancelled"
)

// ValidOrderStatus reports whether s is an accepted Order.Status.
func ValidOrderStatus(s string) bool {
	switch s {
	case OrderStatusOrdered, OrderStatusCollected, OrderStatusInProgress, OrderStatusCompleted, OrderStatusCancelled:
		return true
	default:
		return false
	}
}

// Per-line-item states.
const (
	OrderTestStatusPending   = "pending"
	OrderTestStatusResulted  = "resulted"
	OrderTestStatusCancelled = "cancelled"
)

// Order represents a single patient visit/transaction. Results are tied to the
// order's line items (OrderTest), never directly to the patient, so a repeat
// visit is a brand-new Order with its own independent results.
type Order struct {
	ID               uuid.UUID `json:"id"`
	Accession        string    `json:"accession"` // human-friendly visit number, DB-generated
	PatientID        uuid.UUID `json:"patient_id"`
	Status           string    `json:"status"`
	OrderedAt        time.Time `json:"ordered_at"`
	OrderingProvider *string   `json:"ordering_provider"`
	Note             *string   `json:"note"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	// Populated on detail reads.
	Patient *Patient    `json:"patient,omitempty"`
	Items   []OrderTest `json:"items,omitempty"`
}

// OrderTest is one test requested within an Order. It is the anchor that a
// Result attaches to.
type OrderTest struct {
	ID        uuid.UUID  `json:"id"`
	OrderID   uuid.UUID  `json:"order_id"`
	TestID    uuid.UUID  `json:"test_id"`
	PanelID   *uuid.UUID `json:"panel_id"` // set when the test entered via a panel
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	// Joined from the test catalog for convenience.
	TestCode      string  `json:"test_code"`
	TestName      string  `json:"test_name"`
	Unit          *string `json:"unit"`
	ResultType    string  `json:"result_type"`
	DecimalPlaces int     `json:"decimal_places"`

	// Populated when a result exists.
	Result *Result `json:"result,omitempty"`
}
