package weather

import (
	"context"

	cerror "github.com/guilhermeayusso/zipweather/internal/error"
)

type Repository interface {
	FetchByCity(ctx context.Context, city string, key string) (Weather, error)
}

type UseCase struct {
	repo Repository
	key  string
}

func NewUseCase(repo Repository, key string) *UseCase {
	return &UseCase{repo: repo, key: key}
}

func (u *UseCase) GetWeatherByCity(ctx context.Context, city string) (Weather, error) {

	if city == "" {
		return Weather{}, cerror.ErrInvalidCity
	}

	if u.key == "" {
		return Weather{}, cerror.ErrInvalidAPIKey
	}

	return u.repo.FetchByCity(ctx, city, u.key)

}
