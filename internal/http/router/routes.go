package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/guilhermeayusso/zipweather/internal/http/handler"
)

func NewRouter(cepHandler *handler.CEPHandler) http.Handler {
	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	r.Route("/ceps", func(r chi.Router) {
		r.Get("/{cep}", cepHandler.GetByCEP)
	})

	return r
}
