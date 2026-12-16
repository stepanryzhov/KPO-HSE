package transport

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"vyshmarket/internal/httpjson"
	"vyshmarket/internal/payments/services"
)

type HTTPService interface {
	CreateAccount(context.Context, string) (services.Account, error)
	GetAccount(context.Context, string) (services.Account, error)
	TopUpAccount(context.Context, string, int64) (services.Account, error)
}

type handler struct {
	service HTTPService
	logger  *slog.Logger
}

func NewHTTP(service HTTPService, logger *slog.Logger) http.Handler {
	h := &handler{service: service, logger: logger}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/accounts", h.create)
	mux.HandleFunc("GET /api/accounts/balance", h.balance)
	mux.HandleFunc("POST /api/accounts/top-ups", h.topUp)
	return mux
}

type accountResponse struct {
	UserID       string    `json:"user_id"`
	BalanceMinor int64     `json:"balance_minor"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	account, err := h.service.CreateAccount(r.Context(), r.Header.Get(httpjson.UserIDHeader))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpjson.Write(w, http.StatusCreated, accountResponse(account))
}

func (h *handler) balance(w http.ResponseWriter, r *http.Request) {
	account, err := h.service.GetAccount(r.Context(), r.Header.Get(httpjson.UserIDHeader))
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpjson.Write(w, http.StatusOK, accountResponse(account))
}

func (h *handler) topUp(w http.ResponseWriter, r *http.Request) {
	var request struct {
		AmountMinor int64 `json:"amount_minor"`
	}
	if !httpjson.Decode(w, r, &request) {
		return
	}
	account, err := h.service.TopUpAccount(r.Context(), r.Header.Get(httpjson.UserIDHeader), request.AmountMinor)
	if err != nil {
		h.writeError(w, r, err)
		return
	}
	httpjson.Write(w, http.StatusOK, accountResponse(account))
}

func (h *handler) writeError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidInput):
		httpjson.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, services.ErrAccountNotFound):
		httpjson.Error(w, http.StatusNotFound, services.ErrAccountNotFound.Error())
	case errors.Is(err, services.ErrAccountAlreadyExists):
		httpjson.Error(w, http.StatusConflict, services.ErrAccountAlreadyExists.Error())
	default:
		h.logger.ErrorContext(r.Context(), "ошибка обработки HTTP-запроса", "method", r.Method, "error", err)
		httpjson.Error(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
	}
}
