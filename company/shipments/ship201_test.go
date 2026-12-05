package shipments

import (
	"net/http"
	"testing"
)

// SHIP-201: only legal status moves are allowed. Illegal ones return 409 Conflict and
// leave the shipment unchanged. Unknown status strings return 400.
//
//	CREATED    -> IN_TRANSIT | CANCELLED
//	IN_TRANSIT -> DELIVERED
//	DELIVERED, CANCELLED -> (nothing; final)
const ship201Started = false

func TestSHIP201_StatusTransitions(t *testing.T) {
	startTicket(t, ship201Started, "SHIP-201")
	cases := []struct {
		path []Status // moves applied in order; the last one is checked
		want int
	}{
		{[]Status{StatusInTransit}, http.StatusOK},
		{[]Status{StatusCancelled}, http.StatusOK},
		{[]Status{StatusInTransit, StatusDelivered}, http.StatusOK},
		{[]Status{StatusDelivered}, http.StatusConflict},
		{[]Status{StatusInTransit, StatusCreated}, http.StatusConflict},
		{[]Status{StatusInTransit, StatusDelivered, StatusCancelled}, http.StatusConflict},
		{[]Status{"TELEPORTED"}, http.StatusBadRequest},
	}
	for _, c := range cases {
		_, h := seeded(1)
		var code int
		for _, st := range c.path {
			code = do(t, h, "PATCH", "/shipments/shp_0001/status", map[string]any{"status": st}).Code
		}
		if code != c.want {
			t.Errorf("moves %v: last status %d, want %d", c.path, code, c.want)
		}
	}
}

func TestSHIP201_RejectedMoveLeavesShipmentUnchanged(t *testing.T) {
	startTicket(t, ship201Started, "SHIP-201")
	s, h := seeded(1)
	do(t, h, "PATCH", "/shipments/shp_0001/status", map[string]any{"status": StatusDelivered})
	if sh, _ := s.Get("shp_0001"); sh.Status != StatusCreated {
		t.Fatalf("status changed to %s after a rejected move", sh.Status)
	}
}
