package main

import (
	"github/RodrigoNasc13/uptime-monitor/internal/infrastructure/db"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
)

func main() {
	_ = godotenv.Load()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		log.Fatal("DATABASE_URL is not configured in .env")
	}

	pool, err := db.InitPool(dbUrl)
	if err != nil {
		log.Fatal("Error initializing database pool:", err)
	}

	defer pool.Close()
	log.Println("Database connection pool initialized successfully")

	e := echo.New()

	e.GET("/health", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status": "UP",
			"message": "Uptime Monitor API esta rodando!",
		})
	})

	log.Println("Starting api on port", port)
	err = e.Start(":" + port)

	if err != nil {
		log.Fatal("Error starting API:", err)
	}
}