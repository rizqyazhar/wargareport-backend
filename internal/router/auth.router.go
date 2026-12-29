package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/wargareport-backend/internal/controller"
	"github.com/rizqyazhar/wargareport-backend/internal/middleware"
	"github.com/rizqyazhar/wargareport-backend/internal/repository"
	"github.com/rizqyazhar/wargareport-backend/internal/service"
)

func initAuthRouter(srv *gin.Engine, pool *pgxpool.Pool) {
	auth := srv.Group("/auth")

	ar := repository.NewAuthRepository()
	as := service.NewAuthService(ar, pool)
	ac := controller.NewAuthController(as)

	am := middleware.NewAuthMiddleware(ar, pool)

	auth.POST("/register", ac.Register)
	auth.POST("/login", ac.Login)
	auth.DELETE("/logout", am.Authenticate(), ac.Logout)
}