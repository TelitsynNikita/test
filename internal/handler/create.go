package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/example/ssh-script-manager/internal/domain"
)

type CreateUseCase interface {
	Create(ctx context.Context, req domain.CreateRequest) (domain.CreateResponse, error)
}

type CreateHandler struct {
	service CreateUseCase
}

func NewCreateHandler(service CreateUseCase) *CreateHandler {
	return &CreateHandler{service: service}
}

func (h *CreateHandler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /create", h.create)
	mux.HandleFunc("GET /health", health)
	return mux
}

func (h *CreateHandler) create(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req domain.CreateRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	resp, err := h.service.Create(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
