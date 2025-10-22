package main

import (
	"context"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/paxel/monorepo/lib/config"
	"github.com/paxel/monorepo/lib/logger"
	"github.com/paxel/monorepo/plugin/cache"
	"github.com/paxel/monorepo/plugin/database"
	httpHandler "github.com/paxel/monorepo/services/user-service/delivery/http"
	"github.com/paxel/monorepo/services/user-service/repository"
	"github.com/paxel/monorepo/services/user-service/usecase"
)

func main() {
	// Load configuration
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	lgr := logger.New()
	lgr.Info("Starting User Service...")

	ctx := context.Background()

	// Initialize MySQL plugin
	mysqlPlugin := database.NewMySQL(cfg.Database.MySQL)
	if err := mysqlPlugin.Connect(ctx); err != nil {
		log.Fatalf("Failed to connect to MySQL: %v", err)
	}
	defer mysqlPlugin.Disconnect(ctx)
	lgr.Info("Connected to MySQL")

	// Initialize Redis plugin
	redisPlugin := cache.NewRedis(cfg.Redis)
	if err := redisPlugin.Connect(ctx); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisPlugin.Disconnect(ctx)
	lgr.Info("Connected to Redis")

	// Initialize repository
	userRepo := repository.NewMySQLUserRepository(mysqlPlugin)

	// Initialize usecase
	userUsecase := usecase.NewUserUsecase(userRepo)

	// Initialize HTTP handler
	userHandler := httpHandler.NewUserHandler(userUsecase)

	// Setup routes
	router := gin.Default()
	
	api := router.Group("/api")
	{
		users := api.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			users.GET("/:id", userHandler.GetUser)
			users.GET("", userHandler.ListUsers)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
		}
	}

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	lgr.Info("User Service listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
