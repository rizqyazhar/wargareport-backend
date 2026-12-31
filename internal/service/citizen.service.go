package service

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/wargareport-backend/internal/dto"
	"github.com/rizqyazhar/wargareport-backend/internal/repository"
)

type CitizenService struct {
	cr *repository.CitizenRepository
	pool *pgxpool.Pool
}

func NewCitizenService(cr *repository.CitizenRepository, pool *pgxpool.Pool) *CitizenService {
	return &CitizenService{
		cr: cr,
		pool: pool,
	}
}

func (cs *CitizenService) GetCitizenProfile(ctx context.Context, userId string) (dto.UserProfileInfo, error) {
	profile, err := cs.cr.GetCitizenProfile(ctx, cs.pool, userId)

	if err != nil {
		return dto.UserProfileInfo{}, err
	}

	return dto.UserProfileInfo{
		Email: profile.Email,
		Fullname: profile.Fullname,
		UrlAvatar: profile.UrlAvatar,
		Nik: profile.Nik,
		Phone: profile.Phone,
	}, nil
}