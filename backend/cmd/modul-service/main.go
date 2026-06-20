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

	db.AutoMigrate(&model.Modul{})

	modulRepo := repository.NewModulRepository(db)
	modulService := service.NewModulService(modulRepo)
	modulHandler := handler.NewModulHandler(modulService)

	r := gin.Default()

	api := r.Group("/api")
	{
		api.GET("/modul", modulHandler.GetAll)
		
		protected := api.Group("")
		protected.Use(middleware.Auth())
		{
			adminRoutes := protected.Group("")
			adminRoutes.Use(middleware.RequireRole("admin", "superadmin"))
			{
				adminRoutes.POST("/modul", modulHandler.Create)
				adminRoutes.PUT("/modul/:id", modulHandler.Update)
				adminRoutes.DELETE("/modul/:id", modulHandler.Delete)
			}
		}
	}

	log.Printf("Modul Service running on port 8084")
	r.Run(":8084")
}
