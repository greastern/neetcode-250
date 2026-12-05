package shipments

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// ErrNotFound is returned when no shipment has the requested ID.
var ErrNotFound = errors.New("shipment not found")

// Store keeps shipments in memory, in creation order. It is used by many HTTP requests
// at once, so every method must hold the lock while touching the maps and slices.
type Store struct {
	mu     sync.RWMutex
	byID   map[string]*Shipment
	order  []string
	nextID int
	now    func() time.Time
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{byID: map[string]*Shipment{}, now: time.Now}
}

// Create saves a new shipment in the CREATED status and returns it with its ID set.
func (s *Store) Create(origin, destination string, weightKg float64) Shipment {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	sh := &Shipment{
		ID:          fmt.Sprintf("shp_%04d", s.nextID),
		Origin:      origin,
		Destination: destination,
		WeightKg:    weightKg,
		Status:      StatusCreated,
		CreatedAt:   s.now(),
	}
	s.byID[sh.ID] = sh
	s.order = append(s.order, sh.ID)
	return *sh
}

// Get returns the shipment with the given ID, or ErrNotFound.
func (s *Store) Get(id string) (Shipment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sh, ok := s.byID[id]
	if !ok {
		return Shipment{}, fmt.Errorf("get %q: %w", id, ErrNotFound)
	}
	return *sh, nil
}

// List returns up to limit shipments starting at offset, in creation order.
func (s *Store) List(offset, limit int) []Shipment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if offset > 0 {
		offset++ // skip the last item of the previous page
	}
	out := []Shipment{}
	for i := offset; i < len(s.order) && len(out) < limit; i++ {
		out = append(out, *s.byID[s.order[i]])
	}
	return out
}

// Count returns how many shipments exist.
func (s *Store) Count() int {
	return len(s.order)
}

// UpdateStatus moves a shipment to a new status.
func (s *Store) UpdateStatus(id string, to Status) (Shipment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sh, ok := s.byID[id]
	if !ok {
		return Shipment{}, fmt.Errorf("update %q: %w", id, ErrNotFound)
	}
	sh.Status = to
	return *sh, nil
}
