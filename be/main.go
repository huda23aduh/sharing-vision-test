package main

import (
	"os"

	"github.com/joho/godotenv"

	"github.com/huda23aduh/sharing-vision-test/config"
	"github.com/huda23aduh/sharing-vision-test/internal/article"
	"github.com/huda23aduh/sharing-vision-test/internal/router"
)

// @title My articleApp API
// @version 1.0
// @description This is a sample server.
// @host localhost:8080
// @BasePath /api/v1
func main() {
	_ = godotenv.Load()

	db := config.ConnectDB()

	// Auto migration
	db.AutoMigrate(&article.Post{})

	repo := article.NewRepository(db)
	service := article.NewService(repo)
	handler := article.NewHandler(service)

	r := router.Setup(handler)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(":" + port)
}
