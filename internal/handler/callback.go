package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/example/ssh-script-manager/internal/domain"
	"github.com/example/ssh-script-manager/internal/repository"
	"github.com/google/uuid"
)

type CallbackHandler struct {
	repo  *repository.Repository
	token string
}

func NewCallbackHandler(repo *repository.Repository, token string) *CallbackHandler {
	return &CallbackHandler{repo: repo, token: token}
}

func (h *CallbackHandler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /callback", h.callback)
	mux.HandleFunc("GET /health", health)
	return mux
}

func (h *CallbackHandler) callback(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") ||
		strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ") != h.token {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	defer r.Body.Close()

	var req domain.CallbackRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	if req.User == "" || req.Script == "" || (req.Action != "open" && req.Action != "execute") || req.Time.IsZero() {
		http.Error(w, "invalid callback", http.StatusBadRequest)
		return
	}

	script, err := h.repo.FindScriptByPath(r.Context(), req.Script)
	if err != nil {
		http.Error(w, "unknown script", http.StatusUnprocessableEntity)
		return
	}

	event := domain.Event{
		ID:         uuid.New(),
		ScriptID:   script.ID,
		User:       req.User,
		Action:     req.Action,
		OccurredAt: req.Time.UTC(),
		CreatedAt:  time.Now().UTC(),
	}
	if err := h.repo.CreateEvent(r.Context(), event); err != nil {
		http.Error(w, "failed to save event", http.StatusInternalServerError)
		return
	}

	// The assignment explicitly asks to print the event.
	fmt.Printf("[%s]\nAction: %s\nScript: %s\nTime: %s\n", req.User, req.Action, req.Script, req.Time.UTC().Format(time.RFC3339))
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
