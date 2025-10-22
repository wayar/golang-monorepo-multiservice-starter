package health

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// ServiceHealth represents the health status of a service
type ServiceHealth struct {
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	Endpoint  string    `json:"endpoint"`
	LastCheck time.Time `json:"last_check"`
}

// HealthChecker monitors service health
type HealthChecker struct {
	mu       sync.RWMutex
	services map[string]*ServiceHealth
	interval time.Duration
	client   *http.Client
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(interval time.Duration) *HealthChecker {
	return &HealthChecker{
		services: make(map[string]*ServiceHealth),
		interval: interval,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// RegisterService registers a service for health checking
func (hc *HealthChecker) RegisterService(name, endpoint string) {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	hc.services[name] = &ServiceHealth{
		Name:      name,
		Status:    "unknown",
		Endpoint:  endpoint,
		LastCheck: time.Time{},
	}
}

// Start begins health checking
func (hc *HealthChecker) Start(ctx context.Context) {
	ticker := time.NewTicker(hc.interval)
	defer ticker.Stop()

	// Initial check
	hc.checkAll()

	for {
		select {
		case <-ticker.C:
			hc.checkAll()
		case <-ctx.Done():
			return
		}
	}
}

// checkAll checks health of all registered services
func (hc *HealthChecker) checkAll() {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	for name, service := range hc.services {
		status := hc.checkService(service.Endpoint)
		service.Status = status
		service.LastCheck = time.Now()
		hc.services[name] = service
	}
}

// checkService checks health of a single service
func (hc *HealthChecker) checkService(endpoint string) string {
	// Try to reach service health endpoint
	healthURL := fmt.Sprintf("%s/health", endpoint)
	
	resp, err := hc.client.Get(healthURL)
	if err != nil {
		return "down"
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return "healthy"
	}

	return "unhealthy"
}

// GetServiceHealth returns health status of a service
func (hc *HealthChecker) GetServiceHealth(name string) (*ServiceHealth, bool) {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	health, ok := hc.services[name]
	return health, ok
}

// GetAllHealth returns health status of all services
func (hc *HealthChecker) GetAllHealth() map[string]*ServiceHealth {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	result := make(map[string]*ServiceHealth)
	for name, health := range hc.services {
		result[name] = health
	}

	return result
}

// IsHealthy checks if a service is healthy
func (hc *HealthChecker) IsHealthy(name string) bool {
	hc.mu.RLock()
	defer hc.mu.RUnlock()

	health, ok := hc.services[name]
	if !ok {
		return false
	}

	return health.Status == "healthy"
}
