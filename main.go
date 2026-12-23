package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/rizqyazhar/wargareport-backend/internal/config"
	"github.com/rizqyazhar/wargareport-backend/internal/router"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("failed to load env")
	}

	srv := gin.Default()

	pool, err := config.DbConn()
	if err != nil {
		log.Println(err.Error())
		return
	}
	log.Println("Database connected")
	defer pool.Close()

	router.InitRouter(srv, pool)

	var host string
	if runtime.GOOS == "windows" {
		host = "localhost"
	}

	port, err := strconv.Atoi(os.Getenv("APP_PORT"))
	if err != nil {
		log.Fatal("invalid port", port)
	}

	srv.Run(fmt.Sprintf("%s:%d", host, port))
}