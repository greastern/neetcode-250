package shipments

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// NewHandler wires the HTTP API:
//
//	POST  /shipments              {"origin","destination","weightKg"} -> 201 + shipment
//	GET   /shipments?page=&limit= -> 200 {"items":[...],"total":n}   (page starts at 1)
//	GET   /shipments/{id}         -> 200 shipment | 404
//	PATCH /shipments/{id}/status  {"status":"IN_TRANSIT"} -> 200 shipment | 404
func NewHandler(store *Store) http.Handler {
	h := &handler{store: store}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /shipments", h.create)
	mux.HandleFunc("GET /shipments", h.list)
	mux.HandleFunc("GET /shipments/{id}", h.get)
	mux.HandleFunc("PATCH /shipments/{id}/status", h.updateStatus)
	return mux
}

type handler struct {
	store *Store
}

type createRequest struct {
	Origin      string  `json:"origin"`
	Destination string  `json:"destination"`
	WeightKg    float64 `json:"weightKg"`
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if req.Origin == "" || req.Destination == "" || req.WeightKg <= 0 {
		writeError(w, http.StatusBadRequest, "origin, destination and a positive weightKg are required")
		return
	}
	sh := h.store.Create(req.Origin, req.Destination, req.WeightKg)
	writeJSON(w, http.StatusCreated, sh)
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	page := intParam(r, "page", 1)
	limit := intParam(r, "limit", 20)
	if page < 1 || limit < 1 || limit > 100 {
		writeError(w, http.StatusBadRequest, "page must be >= 1 and limit 1..100")
		return
	}
	items := h.store.List((page-1)*limit, limit)
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": h.store.Count()})
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	sh, err := h.store.Get(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sh)
}

type statusRequest struct {
	Status Status `json:"status"`
}

func (h *handler) updateStatus(w http.ResponseWriter, r *http.Request) {
	var req statusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	sh, err := h.store.UpdateStatus(r.PathValue("id"), req.Status)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, sh)
}

func intParam(r *http.Request, name string, def int) int {
	v := r.URL.Query().Get(name)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return -1
	}
	return n
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
