package weather

import (
	"context"
	"testing"

	cerror "github.com/guilhermeayusso/zipweather/internal/error"
)

type fakeRepository struct {
	calledWithCity string
	calledWithKey  string
	response       Weather
	err            error
}

func (f *fakeRepository) FetchByCity(ctx context.Context, city string, key string) (Weather, error) {
	f.calledWithCity = city
	f.calledWithKey = key
	return f.response, f.err
}

func TestGetWeatherByCity_InvalidCity(t *testing.T) {
	repo := &fakeRepository{}
	usecase := NewUseCase(repo, "validkey")

	_, err := usecase.GetWeatherByCity(context.Background(), "")

	if err != cerror.ErrInvalidCity {
		t.Errorf("expected ErrInvalidCity, got %v", err)
	}
}

func TestGetWeatherByCity_InvalidAPIKey(t *testing.T) {
	repo := &fakeRepository{}
	usecase := NewUseCase(repo, "validkey")

	_, err := usecase.GetWeatherByCity(context.Background(), "validcity")

	if err != cerror.ErrInvalidAPIKey {
		t.Errorf("expected ErrInvalidAPIKey, got %v", err)
	}
}

func TestGetWeatherByCity_ValidInput(t *testing.T) {
	expectedWeather := Weather{
		Celsius:    25.0,
		Fahrenheit: 77.0,
		Kelvin:     298.15,
	}

	repo := &fakeRepository{
		response: expectedWeather,
	}

	usecase := NewUseCase(repo, "validkey")

	weather, err := usecase.GetWeatherByCity(context.Background(), "validcity")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.calledWithCity != "validcity" {
		t.Errorf("expected city 'validcity', got %s", repo.calledWithCity)
	}

	if repo.calledWithKey != "validkey" {
		t.Errorf("expected api key 'validkey', got %s", repo.calledWithKey)
	}

	if weather != expectedWeather {
		t.Errorf("unexpected weather returned")
	}
}
