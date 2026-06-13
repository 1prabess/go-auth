package auth

import (
	"go-auth/internal/config"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, cfg *config.Config, h *Handler) {
	mux.HandleFunc("POST /auth/register", h.Register)
	mux.HandleFunc("POST /auth/login", h.Login)
	mux.HandleFunc("POST /auth/refresh", h.Refresh)
	mux.Handle("DELETE /auth/logout", AuthMiddleware(cfg)(http.HandlerFunc(h.Logout)))
}
