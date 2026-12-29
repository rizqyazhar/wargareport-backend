package service

import (
	"context"
	"errors"
	"log"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
	"github.com/rizqyazhar/wargareport-backend/internal/dto"
	"github.com/rizqyazhar/wargareport-backend/internal/repository"
	"github.com/rizqyazhar/wargareport-backend/pkg/a2id"
)

type AuthService struct {
    ar   *repository.AuthRepository
    pool *pgxpool.Pool
}

func NewAuthService(
    ar *repository.AuthRepository,
    pool *pgxpool.Pool,
) *AuthService {
    return &AuthService{
        ar:   ar,
        pool: pool,
    }
}

func (as *AuthService) CreateNewUser(
    ctx context.Context,
    registerReq dto.RegisterReq,
) error {
    _, err := as.ar.GetUser(ctx, as.pool, registerReq.Email)

    if err == nil {
        return apierror.ErrDuplicate
    }

    if !errors.Is(err, pgx.ErrNoRows) {
        return err
    }

    hc := a2id.NewRecommendedHashConfig()
    hashedPass := hc.GenHash(registerReq.Password)

    nik := registerReq.Nik

    if nik != nil {
			trimmedNik := strings.TrimSpace(*nik)

			if trimmedNik == "" {
					nik = nil
			} else {
					if len(trimmedNik) != 16 {
							return errors.New("nik must be exactly 16 digits")
					}

					for _, char := range trimmedNik {
							if char < '0' || char > '9' {
									return errors.New("nik must contain only numbers")
							}
					}

					nik = &trimmedNik
			}
		}

    tx, err := as.pool.Begin(ctx)
    if err != nil {
        log.Println(err.Error())
        return err
    }

    defer tx.Rollback(ctx)

    userId, err := as.ar.CreateUser(
        ctx,
        tx,
        registerReq.Email,
        registerReq.Fullname,
        hashedPass,
    )

    if err != nil {
        return handleRegisterError(err, "users_email_key")
    }

    err = as.ar.CreateCitizenProfile(
        ctx,
        tx,
        userId,
        nik,
        registerReq.Phone,
    )

    if err != nil {
        return handleRegisterError(err, "citizen_profiles_nik_key")
    }

    if err := tx.Commit(ctx); err != nil {
        log.Println(err.Error())
        return err
    }

    return nil
}