package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	domain "github.com/guilhermeayusso/zipweather/internal/domain/cep"
	domainWeather "github.com/guilhermeayusso/zipweather/internal/domain/weather"
	cerror "github.com/guilhermeayusso/zipweather/internal/error"
	"github.com/guilhermeayusso/zipweather/internal/http/handler"
)

type fakeUseCase struct {
	addr domain.Address
	err  error
}

func (f *fakeUseCase) LookupCEP(ctx context.Context, rawCEP string) (domain.Address, error) {
	return f.addr, f.err
}

type fakeWeatherUseCase struct {
	weather domainWeather.Weather
	err     error
}

func (f *fakeWeatherUseCase) GetWeatherByCity(ctx context.Context, city string) (domainWeather.Weather, error) {
	return f.weather, f.err
}

func TestGET_CEP_Invalid_Returns400(t *testing.T) {
	h := handler.NewCEPHandler(&fakeUseCase{err: cerror.ErrInvalidCEP}, &fakeWeatherUseCase{err: cerror.ErrInvalidCEP})
	r := NewRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/ceps/123", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rr.Code)
	}
}

func TestGET_CEP_NotFound_Returns404(t *testing.T) {
	h := handler.NewCEPHandler(&fakeUseCase{err: cerror.ErrNotFound}, &fakeWeatherUseCase{err: cerror.ErrNotFound})
	r := NewRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/ceps/00000000", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rr.Code)
	}
}

func TestGET_CEP_Success_Returns200(t *testing.T) {
	h := handler.NewCEPHandler(&fakeUseCase{
		addr: domain.Address{CEP: "06540000", UF: "SP"},
	}, &fakeWeatherUseCase{weather: domainWeather.Weather{Celsius: 25.0, Fahrenheit: 77.0, Kelvin: 298.15}})
	r := NewRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/ceps/06540000", nil)
	rr := httptest.NewRecorder()

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}
