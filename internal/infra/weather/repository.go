package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/guilhermeayusso/zipweather/internal/domain/weather"
	cerror "github.com/guilhermeayusso/zipweather/internal/error"
	"github.com/guilhermeayusso/zipweather/internal/infra/weather/dto"
)

type Repository struct {
	baseURL string
	client  *http.Client
}

func NewRepository(baseURL string, client *http.Client) *Repository {
	if client == nil {
		client = &http.Client{Timeout: 3 * time.Second}
	}
	return &Repository{
		baseURL: baseURL,
		client:  client,
	}
}

func (r *Repository) FetchByCity(ctx context.Context, city string, key string) (weather.Weather, error) {
	baseURL := r.baseURL

	params := url.Values{}
	params.Add("q", city)
	params.Add("aqi", "no")
	params.Add("pollen", "no")
	params.Add("lang", "pt")
	params.Add("key", key)

	fullURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return weather.Weather{}, cerror.ErrExternal
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return weather.Weather{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return weather.Weather{}, fmt.Errorf(
			"weather api error: status=%d",
			resp.StatusCode,
		)
	}

	var payload dto.WeatherOutputDTO
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return weather.Weather{}, cerror.ErrExternal
	}

	return weather.Weather{
		Celsius:    payload.Current.TempC,
		Fahrenheit: payload.Current.TempF,
		Kelvin:     payload.Current.TempC + 273.15,
	}, nil

}
