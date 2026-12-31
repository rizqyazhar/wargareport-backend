package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/wargareport-backend/internal/apierror"
	"github.com/rizqyazhar/wargareport-backend/internal/dto"
	"github.com/rizqyazhar/wargareport-backend/internal/repository"
	"github.com/rizqyazhar/wargareport-backend/pkg/token"
)

type AuthMiddleware struct {
    ar   *repository.AuthRepository
    pool *pgxpool.Pool
}

func NewAuthMiddleware(
    ar *repository.AuthRepository,
    pool *pgxpool.Pool,
) *AuthMiddleware {
    return &AuthMiddleware{
        ar:   ar,
        pool: pool,
    }
}

func (am *AuthMiddleware) Authenticate() gin.HandlerFunc {
    return func(c *gin.Context) {

        // 1. Get Authorization Header
        authHeader := c.GetHeader("Authorization")

        if authHeader == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Response{
                Msg:     "authorization header is required",
                Success: false,
            })
            return
        }

        // 2. Extract Bearer Token
        parts := strings.SplitN(authHeader, " ", 2)

        if len(parts) != 2 ||
            !strings.EqualFold(parts[0], "Bearer") ||
            strings.TrimSpace(parts[1]) == "" {

            c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Response{
                Msg:     "invalid authorization format",
                Success: false,
            })
            return
        }

        accessToken := strings.TrimSpace(parts[1])

        // 3. Validate JWT
        claims := &token.Claims{}

        if err := claims.Decode(accessToken); err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Response{
                Msg:     "invalid or expired token",
                Success: false,
            })
            return
        }

        // 4. Validate Claims
        if claims.UserId == "" || claims.Role == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Response{
                Msg:     "invalid token claims",
                Success: false,
            })
            return
        }

        // 5. Check Session
        err := am.ar.CheckSession(
            c.Request.Context(),
            am.pool,
            claims.UserId,
            accessToken,
        )

        if err != nil {
            if errors.Is(err, apierror.ErrUnauthorized) {
                c.AbortWithStatusJSON(http.StatusUnauthorized, dto.Response{
                    Msg:     "session expired or revoked",
                    Success: false,
                })
                return
            }

            c.AbortWithStatusJSON(http.StatusInternalServerError, dto.Response{
                Msg:     apierror.InternalServerErrMsg,
                Success: false,
            })
            return
        }

        // 6. Set User Information
        c.Set("user_id", claims.UserId)
        c.Set("role", claims.Role)

        // 7. Continue Request
        c.Next()
    }
}

func (am *AuthMiddleware) Authorize(allowedRoles ...string) gin.HandlerFunc {
    return func(c *gin.Context) {
        role, exists := c.Get("role")
        if !exists {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
                "msg": "unauthorized",
            })
            return
        }

        userRole, ok := role.(string)
        if !ok {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
                "msg": "invalid user role",
            })
            return
        }

        for _, allowedRole := range allowedRoles {
            if userRole == allowedRole {
                c.Next()
                return
            }
        }

        c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
            "msg": "forbidden: insufficient permissions",
        })
    }
}