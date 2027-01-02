package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rizqyazhar/wargareport-backend/internal/controller"
	"github.com/rizqyazhar/wargareport-backend/internal/middleware"
	"github.com/rizqyazhar/wargareport-backend/internal/repository"
	"github.com/rizqyazhar/wargareport-backend/internal/service"
)

func initAdminRouter(srv *gin.Engine, pool *pgxpool.Pool, am *middleware.AuthMiddleware) {
	admin := srv.Group("/admin")

	adr := repository.NewAdminRepository()
	ads := service.NewAdminService(adr, pool)
	adc := controller.NewAdminController(ads)

	admin.Use(am.Authenticate(), am.Authorize("admin"))

	admin.GET("/sla-benchmark", adc.GetSlaBenchmark)


	admin.GET("/agency", adc.GetAgencies)
	admin.POST("/agency", adc.CreateAgency)
	admin.PUT("/agency/:id", adc.UpdateAgency)
}