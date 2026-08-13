package dao

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"lamda-backend/umume"
)

type row interface{ Scan(dest ...any) error }

// mapPgError: 23505 unique violation -> conflict, 23503 FK violation -> validation.
func mapPgError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return umume.ErrConflict
		case "23503":
			return umume.ErrValidation
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return umume.ErrNotFound
	}
	return err
}