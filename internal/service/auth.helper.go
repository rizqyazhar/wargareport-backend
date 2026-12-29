package service

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
)

func handleRegisterError(err error, constraint string) error {
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if pgErr.ConstraintName == constraint {
			if constraint == "users_email_key" {
				return apierror.ErrDuplicate
			}

			if constraint == "citizen_profiles_nik_key" {
				return apierror.ErrDuplicateNik
			}
		}
	}

	return err
}