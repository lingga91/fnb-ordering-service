package menu

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/lingga/fnb-ordering-service/internal/platform/httpx"
)

type handlers struct {
	svc *Service
}

func newHandlers(svc *Service) *handlers {
	return &handlers{svc: svc}
}

func RegisterHTTP(r httpx.Router, svc *Service) {
	h := newHandlers(svc)
	r.Get("/menu", h.GetMenu)
	r.Get("/menu/items/{id}", h.GetItemByID)
	r.Patch("/menu/items/{id}", h.UpdateAvailability)
}

func (h *handlers) GetMenu(w http.ResponseWriter, r *http.Request) {
	resp, err := h.svc.GetMenu(r.Context())
	if err != nil {
		httpx.WriteProblem(w, http.StatusInternalServerError, "internal_error", "failed to fetch menu")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *handlers) GetItemByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteProblem(w, http.StatusBadRequest, "invalid_request", "invalid item id")
		return
	}

	resp, err := h.svc.GetItemByID(r.Context(), id)
	if err != nil {
		writeMenuErr(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *handlers) UpdateAvailability(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteProblem(w, http.StatusBadRequest, "invalid_request", "invalid item id")
		return
	}

	var in UpdateAvailabilityRequest
	if !decodeJSON(w, r, &in) {
		return
	}

	if err := h.svc.UpdateAvailability(r.Context(), id, in); err != nil {
		writeMenuErr(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(v); err != nil {
		httpx.WriteProblem(w, http.StatusBadRequest, "invalid_request", "invalid JSON: "+err.Error())
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		httpx.WriteProblem(w, http.StatusBadRequest, "invalid_request", "invalid JSON: multiple values")
		return false
	}
	return true
}

func writeMenuErr(w http.ResponseWriter, err error) {
	var ve ValidationError
	if errors.As(err, &ve) {
		httpx.WriteProblem(w, http.StatusUnprocessableEntity, "validation_error", ve.Message)
		return
	}
	if errors.Is(err, ErrNotFound) {
		httpx.WriteProblem(w, http.StatusNotFound, "not_found", err.Error())
		return
	}
	httpx.WriteProblem(w, http.StatusInternalServerError, "internal_error", "internal error")
}
