package shipments

import (
	"net/http"
	"testing"
)

// Existing behaviour. These must keep passing on every ticket.

func TestCreateAndGet(t *testing.T) {
	_, h := seeded(0)
	rec := do(t, h, "POST", "/shipments", map[string]any{"origin": "NWK", "destination": "CHI", "weightKg": 500})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: status %d body %s", rec.Code, rec.Body)
	}
	created := decode[Shipment](t, rec)
	if created.ID == "" || created.Status != StatusCreated {
		t.Fatalf("unexpected shipment %+v", created)
	}
	rec = do(t, h, "GET", "/shipments/"+created.ID, nil)
	if rec.Code != http.StatusOK || decode[Shipment](t, rec).ID != created.ID {
		t.Fatalf("get: status %d body %s", rec.Code, rec.Body)
	}
}

func TestCreateValidates(t *testing.T) {
	_, h := seeded(0)
	rec := do(t, h, "POST", "/shipments", map[string]any{"origin": "NWK"})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

func TestListFirstPage(t *testing.T) {
	_, h := seeded(5)
	rec := do(t, h, "GET", "/shipments?page=1&limit=2", nil)
	body := decode[struct {
		Items []Shipment `json:"items"`
		Total int        `json:"total"`
	}](t, rec)
	if body.Total != 5 || len(body.Items) != 2 || body.Items[0].ID != "shp_0001" {
		t.Fatalf("unexpected first page: %+v", body)
	}
}
