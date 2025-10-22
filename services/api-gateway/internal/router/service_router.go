package router

import (
	"fmt"
	"strings"
)

// ServiceRouter handles service routing logic
type ServiceRouter struct {
	routes map[string]string
}

// NewServiceRouter creates a new service router
func NewServiceRouter() *ServiceRouter {
	return &ServiceRouter{
		routes: make(map[string]string),
	}
}

// RegisterRoute registers a route pattern to service mapping
func (r *ServiceRouter) RegisterRoute(pattern, serviceName string) {
	r.routes[pattern] = serviceName
}

// ResolveService resolves which service should handle the request
func (r *ServiceRouter) ResolveService(path string) (string, error) {
	// Extract the first path segment after /api/
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	
	if len(parts) < 2 || parts[0] != "api" {
		return "", fmt.Errorf("invalid path format: %s", path)
	}

	resource := parts[1]

	// Map resource to service
	serviceMap := map[string]string{
		"users":  "user-service",
		"orders": "order-service",
	}

	service, ok := serviceMap[resource]
	if !ok {
		return "", fmt.Errorf("no service found for resource: %s", resource)
	}

	return service, nil
}

// GetRoutePattern extracts the route pattern from a path
func (r *ServiceRouter) GetRoutePattern(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) < 2 {
		return path
	}
	return "/" + parts[1]
}
