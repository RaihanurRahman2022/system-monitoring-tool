package collectors

import (
	"context"
	"fmt"
	"time"

	"system-monitoring/internal/config"
	"system-monitoring/pkg/logger"

	"github.com/go-resty/resty/v2"
)

// HTTPCollector monitors HTTP/HTTPS services
type HTTPCollector struct {
	*BaseCollector
	client *resty.Client
}

// NewHTTPCollector creates a new HTTP collector
func NewHTTPCollector(serviceName string, serviceConfig config.ServiceConfig, log logger.Logger) (*HTTPCollector, error) {
	base := NewBaseCollector(serviceName, serviceConfig, log)

	// Create HTTP client with custom configuration
	client := resty.New()

	// Set timeout
	timeout := serviceConfig.Timeout
	if timeout == 0 {
		timeout = 10 // default 10 seconds
	}
	client.SetTimeout(time.Duration(timeout) * time.Second)

	// Set retry configuration
	retries := serviceConfig.Retries
	if retries == 0 {
		retries = 3 // default 3 retries
	}
	client.SetRetryCount(retries)
	client.SetRetryWaitTime(1 * time.Second)
	client.SetRetryMaxWaitTime(5 * time.Second)

	// Add custom headers if specified
	if len(serviceConfig.Headers) > 0 {
		client.SetHeaders(serviceConfig.Headers)
	}

	return &HTTPCollector{
		BaseCollector: base,
		client:        client,
	}, nil
}

// Collect performs HTTP health check and collects metrics
func (h *HTTPCollector) Collect(ctx context.Context) (*Result, error) {
	start := time.Now()

	// Determine the URL to check
	url := h.serviceConfig.URL
	if h.serviceConfig.HealthCheck != "" {
		url = h.serviceConfig.HealthCheck
	}

	if url == "" {
		return h.createErrorResult(fmt.Errorf("no URL specified for service %s", h.serviceName), time.Since(start)), nil
	}

	// Create request with context
	req := h.client.R().SetContext(ctx)

	// Perform HTTP request
	resp, err := req.Get(url)
	responseTime := time.Since(start)

	if err != nil {
		h.logger.WithFields(map[string]interface{}{
			"service": h.serviceName,
			"url":     url,
			"error":   err.Error(),
		}).Debug("HTTP request failed")

		return h.createErrorResult(err, responseTime), nil
	}

	// Check response status
	statusCode := resp.StatusCode()
	status := "healthy"
	message := "Service is responding normally"

	// Determine health status based on status code
	if statusCode >= 400 {
		status = "unhealthy"
		message = fmt.Sprintf("Service returned error status code: %d", statusCode)
	} else if statusCode >= 300 {
		status = "healthy"
		message = fmt.Sprintf("Service returned redirect status code: %d", statusCode)
	}

	// Create result
	result := h.createResult(status, responseTime, message)
	result.StatusCode = statusCode
	result.Availability = 100.0 // Will be calculated over time
	result.ErrorRate = 0.0      // Will be calculated over time

	// Add response metadata
	result.Metadata["status_code"] = statusCode
	result.Metadata["content_length"] = len(resp.Body())
	result.Metadata["url"] = url

	// Log successful check
	h.logger.WithFields(map[string]interface{}{
		"service":       h.serviceName,
		"url":           url,
		"status_code":   statusCode,
		"response_time": responseTime,
		"status":        status,
	}).Debug("HTTP health check completed")

	return result, nil
}
