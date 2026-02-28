package viacep

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	cerror "github.com/guilhermeayusso/zipweather/internal/error"
)

func TestRepository_Lookup_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// exemplo: /ws/06540000/json/
		if r.URL.Path != "/ws/06540000/json/" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"cep":"06540-000",
			"logradouro":"Rua X",
			"bairro":"Centro",
			"localidade":"Osasco",
			"uf":"SP"
		}`))
	}))
	defer server.Close()

	repo := NewRepository(server.URL, server.Client())

	addr, err := repo.Lookup(context.Background(), "06540000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if addr.CEP != "06540000" {
		t.Errorf("expected cep 06540000, got %s", addr.CEP)
	}
	if addr.UF != "SP" {
		t.Errorf("expected UF SP, got %s", addr.UF)
	}
}

func TestRepository_Lookup_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"erro": true}`))
	}))
	defer server.Close()

	repo := NewRepository(server.URL, server.Client())

	_, err := repo.Lookup(context.Background(), "00000000")
	if err != cerror.ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
