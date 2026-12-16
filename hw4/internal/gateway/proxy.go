package gateway

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"vyshmarket/internal/httpjson"
)

const (
	ordersPath      = "/api/orders"
	accountsPath    = "/api/accounts"
	upstreamTimeout = 10 * time.Second
)

func New(ordersURL, paymentsURL *url.URL, logger *slog.Logger) http.Handler {
	orders := reverseProxy("orders", ordersURL, logger)
	payments := reverseProxy("payments", paymentsURL, logger)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var upstream http.Handler
		switch path := r.URL.Path; {
		case path == ordersPath || strings.HasPrefix(path, ordersPath+"/"):
			upstream = orders
		case path == accountsPath || strings.HasPrefix(path, accountsPath+"/"):
			upstream = payments
		default:
			httpjson.Error(w, http.StatusNotFound, "маршрут не найден")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), upstreamTimeout)
		defer cancel()
		upstream.ServeHTTP(w, r.WithContext(ctx))
	})
}

func reverseProxy(service string, target *url.URL, logger *slog.Logger) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.SetXForwarded()
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			logger.WarnContext(r.Context(), "ошибка проксирования HTTP-запроса",
				"upstream", service, "method", r.Method, "error", err)
			if errors.Is(err, context.DeadlineExceeded) {
				httpjson.Error(w, http.StatusGatewayTimeout, "сервис не ответил вовремя")
				return
			}
			httpjson.Error(w, http.StatusBadGateway, "сервис недоступен")
		},
	}
}
