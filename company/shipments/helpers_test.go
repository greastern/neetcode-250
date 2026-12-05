package shipments

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// startTicket skips a ticket's tests until you flip its constant to true.
// Flipping it is the first commit on your ticket branch: you should see the test fail.
func startTicket(t *testing.T, started bool, id string) {
	t.Helper()
	if !started {
		t.Skipf("%s not started: set its constant to true at the top of its test file", id)
	}
}

func do(t *testing.T, h http.Handler, method, path string, body any, headers ...string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return v
}

func seeded(n int) (*Store, http.Handler) {
	s := NewStore()
	for i := 0; i < n; i++ {
		s.Create("NWK", "CHI", 100)
	}
	return s, NewHandler(s)
}
