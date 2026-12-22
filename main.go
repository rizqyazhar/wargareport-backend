package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("failed to load env")
	}

	srv := gin.Default()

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