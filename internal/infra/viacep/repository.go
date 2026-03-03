package viacep

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	domain "github.com/guilhermeayusso/zipweather/internal/domain/cep"
	cerror "github.com/guilhermeayusso/zipweather/internal/error"
	dto "github.com/guilhermeayusso/zipweather/internal/infra/viacep/dto"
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

func (r *Repository) Lookup(ctx context.Context, cep string) (domain.Address, error) {
	url := fmt.Sprintf("%s/ws/%s/json/", r.baseURL, cep)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return domain.Address{}, cerror.ErrExternal
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return domain.Address{}, cerror.ErrExternal
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return domain.Address{}, fmt.Errorf(
			"via cep api error: status=%d",
			resp.StatusCode,
		)
	}

	var payload dto.ViaCEPResponse

	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return domain.Address{}, cerror.ErrExternal
	}

	if payload.Erro == "true" {
		return domain.Address{}, cerror.ErrNotFound
	}

	return domain.Address{
		CEP:        onlyDigits(payload.CEP), // ViaCEP pode devolver com hífen
		Logradouro: payload.Logradouro,
		Bairro:     payload.Bairro,
		Localidade: payload.Localidade,
		UF:         payload.UF,
	}, nil
}

// pequeno helper local (infra pode ter isso sem afetar o domínio)
func onlyDigits(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r >= '0' && r <= '9' {
			out = append(out, r)
		}
	}
	return string(out)
}
