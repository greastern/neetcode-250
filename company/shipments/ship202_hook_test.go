package shipments

// searchIDs is the seam the SHIP-202 test calls. When you add Store.SearchByDestination,
// replace the body with:
//
//	var ids []string
//	for _, sh := range s.SearchByDestination(prefix) { ids = append(ids, sh.ID) }
//	return ids
func searchIDs(s *Store, prefix string) []string {
	_, _ = s, prefix
	return nil
}
