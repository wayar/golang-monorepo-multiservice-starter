package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/wayar/golang-monorepo-multiservice-starter/lib/config"
	"github.com/wayar/golang-monorepo-multiservice-starter/lib/logger"
)

// ServiceRegistry holds service endpoints
type ServiceRegistry struct {
	services map[string]string
}

// NewServiceRegistry creates a new service registry
func NewServiceRegistry() *ServiceRegistry {
	return &ServiceRegistry{
		services: make(map[string]string),
	}
}

// Register registers a service with its endpoint
func (s *ServiceRegistry) Register(name, endpoint string) {
	s.services[name] = endpoint
}

// GetEndpoint retrieves a service endpoint
func (s *ServiceRegistry) GetEndpoint(name string) (string, bool) {
	endpoint, ok := s.services[name]
	return endpoint, ok
}

// ProxyHandler handles proxying requests to services
func ProxyHandler(registry *ServiceRegistry) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		
		// Extract service name from path (/api/service-name/...)
		parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
		if len(parts) < 2 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid path format"})
			return
		}

		// Determine service from path
		var serviceName string
		if parts[1] == "users" {
			serviceName = "user-service"
		} else if parts[1] == "orders" {
			serviceName = "order-service"
		} else {
			c.JSON(http.StatusNotFound, gin.H{"error": "Service not found"})
			return
		}

		// Get service endpoint
		endpoint, ok := registry.GetEndpoint(serviceName)
		if !ok {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Service unavailable"})
			return
		}

		// Parse target URL
		target, err := url.Parse(endpoint)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse service URL"})
			return
		}

		// Create reverse proxy
		proxy := httputil.NewSingleHostReverseProxy(target)
		
		// Modify request
		c.Request.URL.Host = target.Host
		c.Request.URL.Scheme = target.Scheme
		c.Request.Header.Set("X-Forwarded-Host", c.Request.Header.Get("Host"))
		c.Request.Host = target.Host

		// Serve
		proxy.ServeHTTP(c.Writer, c.Request)
	}
}

func main() {
	// Load configuration
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	lgr := logger.New()
	lgr.Info("Starting API Gateway...")

	// Initialize service registry
	registry := NewServiceRegistry()
	registry.Register("user-service", "http://localhost:8081")
	registry.Register("order-service", "http://localhost:8082")

	// Setup router
	router := gin.Default()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// Service discovery endpoint
	router.GET("/services", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"services": registry.services})
	})

	// Proxy all /api/* requests
	router.Any("/api/*path", ProxyHandler(registry))

	// Start server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	lgr.Info("API Gateway listening on %s", addr)
	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
