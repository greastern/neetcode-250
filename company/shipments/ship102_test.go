package shipments

import (
	"net/http"
	"testing"
)

// SHIP-102: unknown IDs should be a 404, not a 500.
const ship102Started = false

func TestSHIP102_UnknownIDIs404(t *testing.T) {
	startTicket(t, ship102Started, "SHIP-102")
	_, h := seeded(1)
	if rec := do(t, h, "GET", "/shipments/shp_9999", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", rec.Code, rec.Body)
	}
}
