package repository

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
	"github.com/rizqyazhar/wargareport-backend/internal/model"
)

type CitizenRepository struct{}

func NewCitizenRepository() *CitizenRepository {
	return &CitizenRepository{}
}

func (cr *CitizenRepository) GetCitizenProfile(ctx context.Context, pool DBTX, userId string) (model.UserProfileInfo, error) {
	sql := `
		SELECT u.email, u.fullname, c.url_avatar, c.nik, c.phone
		FROM users u 
		JOIN citizen_profiles c ON u.id = c.user_id
		WHERE u.id = $1;
	`

	args := []any{userId}

	var citizenProfile model.UserProfileInfo

	err := pool.QueryRow(ctx, sql, args...).Scan(&citizenProfile.Email, &citizenProfile.Fullname, &citizenProfile.UrlAvatar, &citizenProfile.Nik, &citizenProfile.Phone)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.UserProfileInfo{}, pgx.ErrNoRows
		}

		log.Println(err.Error())
		return model.UserProfileInfo{}, apierror.InternalServerErr
	}

	return citizenProfile, nil
}