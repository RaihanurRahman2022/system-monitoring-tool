package collectors

import (
	"context"
	"time"

	"system-monitoring/internal/config"
	"system-monitoring/pkg/logger"
)

// Result represents the monitoring result for a service
type Result struct {
	ServiceName  string                 `json:"service_name"`
	Status       string                 `json:"status"` // healthy, unhealthy, unknown
	ResponseTime time.Duration          `json:"response_time"`
	ErrorRate    float64                `json:"error_rate"`
	Availability float64                `json:"availability"`
	LastCheck    time.Time              `json:"last_check"`
	Message      string                 `json:"message"`
	Metadata     map[string]interface{} `json:"metadata"`
	StatusCode   int                    `json:"status_code,omitempty"`
	Error        string                 `json:"error,omitempty"`
}

// Collector interface defines the methods for collecting metrics from services
type Collector interface {
	Collect(ctx context.Context) (*Result, error)
	GetServiceName() string
	GetServiceConfig() config.ServiceConfig
}

// BaseCollector provides common functionality for all collectors
type BaseCollector struct {
	serviceName   string
	serviceConfig config.ServiceConfig
	logger        logger.Logger
}

// NewBaseCollector creates a new base collector
func NewBaseCollector(serviceName string, serviceConfig config.ServiceConfig, log logger.Logger) *BaseCollector {
	return &BaseCollector{
		serviceName:   serviceName,
		serviceConfig: serviceConfig,
		logger:        log,
	}
}

// GetServiceName returns the service name
func (b *BaseCollector) GetServiceName() string {
	return b.serviceName
}

// GetServiceConfig returns the service configuration
func (b *BaseCollector) GetServiceConfig() config.ServiceConfig {
	return b.serviceConfig
}

// createResult creates a new monitoring result
func (b *BaseCollector) createResult(status string, responseTime time.Duration, message string) *Result {
	return &Result{
		ServiceName:  b.serviceName,
		Status:       status,
		ResponseTime: responseTime,
		LastCheck:    time.Now(),
		Message:      message,
		Metadata:     make(map[string]interface{}),
	}
}

// createErrorResult creates a result for an error condition
func (b *BaseCollector) createErrorResult(err error, responseTime time.Duration) *Result {
	return &Result{
		ServiceName:  b.serviceName,
		Status:       "unhealthy",
		ResponseTime: responseTime,
		LastCheck:    time.Now(),
		Message:      err.Error(),
		Error:        err.Error(),
		Metadata:     make(map[string]interface{}),
	}
}
