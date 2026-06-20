package main

import (
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/imam/webugrobot/internal/handler"
	"github.com/imam/webugrobot/internal/middleware"
	"github.com/imam/webugrobot/internal/model"
	"github.com/imam/webugrobot/internal/repository"
	"github.com/imam/webugrobot/internal/service"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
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

	// Auto Migrate schemas for Auth Service
	db.AutoMigrate(&model.Blog{}, &model.User{})

	adminEmail := os.Getenv("DEFAULT_ADMIN_EMAIL")
	if adminEmail == "" {
		adminEmail = "admin@ugrobot.com"
	}
	adminPassword := os.Getenv("DEFAULT_ADMIN_PASSWORD")
	if adminPassword == "" {
		adminPassword = "changeme_admin"
	}

	// Seed Admin
	var adminUser model.User
	if err := db.Where("email = ?", adminEmail).First(&adminUser).Error; err != nil {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
		admin := model.User{
			Name:         "Admin Default",
			Email:        adminEmail,
			PasswordHash: string(hashedPassword),
			Role:         "admin",
			IsOnboarded:  true,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		db.Create(&admin)
	}

	superadminEmail := os.Getenv("DEFAULT_SUPERADMIN_EMAIL")
	if superadminEmail == "" {
		superadminEmail = "superadmin@ugrobot.com"
	}
	superadminPassword := os.Getenv("DEFAULT_SUPERADMIN_PASSWORD")
	if superadminPassword == "" {
		superadminPassword = "changeme_superadmin"
	}

	// Seed Superadmin
	var superadminUser model.User
	if err := db.Where("email = ?", superadminEmail).First(&superadminUser).Error; err != nil {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(superadminPassword), bcrypt.DefaultCost)
		superadmin := model.User{
			Name:         "Superadmin",
			Email:        superadminEmail,
			PasswordHash: string(hashedPassword),
			Role:         "superadmin",
			IsOnboarded:  true,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		db.Create(&superadmin)
	}

	blogRepo := repository.NewBlogRepository(db)
	blogService := service.NewBlogService(blogRepo)
	blogHandler := handler.NewBlogHandler(blogService)

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo)
	authHandler := handler.NewAuthHandler(authService)

	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	statsHandler := handler.NewStatsHandler(db)

	r := gin.Default()

	api := r.Group("/api")
	{
		api.GET("/blogs", blogHandler.GetAll)
		api.GET("/blogs/:id", blogHandler.GetByID)
		api.POST("/blogs", blogHandler.Create)
		api.PUT("/blogs/:id", blogHandler.Update)
		api.DELETE("/blogs/:id", blogHandler.Delete)
		
		api.POST("/register", authHandler.Register)
		api.POST("/login", authHandler.Login)
		api.POST("/auth/google", authHandler.GoogleLogin)
		api.GET("/auth/studentsite/captcha", authHandler.GetStudentsiteCaptcha)
		api.POST("/auth/studentsite", authHandler.StudentsiteLogin)

		protected := api.Group("")
		protected.Use(middleware.Auth())
		{
			protected.PUT("/users/onboarding", userHandler.Onboarding)
			protected.GET("/profile", userHandler.GetProfile)
			protected.PUT("/profile", userHandler.UpdateProfile)

			adminRoutes := protected.Group("")
			adminRoutes.Use(middleware.RequireRole("admin", "superadmin"))
			{
				adminRoutes.GET("/dashboard/stats", statsHandler.GetDashboardStats)
			}

			superadminRoutes := protected.Group("")
			superadminRoutes.Use(middleware.RequireRole("superadmin"))
			{
				superadminRoutes.GET("/users", userHandler.GetAll)
				superadminRoutes.PUT("/users/:id/role", userHandler.UpdateRole)
				superadminRoutes.DELETE("/users/:id", userHandler.Delete)
			}
		}
	}

	log.Printf("Auth Service running on port 8081")
	r.Run(":8081")
}
