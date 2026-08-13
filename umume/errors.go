package umume

import "errors"

var (
	ErrNotFound     = errors.New("data tidak ditemukan")
	ErrConflict     = errors.New("data duplikat atau masih digunakan")
	ErrValidation   = errors.New("validasi gagal")
	ErrUnauthorized = errors.New("unauthorized")
)

// StatusCode memetakan domain error ke HTTP status.
func StatusCode(err error) int {
	switch {
	case errors.Is(err, ErrNotFound):
		return 404
	case errors.Is(err, ErrConflict):
		return 409
	case errors.Is(err, ErrValidation):
		return 400
	case errors.Is(err, ErrUnauthorized):
		return 401
	default:
		return 500
	}
}