package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	domainCep "github.com/guilhermeayusso/zipweather/internal/domain/cep"
	domainWeather "github.com/guilhermeayusso/zipweather/internal/domain/weather"
	cerror "github.com/guilhermeayusso/zipweather/internal/error"
)

type CEPUseCase interface {
	LookupCEP(ctx context.Context, rawCEP string) (domainCep.Address, error)
}

type WeatherUseCase interface {
	GetWeatherByCity(ctx context.Context, city string) (domainWeather.Weather, error)
}

type CEPHandler struct {
	ucCep     CEPUseCase
	ucWeather WeatherUseCase
}

func NewCEPHandler(ucCep CEPUseCase, ucWeather WeatherUseCase) *CEPHandler {
	return &CEPHandler{ucCep: ucCep, ucWeather: ucWeather}
}

func (h *CEPHandler) GetByCEP(w http.ResponseWriter, r *http.Request) {
	rawCEP := chi.URLParam(r, "cep")

	addr, err := h.ucCep.LookupCEP(r.Context(), rawCEP)
	if err != nil {
		h.writeError(w, err)
		return
	}

	weather, err := h.ucWeather.GetWeatherByCity(r.Context(), addr.Localidade)
	if err != nil {
		h.writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(weather)
}

func (h *CEPHandler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, cerror.ErrInvalidCEP):
		http.Error(w, `{"error":"invalid_cep"}`, http.StatusBadRequest)
	case errors.Is(err, cerror.ErrNotFound):
		http.Error(w, `{"error":"cep_not_found"}`, http.StatusNotFound)
	default:
		http.Error(w, `{"error":"internal_error"}`, http.StatusInternalServerError)
	}
}
