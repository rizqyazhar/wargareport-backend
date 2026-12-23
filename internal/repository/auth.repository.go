package repository

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/wargareport-backend/internal/model"
)

type AuthRepository struct {
	pool *pgxpool.Pool
}

func NewAuthRepository(pool *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{
		pool: pool,
	}
}

func (ar *AuthRepository) Register(ctx context.Context, email, fullname, hashedPassword, nik, phone string) (pgconn.CommandTag, error) {
	sql := `
		WITH new_user AS (
			INSERT INTO users (email, fullname, password)
			VALUES ($1, $2, $3)
			RETURNING id
		)
		INSERT INTO citizen_profiles (nik, phone, user_id)
		VALUES($4, $5, (SELECT id FROM new_user));
	`

	args := []any{
		email, fullname, hashedPassword, nik, phone,
	}

	return ar.pool.Exec(ctx, sql, args...)
}

func (ar *AuthRepository) GetUser(ctx context.Context, email string) (model.CheckUser, error) {
	sql := "SELECT id, email FROM users WHERE email=$1"
	args := []any{email}
	var user model.CheckUser
	if err := ar.pool.QueryRow(ctx, sql, args...).Scan(&user.Id, &user.Email); err != nil {
		log.Println(err.Error())
		if errors.Is(err, pgx.ErrNoRows) {
			return model.CheckUser{}, err
		}
		return model.CheckUser{}, errors.New("internal server error")
	}
	return user, nil
}
