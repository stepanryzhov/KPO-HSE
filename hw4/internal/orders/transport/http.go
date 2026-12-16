package transport

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"vyshmarket/internal/httpjson"
	"vyshmarket/internal/orders/services"
)

type HTTPService interface {
	CreateOrder(context.Context, string, int64, string) (services.Order, error)
	GetOrder(context.Context, string, string) (services.Order, error)
	ListOrders(context.Context, string) ([]services.Order, error)
}

type handler struct {
	service HTTPService
	logger  *slog.Logger
}

func NewHTTP(service HTTPService, logger *slog.Logger) http.Handler {
	h := &handler{service: service, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/orders", h.create)
	mux.HandleFunc("GET /api/orders", h.list)
	mux.HandleFunc("GET /api/orders/{id}", h.get)
	return mux
}

type orderResponse struct {
	ID          string               `json:"id"`
	UserID      string               `json:"user_id"`
	AmountMinor int64                `json:"amount_minor"`
	Description string               `json:"description"`
	Status      services.OrderStatus `json:"status"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	var request struct {
		AmountMinor int64  `json:"amount_minor"`
		Description string `json:"description"`
	}
	if !httpjson.Decode(w, r, &request) {
		return
	}

	order, err := h.service.CreateOrder(r.Context(), r.Header.Get(httpjson.UserIDHeader), request.AmountMinor, request.Description)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpjson.Write(w, http.StatusCreated, orderResponse(order))
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	orders, err := h.service.ListOrders(r.Context(), r.Header.Get(httpjson.UserIDHeader))
	if err != nil {
		h.writeError(w, r, err)
		return
	}

	items := make([]orderResponse, 0, len(orders))
	for _, order := range orders {
		items = append(items, orderResponse(order))
	}
	httpjson.Write(w, http.StatusOK, items)
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	order, err := h.service.GetOrder(r.Context(), r.Header.Get(httpjson.UserIDHeader), r.PathValue("id"))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpjson.Write(w, http.StatusOK, orderResponse(order))
}

func (h *handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidInput):
		httpjson.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, services.ErrOrderNotFound):
		httpjson.Error(w, http.StatusNotFound, services.ErrOrderNotFound.Error())
	default:
		h.logger.ErrorContext(r.Context(), "ошибка обработки HTTP-запроса", "method", r.Method, "error", err)
		httpjson.Error(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
	}
}
