// Command shipmentsd runs the shipments API locally with a little seed data.
//
//	go run ./company/shipments/cmd/shipmentsd
//	curl -s localhost:8080/shipments?limit=2 | jq
package main

import (
	"log"
	"net/http"

	"gym/company/shipments"
)

func main() {
	store := shipments.NewStore()
	for _, s := range [][2]string{{"NWK", "CHI"}, {"NWK", "ATL"}, {"BDL", "CHI"}, {"JFK", "DFW"}, {"BDL", "CHS"}} {
		store.Create(s[0], s[1], 1200)
	}
	log.Println("shipments API on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", shipments.NewHandler(store)))
}
