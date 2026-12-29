package repository

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rizqyazhar/wargareport-backend/internal/model"
)
type AuthRepository struct {}

type DBTX interface {
    Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
    QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
    Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}


func NewAuthRepository() *AuthRepository {
    return &AuthRepository{}
}

func (ar *AuthRepository) CreateUser(
    ctx context.Context,
    pool DBTX,
    email, fullname, hashedPassword string,
) (string, error) {

    sql := `
        INSERT INTO users (email, fullname, password)
        VALUES ($1, $2, $3)
        RETURNING id
    `

    var userId string

    err := pool.QueryRow(
        ctx,
        sql,
        email,
        fullname,
        hashedPassword,
    ).Scan(&userId)

    if err != nil {
        log.Println(err.Error())
        return "", err
    }

    return userId, nil
}

func (ar *AuthRepository) CreateCitizenProfile(
    ctx context.Context,
    pool DBTX,
    userId string,
    nik *string,
    phone string,
) error {

    sql := `
        INSERT INTO citizen_profiles (user_id, nik, phone)
        VALUES ($1, $2, $3)
    `

    _, err := pool.Exec(
        ctx,
        sql,
        userId,
        nik,
        phone,
    )

    if err != nil {
        log.Println(err.Error())
        return err
    }

    return nil
}

func (ar *AuthRepository) GetUser(
    ctx context.Context, pool DBTX,
    email string,
) (model.CheckUser, error) {

    sql := `
        SELECT id, email
        FROM users
        WHERE email = $1
    `

    var user model.CheckUser

    err := pool.QueryRow(ctx, sql, email).
        Scan(&user.Id, &user.Email)

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return model.CheckUser{}, pgx.ErrNoRows
        }

        log.Println(err.Error())
        return model.CheckUser{}, errors.New("internal server error")
    }

    return user, nil
}