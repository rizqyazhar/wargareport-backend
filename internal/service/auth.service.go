package service

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
	"github.com/rizqyazhar/wargareport-backend/internal/dto"
	"github.com/rizqyazhar/wargareport-backend/internal/repository"
	"github.com/rizqyazhar/wargareport-backend/pkg/a2id"
)

type AuthService struct {
	ar *repository.AuthRepository
}

func NewAuthService(ar *repository.AuthRepository) *AuthService {
	return &AuthService{
		ar: ar,
	}
}

func (as *AuthService) CreateNewUser(ctx context.Context, registerReq dto.RegisterReq) error {
	user, err := as.ar.GetUser(ctx, registerReq.Email)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if user.Email != "" {
		return apierror.ErrDuplicate
	}
	hc := a2id.NewRecommendedHashConfig()
	hashedPass := hc.GenHash(registerReq.Password)
	cmd, err := as.ar.Register(ctx, registerReq.Email, registerReq.Fullname, hashedPass, registerReq.Nik, registerReq.Phone)
	if err != nil {
		log.Println(err.Error())
		return err
	}
	if cmd.RowsAffected() == 0 {
		return apierror.ErrFailedRegister
	}
	return nil
}