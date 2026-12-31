package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/wargareport-backend/internal/controller"
	"github.com/rizqyazhar/wargareport-backend/internal/middleware"
	"github.com/rizqyazhar/wargareport-backend/internal/repository"
	"github.com/rizqyazhar/wargareport-backend/internal/service"
)

func initCitizenRouter(srv *gin.Engine, pool *pgxpool.Pool, am *middleware.AuthMiddleware) {
	citizen := srv.Group("/citizen")

	cr := repository.NewCitizenRepository()
	cs := service.NewCitizenService(cr, pool)
	cc := controller.NewCitizenController(cs)

	citizen.Use(am.Authenticate(), am.Authorize("citizen"))

	citizen.GET("/profile", cc.GetCitizenProfile)
}