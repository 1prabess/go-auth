package router

import (
	"net/http"

	"go-auth/internal/auth"
)

func New(
	authH *auth.Handler,

) http.Handler {

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	auth.RegisterRoutes(mux, authH)

	return mux
}
