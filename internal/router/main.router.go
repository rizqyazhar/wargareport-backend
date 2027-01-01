package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/wargareport-backend/internal/middleware"
	"github.com/rizqyazhar/wargareport-backend/internal/repository"
)

func InitRouter(srv *gin.Engine, pool *pgxpool.Pool) {
	ar := repository.NewAuthRepository()
	am := middleware.NewAuthMiddleware(ar, pool)

	initAuthRouter(srv, pool, am)
	initCitizenRouter(srv, pool, am)
	initAdminRouter(srv, pool, am)
}