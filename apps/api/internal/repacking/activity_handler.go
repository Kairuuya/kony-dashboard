package repacking

import (
	"encoding/json"
	"net/http"

	"kony-dashboard/apps/api/internal/platform/httpserver"
)

func (h *Handler) ListActivityStandards(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListActivityStandards(r.Context())
	writeActivityResponse(w, map[string]any{"items": items}, err)
}

func (h *Handler) ListActivityLogs(w http.ResponseWriter, r *http.Request) {
	items, err := h.repo.ListActivityLogs(r.Context())
	writeActivityResponse(w, map[string]any{"items": items}, err)
}

func (h *Handler) SaveActivityStandard(w http.ResponseWriter, r *http.Request) {
	var input ActivityStandard
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeDomainError(w, ErrInvalidInput)
		return
	}
	if err := input.validate(); err != nil {
		writeDomainError(w, err)
		return
	}
	item, err := h.repo.SaveActivityStandard(r.Context(), input)
	writeActivityResponse(w, item, err)
}

func (h *Handler) SaveActivityLog(w http.ResponseWriter, r *http.Request) {
	var input ActivityLog
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeDomainError(w, ErrInvalidInput)
		return
	}
	item, err := h.repo.SaveActivityLog(r.Context(), input)
	writeActivityResponse(w, item, err)
}

func writeActivityResponse(w http.ResponseWriter, item any, err error) {
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, item)
}
