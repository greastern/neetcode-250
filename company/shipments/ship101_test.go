package shipments

import "testing"

// SHIP-101: page 2 of the list skips a shipment.
const ship101Started = false

func TestSHIP101_SecondPageStartsWhereFirstEnded(t *testing.T) {
	startTicket(t, ship101Started, "SHIP-101")
	_, h := seeded(5)
	var seen []string
	for page := 1; page <= 3; page++ {
		rec := do(t, h, "GET", "/shipments?limit=2&page="+string(rune('0'+page)), nil)
		body := decode[struct {
			Items []Shipment `json:"items"`
		}](t, rec)
		for _, s := range body.Items {
			seen = append(seen, s.ID)
		}
	}
	want := []string{"shp_0001", "shp_0002", "shp_0003", "shp_0004", "shp_0005"}
	if len(seen) != len(want) {
		t.Fatalf("paging through all pages gave %v, want %v", seen, want)
	}
	for i := range want {
		if seen[i] != want[i] {
			t.Fatalf("paging through all pages gave %v, want %v", seen, want)
		}
	}
}
