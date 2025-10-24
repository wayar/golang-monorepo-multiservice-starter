package main

import (
	"context"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/wayar/golang-monorepo-multiservice-starter/lib/config"
	"github.com/wayar/golang-monorepo-multiservice-starter/lib/logger"
	"github.com/wayar/golang-monorepo-multiservice-starter/plugin/database"
	"github.com/wayar/golang-monorepo-multiservice-starter/plugin/queue"
	httpHandler "github.com/wayar/golang-monorepo-multiservice-starter/services/order-service/delivery/http"
	"github.com/wayar/golang-monorepo-multiservice-starter/services/order-service/repository"
	"github.com/wayar/golang-monorepo-multiservice-starter/services/order-service/usecase"
)

func main() {
	// Load configuration
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	lgr := logger.New()
	lgr.Info("Starting Order Service...")

	ctx := context.Background()

	// Initialize MongoDB plugin
	mongoPlugin := database.NewMongoDB(cfg.Database.MongoDB)
	if err := mongoPlugin.Connect(ctx); err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoPlugin.Disconnect(ctx)
	lgr.Info("Connected to MongoDB")

	// Initialize RabbitMQ plugin
	rabbitMQPlugin := queue.NewRabbitMQ(cfg.RabbitMQ)
	if err := rabbitMQPlugin.Connect(ctx); err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer rabbitMQPlugin.Disconnect(ctx)
	lgr.Info("Connected to RabbitMQ")

	// Initialize repository
	orderRepo := repository.NewMongoDBOrderRepository(mongoPlugin)

	// Initialize usecase
	orderUsecase := usecase.NewOrderUsecase(orderRepo, rabbitMQPlugin)

	// Initialize HTTP handler
	orderHandler := httpHandler.NewOrderHandler(orderUsecase)

	// Setup routes
	router := gin.Default()
	
	api := router.Group("/api")
	{
		orders := api.Group("/orders")
		{
			orders.POST("", orderHandler.CreateOrder)
			orders.GET("/:id", orderHandler.GetOrder)
			orders.GET("/user/:userId", orderHandler.GetUserOrders)
			orders.PUT("/:id/status", orderHandler.UpdateOrderStatus)
		}
	}

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	lgr.Info("Order Service listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
