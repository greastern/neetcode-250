// Package notify is SHIP-402: when a shipment changes status, POST a webhook to the customer.
// Customer endpoints are flaky. Deliver with a pool of workers, retry failures with
// exponential backoff, and stop cleanly when the context is cancelled.
package notify

import (
	"context"
	"time"
)

// Event is one webhook to deliver.
type Event struct {
	ShipmentID string
	Status     string
	URL        string
}

// Dispatcher delivers events.
type Dispatcher struct {
	Workers    int                                      // how many deliveries run at once
	MaxRetries int                                      // retries after the first attempt
	Send       func(ctx context.Context, e Event) error // does the HTTP call
	Backoff    func(attempt int) time.Duration          // wait before retry n (1-based)
}

// Stats reports what happened.
type Stats struct {
	Delivered int
	Failed    int // gave up after MaxRetries
}

// Run reads events until the channel closes or ctx is cancelled, delivering them with
// d.Workers goroutines, and returns when every worker has stopped. On cancel, stop starting
// new work and return promptly (don't sleep through a backoff).
func (d *Dispatcher) Run(ctx context.Context, events <-chan Event) Stats {
	// TODO: implement
	return Stats{}
}
