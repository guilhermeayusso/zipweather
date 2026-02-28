package cep

import (
	"context"
	"strings"
	"unicode"

	cerror "github.com/guilhermeayusso/zipweather/internal/error"
)

type Repository interface {
	Lookup(ctx context.Context, cep string) (Address, error)
}

type UseCase struct {
	repo Repository
}

func NewUseCase(repo Repository) *UseCase {
	return &UseCase{repo: repo}
}

func (u *UseCase) LookupCEP(ctx context.Context, rawCEP string) (Address, error) {
	normalized := normalizeCEP(rawCEP)
	if len(normalized) != 8 {
		return Address{}, cerror.ErrInvalidCEP
	}
	return u.repo.Lookup(ctx, normalized)
}

func normalizeCEP(s string) string {
	s = strings.TrimSpace(s)

	var b strings.Builder
	b.Grow(len(s))

	for _, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
