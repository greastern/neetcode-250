// Package shipments is a small freight-tracking service: create shipments, list them,
// look one up, and move it through its statuses. It's the codebase for your tickets —
// see TICKETS.md. Treat it like a real job: branch per ticket, tests first, small PRs.
package shipments

import "time"

// Status is where a shipment is in its life.
type Status string

const (
	StatusCreated   Status = "CREATED"
	StatusInTransit Status = "IN_TRANSIT"
	StatusDelivered Status = "DELIVERED"
	StatusCancelled Status = "CANCELLED"
)

// Shipment is one load moving from an origin hub to a destination hub.
type Shipment struct {
	ID          string    `json:"id"`
	Origin      string    `json:"origin"`
	Destination string    `json:"destination"`
	WeightKg    float64   `json:"weightKg"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}
