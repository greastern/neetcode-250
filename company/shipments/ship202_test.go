package shipments

import "testing"

// SHIP-202: dispatchers want to find shipments by destination prefix, e.g. "CH" finds CHI
// and CHS. Add Store.SearchByDestination(prefix string) []Shipment (creation order) and
// GET /shipments?dest=CH. Start simple (strings.HasPrefix); then answer in the PR: when
// would a trie be worth it here, and what would it cost?
const ship202Started = false

func TestSHIP202_SearchByDestinationPrefix(t *testing.T) {
	startTicket(t, ship202Started, "SHIP-202")
	s := NewStore()
	for _, d := range []string{"CHI", "ATL", "CHS", "DFW", "CHI"} {
		s.Create("NWK", d, 10)
	}
	got := searchIDs(s, "CH")
	want := []string{"shp_0001", "shp_0003", "shp_0005"}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	if len(searchIDs(s, "ZZ")) != 0 {
		t.Fatal("no match should give an empty result")
	}
}
