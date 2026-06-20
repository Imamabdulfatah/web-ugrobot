package main

import (
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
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

	log.Println("Connected to PostgreSQL!")

	// Auto Migrate the schema
	if err := db.AutoMigrate(&model.Blog{}, &model.User{}, &model.Information{}, &model.Penelitian{}, &model.Modul{}); err != nil {
		log.Fatal("Failed to migrate database schema: ", err)
	}

	// Seed Admin
	var adminUser model.User
	if err := db.Where("email = ?", "admin@ugrobot.com").First(&adminUser).Error; err != nil {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("adminpassword"), bcrypt.DefaultCost)
		admin := model.User{
			Name:         "Admin Default",
			Email:        "admin@ugrobot.com",
			PasswordHash: string(hashedPassword),
			Role:         "admin",
			IsOnboarded:  true,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		db.Create(&admin)
		log.Println("Default admin account created")
	}

	// Seed Superadmin
	var superadminUser model.User
	if err := db.Where("email = ?", "superadmin@ugrobot.com").First(&superadminUser).Error; err != nil {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("superadmin"), bcrypt.DefaultCost)
		superadmin := model.User{
			Name:         "Superadmin",
			Email:        "superadmin@ugrobot.com",
			PasswordHash: string(hashedPassword),
			Role:         "superadmin",
			IsOnboarded:  true,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		db.Create(&superadmin)
		log.Println("Default superadmin account created")
	}

	blogRepo := repository.NewBlogRepository(db)
	blogService := service.NewBlogService(blogRepo)
	blogHandler := handler.NewBlogHandler(blogService)

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo)
	authHandler := handler.NewAuthHandler(authService)

	infoRepo := repository.NewInformationRepository(db)
	infoService := service.NewInformationService(infoRepo)
	infoHandler := handler.NewInformationHandler(infoService)

	penelitianRepo := repository.NewPenelitianRepository(db)
	penelitianService := service.NewPenelitianService(penelitianRepo)
	penelitianHandler := handler.NewPenelitianHandler(penelitianService)

	modulRepo := repository.NewModulRepository(db)
	modulService := service.NewModulService(modulRepo)
	modulHandler := handler.NewModulHandler(modulService)

	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	statsHandler := handler.NewStatsHandler(db)

	r := gin.Default()

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(config))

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

		api.GET("/information", infoHandler.GetAll)
		api.GET("/penelitian", penelitianHandler.GetAll)
		api.GET("/modul", modulHandler.GetAll)
		
		protected := api.Group("")
		protected.Use(middleware.Auth())
		{
			// Onboarding route - any authenticated user
			protected.PUT("/users/onboarding", userHandler.Onboarding)

			// Admin & Superadmin routes
			adminRoutes := protected.Group("")
			adminRoutes.Use(middleware.RequireRole("admin", "superadmin"))
			{
				adminRoutes.GET("/dashboard/stats", statsHandler.GetDashboardStats)
				adminRoutes.POST("/information", infoHandler.Create)
				adminRoutes.PUT("/information/:id", infoHandler.Update)
				adminRoutes.DELETE("/information/:id", infoHandler.Delete)

				adminRoutes.POST("/penelitian", penelitianHandler.Create)
				adminRoutes.PUT("/penelitian/:id", penelitianHandler.Update)
				adminRoutes.DELETE("/penelitian/:id", penelitianHandler.Delete)

				adminRoutes.POST("/modul", modulHandler.Create)
				adminRoutes.PUT("/modul/:id", modulHandler.Update)
				adminRoutes.DELETE("/modul/:id", modulHandler.Delete)
			}

			// Superadmin routes
			superadminRoutes := protected.Group("")
			superadminRoutes.Use(middleware.RequireRole("superadmin"))
			{
				superadminRoutes.GET("/users", userHandler.GetAll)
				superadminRoutes.PUT("/users/:id/role", userHandler.UpdateRole)
				superadminRoutes.DELETE("/users/:id", userHandler.Delete)
			}
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)
	r.Run(":" + port)
}
