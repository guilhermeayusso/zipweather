package main

import (
	"log"
	"net/http"
	"time"

	"github.com/guilhermeayusso/zipweather/config"
	usecase "github.com/guilhermeayusso/zipweather/internal/domain/cep"
	watherUseCase "github.com/guilhermeayusso/zipweather/internal/domain/weather"
	handler "github.com/guilhermeayusso/zipweather/internal/http/handler"
	"github.com/guilhermeayusso/zipweather/internal/http/router"
	repository "github.com/guilhermeayusso/zipweather/internal/infra/viacep"
	weatherRepository "github.com/guilhermeayusso/zipweather/internal/infra/weather"
)

func main() {

	config := config.LoadConfig()

	// Infra
	httpClient := &http.Client{
		Timeout: 3 * time.Second,
	}

	// Repository
	viaRepository := repository.NewRepository(config.UrlViaCep, httpClient)
	weatherRepository := weatherRepository.NewRepository(config.UrlWeather, httpClient)

	// UseCase
	viaUseCase := usecase.NewUseCase(viaRepository)
	weatherUseCase := watherUseCase.NewUseCase(weatherRepository, config.WeatherKey)

	// HTTP Handler
	cepHandler := handler.NewCEPHandler(viaUseCase, weatherUseCase)
	r := router.NewRouter(cepHandler)

	srv := &http.Server{
		Addr:              ":" + config.Port,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("listening on :%s", config.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}

}
