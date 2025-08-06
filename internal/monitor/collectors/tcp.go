package collectors

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"system-monitoring/internal/config"
	"system-monitoring/pkg/logger"
)

// TCPCollector monitors TCP-based services
type TCPCollector struct {
	*BaseCollector
}

// NewTCPCollector creates a new TCP collector
func NewTCPCollector(serviceName string, serviceConfig config.ServiceConfig, log logger.Logger) (*TCPCollector, error) {
	base := NewBaseCollector(serviceName, serviceConfig, log)

	return &TCPCollector{
		BaseCollector: base,
	}, nil
}

// Collect performs TCP connection check and collects metrics
func (t *TCPCollector) Collect(ctx context.Context) (*Result, error) {
	start := time.Now()

	// Get the URL (should be in format host:port)
	url := t.serviceConfig.URL
	if t.serviceConfig.HealthCheck != "" {
		url = t.serviceConfig.HealthCheck
	}

	if url == "" {
		return t.createErrorResult(fmt.Errorf("no URL specified for service %s", t.serviceName), time.Since(start)), nil
	}

	// Ensure URL has port
	if !strings.Contains(url, ":") {
		// Try to determine port based on service type
		port := t.getDefaultPort()
		url = fmt.Sprintf("%s:%s", url, port)
	}

	// Create dialer with timeout
	timeout := t.serviceConfig.Timeout
	if timeout == 0 {
		timeout = 10 // default 10 seconds
	}

	dialer := &net.Dialer{
		Timeout: time.Duration(timeout) * time.Second,
	}

	// Attempt TCP connection
	conn, err := dialer.DialContext(ctx, "tcp", url)
	responseTime := time.Since(start)

	if err != nil {
		t.logger.WithFields(map[string]interface{}{
			"service": t.serviceName,
			"url":     url,
			"error":   err.Error(),
		}).Debug("TCP connection failed")

		return t.createErrorResult(err, responseTime), nil
	}

	// Connection successful, close it
	conn.Close()

	// Create successful result
	result := t.createResult("healthy", responseTime, "TCP connection successful")
	result.Availability = 100.0
	result.ErrorRate = 0.0

	// Add connection metadata
	result.Metadata["url"] = url
	result.Metadata["connection_time"] = responseTime.String()

	// Log successful check
	t.logger.WithFields(map[string]interface{}{
		"service":       t.serviceName,
		"url":           url,
		"response_time": responseTime,
		"status":        "healthy",
	}).Debug("TCP health check completed")

	return result, nil
}

// getDefaultPort returns the default port based on service configuration
func (t *TCPCollector) getDefaultPort() string {
	// Common default ports
	defaultPorts := map[string]string{
		"mysql":         "3306",
		"postgres":      "5432",
		"redis":         "6379",
		"mongodb":       "27017",
		"rabbitmq":      "5672",
		"elasticsearch": "9200",
		"kafka":         "9092",
		"zookeeper":     "2181",
		"cassandra":     "9042",
		"memcached":     "11211",
	}

	// Try to determine port from service name or type
	serviceName := strings.ToLower(t.serviceName)
	for key, port := range defaultPorts {
		if strings.Contains(serviceName, key) {
			return port
		}
	}

	// Default to 80 if no specific port found
	return "80"
}
