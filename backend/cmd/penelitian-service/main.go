package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/imam/webugrobot/internal/handler"
	"github.com/imam/webugrobot/internal/middleware"
	"github.com/imam/webugrobot/internal/model"
	"github.com/imam/webugrobot/internal/repository"
	"github.com/imam/webugrobot/internal/service"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=ugrobot_db port=5432 sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL: ", err)
	}

	db.AutoMigrate(&model.Penelitian{})

	penelitianRepo := repository.NewPenelitianRepository(db)
	penelitianService := service.NewPenelitianService(penelitianRepo)
	penelitianHandler := handler.NewPenelitianHandler(penelitianService)

	r := gin.Default()

	api := r.Group("/api")
	{
		api.GET("/penelitian", penelitianHandler.GetAll)
		
		protected := api.Group("")
		protected.Use(middleware.Auth())
		{
			adminRoutes := protected.Group("")
			adminRoutes.Use(middleware.RequireRole("admin", "superadmin"))
			{
				adminRoutes.POST("/penelitian", penelitianHandler.Create)
				adminRoutes.PUT("/penelitian/:id", penelitianHandler.Update)
				adminRoutes.DELETE("/penelitian/:id", penelitianHandler.Delete)
			}
		}
	}

	log.Printf("Penelitian Service running on port 8083")
	r.Run(":8083")
}
