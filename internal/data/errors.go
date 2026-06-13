package data

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/joaovictorsl/gobacktmpl/internal/errs"
)

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return errs.ErrNotFound
	}
	return err
}
