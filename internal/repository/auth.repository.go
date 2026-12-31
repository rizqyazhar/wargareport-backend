package repository

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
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

func (ar *AuthRepository) GetUserByEmail(
    ctx context.Context,
    pool DBTX,
    email string,
) (model.LoginUser, error) {

    sql := `
        SELECT id, email, fullname, password, role::text
        FROM users
        WHERE email = $1
    `

    args := []any{email}

    var user model.LoginUser

    err := pool.QueryRow(ctx, sql, args...).Scan(
        &user.Id,
        &user.Email,
        &user.Fullname,
        &user.Password,
        &user.Role,
    )

    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return model.LoginUser{}, pgx.ErrNoRows
        }

        log.Println(err.Error())
        return model.LoginUser{}, errors.New("internal server error")
    }

    return user, nil
}

func (ar *AuthRepository) CreateSession(
    ctx context.Context,
    pool DBTX,
    userId string,
    token string,
    ipAddress string,
    osInfo string,
    expiredAt time.Time,
) error {

    sql := `
        INSERT INTO sessions (
            user_id,
            token,
            ip_address,
            os_info,
            expired_at
        )
        VALUES ($1, $2, NULLIF($3, '')::inet, $4, $5)
    `

    args := []any{userId, token, ipAddress, osInfo, expiredAt}

    _, err := pool.Exec(
        ctx,
        sql,
        args...
    )

    if err != nil {
        log.Println(err.Error())
        return err
    }

    return nil
}

func (ar *AuthRepository) CheckSession(
    ctx context.Context,
    pool DBTX,
    userId string,
    token string,
) error {

    sql := `
        SELECT EXISTS (
            SELECT *
            FROM sessions
            WHERE user_id = $1
              AND token = $2
              AND expired_at > NOW()
              AND revoked_at IS NULL
        )
    `

    var exists bool

    err := pool.QueryRow(
        ctx,
        sql,
        userId,
        token,
    ).Scan(&exists)

    if err != nil {
        log.Println(err.Error())
        return err
    }

    if !exists {
        return apierror.ErrUnauthorized
    }

    return nil
}

func (ar *AuthRepository) DeleteSession(
    ctx context.Context,
    pool DBTX,
    userId string,
    accessToken string,
) error {

    sql := `
        DELETE FROM sessions
        WHERE user_id = $1
          AND token = $2
    `

    tag, err := pool.Exec(
        ctx,
        sql,
        userId,
        accessToken,
    )

    if err != nil {
        log.Println(err.Error())
        return err
    }

    if tag.RowsAffected() == 0 {
        return apierror.ErrUnauthorized
    }

    return nil
}