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

	db.AutoMigrate(&model.Information{}, &model.LabSchedule{})

	infoRepo := repository.NewInformationRepository(db)
	infoService := service.NewInformationService(infoRepo)
	infoHandler := handler.NewInformationHandler(infoService)

	labScheduleRepo := repository.NewLabScheduleRepository(db)
	labScheduleService := service.NewLabScheduleService(labScheduleRepo)
	labScheduleHandler := handler.NewLabScheduleHandler(labScheduleService)

	r := gin.Default()

	api := r.Group("/api")
	{
		api.GET("/information", infoHandler.GetAll)
		api.GET("/information/:slug", infoHandler.GetBySlug)
		api.GET("/lab-schedules", labScheduleHandler.GetAll)
		
		protected := api.Group("")
		protected.Use(middleware.Auth())
		{
			adminRoutes := protected.Group("")
			adminRoutes.Use(middleware.RequireRole("admin", "superadmin"))
			{
				adminRoutes.POST("/information", infoHandler.Create)
				adminRoutes.PUT("/information/:id", infoHandler.Update)
				adminRoutes.DELETE("/information/:id", infoHandler.Delete)

				adminRoutes.POST("/lab-schedules", labScheduleHandler.Create)
				adminRoutes.PUT("/lab-schedules/:id", labScheduleHandler.Update)
				adminRoutes.DELETE("/lab-schedules/:id", labScheduleHandler.Delete)
			}
		}
	}

	log.Printf("Information Service running on port 8082")
	r.Run(":8082")
}
