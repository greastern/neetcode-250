// Package routing is SHIP-401: customers want an ETA. Given the network of hub-to-hub legs
// and their transit hours, find the fastest route.
package routing

// Leg is a one-way connection between hubs.
type Leg struct {
	From, To string
	Hours    int
}

// FastestRoute returns the total hours and the hubs visited (from ... to) on the fastest
// route. ok is false if to can't be reached. from == to is 0 hours, path [from].
func FastestRoute(legs []Leg, from, to string) (hours int, path []string, ok bool) {
	// TODO: implement (Dijkstra; keep a "previous hub" map to rebuild the path)
	return 0, nil, false
}
