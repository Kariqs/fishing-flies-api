package routes

import (
	"net/http"
	"time"

	"github.com/Kariqs/fishing-flies-api/handlers"
	"github.com/Kariqs/fishing-flies-api/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200","https://fishing-flies.vercel.app/"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	categoryService := services.NewCategoryService(db)
	categoryHandler := handlers.NewCategoryHandler(categoryService)

	flyService := services.NewFlyService(db)
	flyHandler := handlers.NewFlyHandler(flyService)

	r.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"message": "pong, i am up incase you are wondering!"})
	})

	r.POST("/categories", categoryHandler.CreateCategory)
	r.GET("/categories", categoryHandler.GetCategories)

	r.POST("/fly", flyHandler.CreateFly)
	r.GET("/fly", flyHandler.GetFlies)

	return r

}
