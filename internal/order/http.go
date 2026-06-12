package order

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
	r.Post("/orders", h.PlaceOrder)
	r.Get("/orders/{id}", h.GetByID)
	r.Patch("/orders/{id}/status", h.UpdateStatus)
}

func (h *handlers) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	var in CreateOrderRequest
	if !decodeJSON(w, r, &in) {
		return
	}

	resp, err := h.svc.PlaceOrder(r.Context(), in)
	if err != nil {
		writeOrderErr(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, resp)
}

func (h *handlers) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteProblem(w, http.StatusBadRequest, "invalid_request", "invalid order id")
		return
	}

	resp, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeOrderErr(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, resp)
}

func (h *handlers) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		httpx.WriteProblem(w, http.StatusBadRequest, "invalid_request", "invalid order id")
		return
	}

	var in UpdateStatusRequest
	if !decodeJSON(w, r, &in) {
		return
	}

	if err := h.svc.UpdateStatus(r.Context(), id, in); err != nil {
		writeOrderErr(w, err)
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

func writeOrderErr(w http.ResponseWriter, err error) {
	var ve ValidationError
	if errors.As(err, &ve) {
		httpx.WriteProblem(w, http.StatusUnprocessableEntity, "validation_error", ve.Message)
		return
	}
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.WriteProblem(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, ErrItemNotFound):
		httpx.WriteProblem(w, http.StatusUnprocessableEntity, "item_not_found", err.Error())
	case errors.Is(err, ErrItemUnavailable):
		httpx.WriteProblem(w, http.StatusUnprocessableEntity, "item_unavailable", err.Error())
	case errors.Is(err, ErrInvalidStatus):
		httpx.WriteProblem(w, http.StatusUnprocessableEntity, "invalid_status", err.Error())
	default:
		httpx.WriteProblem(w, http.StatusInternalServerError, "internal_error", "internal error")
	}
}
