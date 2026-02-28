package error

import "errors"

var (
	ErrNotFound      = errors.New("cep not found")
	ErrExternal      = errors.New("external service error")
	ErrInvalidCEP    = errors.New("invalid cep")
	ErrInvalidAPIKey = errors.New("invalid api key")
	ErrInvalidCity   = errors.New("invalid city")
)
