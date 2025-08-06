package health

import (
	"fmt"
	"sync"
	"time"

	"system-monitoring/internal/config"
	"system-monitoring/internal/monitor/collectors"
	"system-monitoring/pkg/logger"
)

// Status represents the health status of a service
type Status struct {
	ServiceName  string                 `json:"service_name"`
	Status       string                 `json:"status"` // healthy, unhealthy, warning, unknown
	Message      string                 `json:"message"`
	LastCheck    time.Time              `json:"last_check"`
	ResponseTime time.Duration          `json:"response_time"`
	ErrorRate    float64                `json:"error_rate"`
	Availability float64                `json:"availability"`
	Thresholds   config.ThresholdConfig `json:"thresholds"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// Checker manages health checks for all services
type Checker struct {
	config *config.Config
	logger logger.Logger
	status map[string]*Status
	mu     sync.RWMutex
}

// NewChecker creates a new health checker
func NewChecker(cfg *config.Config, log logger.Logger) (*Checker, error) {
	return &Checker{
		config: cfg,
		logger: log,
		status: make(map[string]*Status),
	}, nil
}

// CheckService evaluates the health of a service based on monitoring results
func (c *Checker) CheckService(serviceName string, result *collectors.Result) *Status {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Get service configuration
	serviceConfig, exists := c.config.GetServiceConfig(serviceName)
	if !exists {
		c.logger.Warnf("Service configuration not found for %s", serviceName)
		return &Status{
			ServiceName: serviceName,
			Status:      "unknown",
			Message:     "Service configuration not found",
			LastCheck:   time.Now(),
		}
	}

	// Create health status
	status := &Status{
		ServiceName:  serviceName,
		LastCheck:    time.Now(),
		ResponseTime: result.ResponseTime,
		ErrorRate:    result.ErrorRate,
		Availability: result.Availability,
		Thresholds:   serviceConfig.Thresholds,
		Metadata:     make(map[string]interface{}),
	}

	// Evaluate health based on result and thresholds
	status.Status, status.Message = c.evaluateHealth(result, serviceConfig.Thresholds)

	// Store status
	c.status[serviceName] = status

	// Log health check result
	c.logger.WithFields(map[string]interface{}{
		"service":       serviceName,
		"status":        status.Status,
		"response_time": result.ResponseTime,
		"error_rate":    result.ErrorRate,
		"message":       status.Message,
	}).Debug("Health check completed")

	return status
}

// evaluateHealth determines the health status based on metrics and thresholds
func (c *Checker) evaluateHealth(result *collectors.Result, thresholds config.ThresholdConfig) (string, string) {
	// Check if service is responding
	if result.Status == "unhealthy" {
		return "unhealthy", "Service is not responding"
	}

	// Check response time threshold
	if thresholds.ResponseTime > 0 && result.ResponseTime > time.Duration(thresholds.ResponseTime)*time.Millisecond {
		return "warning", "Response time exceeds threshold"
	}

	// Check error rate threshold
	if thresholds.ErrorRate > 0 && result.ErrorRate > thresholds.ErrorRate {
		return "unhealthy", "Error rate exceeds threshold"
	}

	// Check availability threshold
	if thresholds.Availability > 0 && result.Availability < thresholds.Availability {
		return "unhealthy", "Availability below threshold"
	}

	// All checks passed
	return "healthy", "Service is healthy"
}

// GetStatus returns the health status of a specific service
func (c *Checker) GetStatus(serviceName string) *Status {
	c.mu.RLock()
	defer c.mu.RUnlock()

	status, exists := c.status[serviceName]
	if !exists {
		return &Status{
			ServiceName: serviceName,
			Status:      "unknown",
			Message:     "No health data available",
			LastCheck:   time.Now(),
		}
	}

	return status
}

// GetAllStatuses returns the health status of all services
func (c *Checker) GetAllStatuses() map[string]*Status {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Create a copy to avoid race conditions
	statuses := make(map[string]*Status)
	for serviceName, status := range c.status {
		statuses[serviceName] = status
	}

	return statuses
}

// GetServicesByHealthStatus returns services grouped by health status
func (c *Checker) GetServicesByHealthStatus() map[string][]string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	grouped := make(map[string][]string)

	for serviceName, status := range c.status {
		grouped[status.Status] = append(grouped[status.Status], serviceName)
	}

	return grouped
}

// GetUnhealthyServices returns all services with unhealthy status
func (c *Checker) GetUnhealthyServices() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var unhealthy []string
	for serviceName, status := range c.status {
		if status.Status == "unhealthy" {
			unhealthy = append(unhealthy, serviceName)
		}
	}

	return unhealthy
}

// GetWarningServices returns all services with warning status
func (c *Checker) GetWarningServices() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var warnings []string
	for serviceName, status := range c.status {
		if status.Status == "warning" {
			warnings = append(warnings, serviceName)
		}
	}

	return warnings
}

// GetHealthyServices returns all services with healthy status
func (c *Checker) GetHealthyServices() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var healthy []string
	for serviceName, status := range c.status {
		if status.Status == "healthy" {
			healthy = append(healthy, serviceName)
		}
	}

	return healthy
}

// GetOverallHealth returns the overall health status
func (c *Checker) GetOverallHealth() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	total := len(c.status)
	if total == 0 {
		return map[string]interface{}{
			"status":  "unknown",
			"message": "No services configured",
			"total":   0,
		}
	}

	healthy := 0
	unhealthy := 0
	warning := 0

	for _, status := range c.status {
		switch status.Status {
		case "healthy":
			healthy++
		case "unhealthy":
			unhealthy++
		case "warning":
			warning++
		}
	}

	overallStatus := "healthy"
	message := "All services are healthy"

	if unhealthy > 0 {
		overallStatus = "unhealthy"
		message = fmt.Sprintf("%d services are unhealthy", unhealthy)
	} else if warning > 0 {
		overallStatus = "warning"
		message = fmt.Sprintf("%d services have warnings", warning)
	}

	return map[string]interface{}{
		"status":    overallStatus,
		"message":   message,
		"total":     total,
		"healthy":   healthy,
		"unhealthy": unhealthy,
		"warning":   warning,
	}
}
