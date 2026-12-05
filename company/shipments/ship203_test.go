package shipments

import (
	"net/http"
	"testing"
)

// SHIP-203: clients retry POSTs when the network blips, which creates duplicate shipments.
// Support an Idempotency-Key header: the same key + same body within 24h returns the
// original 201 response and creates nothing new. Same key + different body returns 422.
const ship203Started = false

func TestSHIP203_SameKeyReturnsSameShipment(t *testing.T) {
	startTicket(t, ship203Started, "SHIP-203")
	s, h := seeded(0)
	body := map[string]any{"origin": "NWK", "destination": "CHI", "weightKg": 100}
	first := do(t, h, "POST", "/shipments", body, "Idempotency-Key", "abc-123")
	second := do(t, h, "POST", "/shipments", body, "Idempotency-Key", "abc-123")
	if first.Code != http.StatusCreated || second.Code != http.StatusCreated {
		t.Fatalf("codes %d, %d", first.Code, second.Code)
	}
	if decode[Shipment](t, first).ID != decode[Shipment](t, second).ID || s.Count() != 1 {
		t.Fatalf("retry created a duplicate: count=%d", s.Count())
	}
}

func TestSHIP203_SameKeyDifferentBodyIs422(t *testing.T) {
	startTicket(t, ship203Started, "SHIP-203")
	_, h := seeded(0)
	do(t, h, "POST", "/shipments", map[string]any{"origin": "NWK", "destination": "CHI", "weightKg": 100}, "Idempotency-Key", "k1")
	rec := do(t, h, "POST", "/shipments", map[string]any{"origin": "NWK", "destination": "ATL", "weightKg": 100}, "Idempotency-Key", "k1")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("want 422, got %d", rec.Code)
	}
}

func TestSHIP203_NoKeyStillCreatesEachTime(t *testing.T) {
	startTicket(t, ship203Started, "SHIP-203")
	s, h := seeded(0)
	body := map[string]any{"origin": "NWK", "destination": "CHI", "weightKg": 100}
	do(t, h, "POST", "/shipments", body)
	do(t, h, "POST", "/shipments", body)
	if s.Count() != 2 {
		t.Fatalf("count = %d, want 2", s.Count())
	}
}
