package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func InitRouter(srv *gin.Engine, pool *pgxpool.Pool) {
	initAuthRouter(srv, pool)
}