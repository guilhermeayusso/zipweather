package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

var payload = `{
  "location": {
    "name": "The String",
    "region": "Idaho",
    "country": "United States of America",
    "lat": 43.5847,
    "lon": -111.0878,
    "tz_id": "America/Boise",
    "localtime_epoch": 1771620958,
    "localtime": "2026-02-20 13:55"
  },
  "current": {
    "last_updated_epoch": 1771620300,
    "last_updated": "2026-02-20 13:45",
    "temp_c": -6.7,
    "temp_f": 19.9,
    "is_day": 1,
    "condition": {
      "text": "Cloudy",
      "icon": "//cdn.weatherapi.com/weather/64x64/day/119.png",
      "code": 1006
    },
    "wind_mph": 7.8,
    "wind_kph": 12.6,
    "wind_degree": 261,
    "wind_dir": "W",
    "pressure_mb": 1008.0,
    "pressure_in": 29.77,
    "precip_mm": 0.0,
    "precip_in": 0.0,
    "humidity": 47,
    "cloud": 0,
    "feelslike_c": -12.1,
    "feelslike_f": 10.3,
    "windchill_c": -11.8,
    "windchill_f": 10.7,
    "heatindex_c": -5.9,
    "heatindex_f": 21.4,
    "dewpoint_c": -12.4,
    "dewpoint_f": 9.7,
    "vis_km": 16.0,
    "vis_miles": 9.0,
    "uv": 2.8,
    "gust_mph": 9.0,
    "gust_kph": 14.5,
    "short_rad": 0.0,
    "diff_rad": 0.0,
    "dni": 0.0,
    "gti": 0.0
  }
}`

func TestRepository_FetchByCity_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// exemplo: /ws/06540000/json/
		if r.URL.Query().Get("q") != "Osasco" {
			t.Fatalf("unexpected query parameter: %s", r.URL.Query().Get("q"))
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(payload))
	}))
	defer server.Close()

	repo := NewRepository(server.URL, server.Client())

	weather, err := repo.FetchByCity(context.Background(), "Osasco", "fakekey")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if weather.Celsius != -6.7 {
		t.Errorf("expected celsius -6.7, got %f", weather.Celsius)
	}
	if weather.Fahrenheit != 19.9 {
		t.Errorf("expected fahrenheit 19.9, got %f", weather.Fahrenheit)
	}
	if weather.Kelvin != 266.45 {
		t.Errorf("expected kelvin 266.45, got %f", weather.Kelvin)
	}
}

func TestRepository_FetchByCity_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	repo := NewRepository(server.URL, server.Client())

	_, err := repo.FetchByCity(context.Background(), "UnknownCity", "fakekey")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
