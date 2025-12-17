package router

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	_ "github.com/huda23aduh/sharing-vision-test/docs"
	"github.com/huda23aduh/sharing-vision-test/internal/article"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Setup(h *article.Handler) *gin.Engine {
	r := gin.Default()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	articles := r.Group("/articles")
	{
		articles.POST("", h.Create)
		articles.GET("", h.GetAll)
		articles.GET("/:id", h.GetByID)
		articles.PUT("/:id", h.Update)
		articles.DELETE("/:id", h.Delete)
	}

	return r
}
