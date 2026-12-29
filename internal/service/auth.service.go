package service

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
	"github.com/rizqyazhar/wargareport-backend/internal/dto"
	"github.com/rizqyazhar/wargareport-backend/internal/repository"
	"github.com/rizqyazhar/wargareport-backend/pkg/a2id"
	"github.com/rizqyazhar/wargareport-backend/pkg/token"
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

func (as *AuthService) Login(
    ctx context.Context,
    loginReq dto.LoginReq,
    ipAddress string,
    osInfo string,
) (dto.LoginResponse, error) {

    // Step 1: Get user by email
    user, err := as.ar.GetUserByEmail(
        ctx,
        as.pool,
        loginReq.Email,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return dto.LoginResponse{}, apierror.ErrInvalidCredentials
        }

        return dto.LoginResponse{}, err
    }

    // Step 2: Verify password
    hc := a2id.NewRecommendedHashConfig()

    err = hc.CompareHashAndPassword(
        user.Password,
        loginReq.Password,
    )

    if err != nil {
        if errors.Is(err, apierror.ErrMismatchedHash) {
            return dto.LoginResponse{}, apierror.ErrInvalidCredentials
        }

        log.Println(err.Error())
        return dto.LoginResponse{}, err
    }

    // Step 3: Generate JWT
    claims := token.NewClaims(
        user.Id,
        user.Role,
    )

    accessToken, err := claims.GenJWT()
    if err != nil {
        log.Println(err.Error())
        return dto.LoginResponse{}, err
    }

    expiredAt := claims.ExpiresAt.Time

    // Step 4: Create session
    err = as.ar.CreateSession(
        ctx,
        as.pool,
        user.Id,
        accessToken,
        ipAddress,
        osInfo,
        expiredAt,
    )

    if err != nil {
        log.Println(err.Error())
        return dto.LoginResponse{}, err
    }

    // Step 5: Return login response
    return dto.LoginResponse{
        AccessToken: accessToken,
        TokenType:   "Bearer",
        ExpiresIn:   int(time.Until(expiredAt).Seconds()),
        User: dto.LoginUser{
            Id:       user.Id,
            Email:    user.Email,
            Fullname: user.Fullname,
            Role:     user.Role,
        },
    }, nil
}

func (as *AuthService) Logout(
    ctx context.Context,
    userId string,
    accessToken string,
) error {
    return as.ar.DeleteSession(
        ctx,
        as.pool,
        userId,
        accessToken,
    )
}