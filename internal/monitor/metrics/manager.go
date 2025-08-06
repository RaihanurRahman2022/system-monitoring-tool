package metrics

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"system-monitoring/internal/config"
	"system-monitoring/internal/monitor/collectors"
	"system-monitoring/pkg/logger"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Manager manages Prometheus metrics collection and exposure
type Manager struct {
	config *config.Config
	logger logger.Logger
	server *http.Server

	// Prometheus metrics
	serviceUp           *prometheus.GaugeVec
	serviceResponseTime *prometheus.HistogramVec
	serviceErrorRate    *prometheus.GaugeVec
	serviceAvailability *prometheus.GaugeVec
	healthCheckTotal    *prometheus.CounterVec
	healthCheckDuration *prometheus.HistogramVec

	mu sync.RWMutex
}

// NewManager creates a new metrics manager
func NewManager(cfg *config.Config, log logger.Logger) (*Manager, error) {
	manager := &Manager{
		config: cfg,
		logger: log,
	}

	// Initialize Prometheus metrics
	if err := manager.initializeMetrics(); err != nil {
		return nil, fmt.Errorf("failed to initialize metrics: %w", err)
	}

	return manager, nil
}

// initializeMetrics initializes all Prometheus metrics
func (m *Manager) initializeMetrics() error {
	// Service up/down metric
	m.serviceUp = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "service_up",
			Help: "Whether the service is up (1) or down (0)",
		},
		[]string{"service", "environment", "project", "type"},
	)

	// Service response time metric
	m.serviceResponseTime = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "service_response_time_seconds",
			Help:    "Service response time in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service", "environment", "project", "type"},
	)

	// Service error rate metric
	m.serviceErrorRate = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "service_error_rate",
			Help: "Service error rate as a percentage",
		},
		[]string{"service", "environment", "project", "type"},
	)

	// Service availability metric
	m.serviceAvailability = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "service_availability",
			Help: "Service availability as a percentage",
		},
		[]string{"service", "environment", "project", "type"},
	)

	// Health check total counter
	m.healthCheckTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "health_check_total",
			Help: "Total number of health checks performed",
		},
		[]string{"service", "environment", "project", "type", "status"},
	)

	// Health check duration histogram
	m.healthCheckDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "health_check_duration_seconds",
			Help:    "Duration of health checks in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service", "environment", "project", "type"},
	)

	// Register metrics with Prometheus
	metrics := []prometheus.Collector{
		m.serviceUp,
		m.serviceResponseTime,
		m.serviceErrorRate,
		m.serviceAvailability,
		m.healthCheckTotal,
		m.healthCheckDuration,
	}

	for _, metric := range metrics {
		if err := prometheus.Register(metric); err != nil {
			return fmt.Errorf("failed to register metric: %w", err)
		}
	}

	return nil
}

// Start starts the metrics HTTP server
func (m *Manager) Start() error {
	if !m.config.Monitoring.Metrics.Enabled {
		m.logger.Info("Metrics server is disabled")
		return nil
	}

	// Create HTTP server
	addr := fmt.Sprintf(":%d", m.config.Monitoring.Metrics.Port)
	m.server = &http.Server{
		Addr:    addr,
		Handler: promhttp.Handler(),
	}

	m.logger.Infof("Starting metrics server on %s", addr)

	// Start server in goroutine
	go func() {
		if err := m.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			m.logger.Errorf("Metrics server error: %v", err)
		}
	}()

	return nil
}

// Stop stops the metrics HTTP server
func (m *Manager) Stop() error {
	if m.server == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return m.server.Shutdown(ctx)
}

// UpdateServiceMetrics updates metrics for a specific service
func (m *Manager) UpdateServiceMetrics(serviceName string, result *collectors.Result) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Get service configuration for labels
	serviceConfig, exists := m.config.GetServiceConfig(serviceName)
	if !exists {
		m.logger.Warnf("Service configuration not found for metrics: %s", serviceName)
		return
	}

	// Prepare labels
	labels := prometheus.Labels{
		"service":     serviceName,
		"environment": serviceConfig.Environment,
		"project":     serviceConfig.Project,
		"type":        serviceConfig.Type,
	}

	// Update service up/down metric
	upValue := 0.0
	if result.Status == "healthy" {
		upValue = 1.0
	}
	m.serviceUp.With(labels).Set(upValue)

	// Update response time metric
	responseTimeSeconds := result.ResponseTime.Seconds()
	m.serviceResponseTime.With(labels).Observe(responseTimeSeconds)

	// Update error rate metric
	m.serviceErrorRate.With(labels).Set(result.ErrorRate)

	// Update availability metric
	m.serviceAvailability.With(labels).Set(result.Availability)

	// Update health check counter
	statusLabels := prometheus.Labels{
		"service":     serviceName,
		"environment": serviceConfig.Environment,
		"project":     serviceConfig.Project,
		"type":        serviceConfig.Type,
		"status":      result.Status,
	}
	m.healthCheckTotal.With(statusLabels).Inc()

	// Update health check duration
	m.healthCheckDuration.With(labels).Observe(responseTimeSeconds)

	m.logger.WithFields(map[string]interface{}{
		"service":       serviceName,
		"status":        result.Status,
		"response_time": result.ResponseTime,
		"error_rate":    result.ErrorRate,
	}).Debug("Updated service metrics")
}

// GetAllMetrics returns all current metrics as a map
func (m *Manager) GetAllMetrics() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	metrics := make(map[string]interface{})

	// This is a simplified version - in a real implementation,
	// you would collect actual metric values from Prometheus
	metrics["timestamp"] = time.Now().Unix()
	metrics["services_monitored"] = len(m.config.Monitoring.Services)
	metrics["metrics_enabled"] = m.config.Monitoring.Metrics.Enabled

	return metrics
}

// GetMetricsForService returns metrics for a specific service
func (m *Manager) GetMetricsForService(serviceName string) map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	serviceConfig, exists := m.config.GetServiceConfig(serviceName)
	if !exists {
		return nil
	}

	metrics := make(map[string]interface{})
	metrics["service_name"] = serviceName
	metrics["environment"] = serviceConfig.Environment
	metrics["project"] = serviceConfig.Project
	metrics["type"] = serviceConfig.Type
	metrics["last_updated"] = time.Now().Unix()

	return metrics
}
