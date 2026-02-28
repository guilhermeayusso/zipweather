package cep

import (
	"context"
	"testing"

	cerror "github.com/guilhermeayusso/zipweather/internal/error"
)

type fakeRepository struct {
	calledWith string
	response   Address
	err        error
}

func (f *fakeRepository) Lookup(ctx context.Context, cep string) (Address, error) {
	f.calledWith = cep
	return f.response, f.err
}

func TestLookupCEP_InvalidCEP(t *testing.T) {
	repo := &fakeRepository{}
	usecase := NewUseCase(repo)

	_, err := usecase.LookupCEP(context.Background(), "123")

	if err != cerror.ErrInvalidCEP {
		t.Errorf("expected ErrInvalidCEP, got %v", err)
	}
}

func TestLookupCEP_ValidCEP(t *testing.T) {
	repo := &fakeRepository{
		response: Address{
			CEP: "06540000",
		},
	}

	usecase := NewUseCase(repo)

	address, err := usecase.LookupCEP(context.Background(), "06.540-000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if repo.calledWith != "06540000" {
		t.Errorf("expected normalized cep 06540000, got %s", repo.calledWith)
	}

	if address.CEP != "06540000" {
		t.Errorf("unexpected address returned")
	}
}
