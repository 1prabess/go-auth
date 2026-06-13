package todo

import (
	"go-auth/internal/auth"
	"go-auth/internal/config"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, cfg *config.Config, h *Handler) {
	mux.Handle("POST /todos", auth.AuthMiddleware(cfg)(auth.RequireRole("admin")(http.HandlerFunc(h.Create))))

}
