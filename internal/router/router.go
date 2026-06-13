package router

import (
	"net/http"

	"go-auth/internal/auth"
	"go-auth/internal/config"
	"go-auth/internal/todo"
)

func New(
	cfg *config.Config,
	authH *auth.Handler,
	todoH *todo.Handler,

) http.Handler {

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	auth.RegisterRoutes(mux, cfg, authH)
	todo.RegisterRoutes(mux, cfg, todoH)

	return mux
}
