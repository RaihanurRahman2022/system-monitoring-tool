package monitor

import (
	"context"
	"fmt"
	"sync"
	"time"

	"system-monitoring/internal/config"
	"system-monitoring/internal/monitor/collectors"
	"system-monitoring/internal/monitor/health"
	"system-monitoring/internal/monitor/metrics"
	"system-monitoring/pkg/logger"

	"github.com/robfig/cron/v3"
)

// System represents the monitoring system
type System struct {
	config     *config.Config
	logger     logger.Logger
	collectors map[string]collectors.Collector
	health     *health.Checker
	metrics    *metrics.Manager
	cron       *cron.Cron
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	mu         sync.RWMutex
}

// NewSystem creates a new monitoring system
func NewSystem(cfg *config.Config, log logger.Logger) (*System, error) {
	ctx, cancel := context.WithCancel(context.Background())

	system := &System{
		config:     cfg,
		logger:     log,
		collectors: make(map[string]collectors.Collector),
		cron:       cron.New(cron.WithSeconds()),
		ctx:        ctx,
		cancel:     cancel,
	}

	// Initialize health checker
	healthChecker, err := health.NewChecker(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create health checker: %w", err)
	}
	system.health = healthChecker

	// Initialize metrics manager
	metricsManager, err := metrics.NewManager(cfg, log)
	if err != nil {
		return nil, fmt.Errorf("failed to create metrics manager: %w", err)
	}
	system.metrics = metricsManager

	// Initialize collectors for each service
	if err := system.initializeCollectors(); err != nil {
		return nil, fmt.Errorf("failed to initialize collectors: %w", err)
	}

	return system, nil
}

// Start starts the monitoring system
func (s *System) Start() error {
	s.logger.Info("Starting monitoring system")

	// Start metrics server if enabled
	if s.config.Monitoring.Metrics.Enabled {
		go func() {
			if err := s.metrics.Start(); err != nil {
				s.logger.Errorf("Failed to start metrics server: %v", err)
			}
		}()
	}

	// Schedule monitoring jobs
	s.scheduleMonitoringJobs()

	// Start cron scheduler
	s.cron.Start()

	s.logger.Info("Monitoring system started successfully")
	return nil
}

// Stop stops the monitoring system
func (s *System) Stop() error {
	s.logger.Info("Stopping monitoring system")

	// Cancel context
	s.cancel()

	// Stop cron scheduler
	ctx := s.cron.Stop()
	<-ctx.Done()

	// Stop metrics server
	if s.config.Monitoring.Metrics.Enabled {
		if err := s.metrics.Stop(); err != nil {
			s.logger.Errorf("Failed to stop metrics server: %v", err)
		}
	}

	// Wait for all goroutines to finish
	s.wg.Wait()

	s.logger.Info("Monitoring system stopped")
	return nil
}

// initializeCollectors initializes collectors for all configured services
func (s *System) initializeCollectors() error {
	for serviceName, serviceConfig := range s.config.Monitoring.Services {
		collector, err := s.createCollector(serviceName, serviceConfig)
		if err != nil {
			s.logger.Errorf("Failed to create collector for service %s: %v", serviceName, err)
			continue
		}
		s.collectors[serviceName] = collector
		s.logger.Infof("Initialized collector for service: %s", serviceName)
	}

	return nil
}

// createCollector creates a collector based on service type
func (s *System) createCollector(serviceName string, serviceConfig config.ServiceConfig) (collectors.Collector, error) {
	switch serviceConfig.Type {
	case "http":
		return collectors.NewHTTPCollector(serviceName, serviceConfig, s.logger)
	case "tcp":
		return collectors.NewTCPCollector(serviceName, serviceConfig, s.logger)
	case "custom":
		return collectors.NewCustomCollector(serviceName, serviceConfig, s.logger)
	default:
		return nil, fmt.Errorf("unsupported service type: %s", serviceConfig.Type)
	}
}

// scheduleMonitoringJobs schedules monitoring jobs for all services
func (s *System) scheduleMonitoringJobs() {
	interval := s.config.Monitoring.Interval
	if interval <= 0 {
		interval = 60 // default to 60 seconds
	}

	// Schedule job to run every interval seconds
	spec := fmt.Sprintf("*/%d * * * * *", interval)
	_, err := s.cron.AddFunc(spec, s.runMonitoringCycle)
	if err != nil {
		s.logger.Errorf("Failed to schedule monitoring job: %v", err)
	}

	s.logger.Infof("Scheduled monitoring job to run every %d seconds", interval)
}

// runMonitoringCycle runs a complete monitoring cycle for all services
func (s *System) runMonitoringCycle() {
	s.wg.Add(1)
	defer s.wg.Done()

	s.logger.Debug("Starting monitoring cycle")

	var wg sync.WaitGroup
	for serviceName, collector := range s.collectors {
		wg.Add(1)
		go func(name string, col collectors.Collector) {
			defer wg.Done()
			s.monitorService(name, col)
		}(serviceName, collector)
	}

	wg.Wait()
	s.logger.Debug("Completed monitoring cycle")
}

// monitorService monitors a single service
func (s *System) monitorService(serviceName string, collector collectors.Collector) {
	ctx, cancel := context.WithTimeout(s.ctx, time.Duration(s.config.Monitoring.Timeout)*time.Second)
	defer cancel()

	// Collect metrics
	result, err := collector.Collect(ctx)
	if err != nil {
		s.logger.Errorf("Failed to collect metrics for service %s: %v", serviceName, err)
		return
	}

	// Update metrics
	s.mu.Lock()
	s.metrics.UpdateServiceMetrics(serviceName, result)
	s.mu.Unlock()

	// Check health
	healthStatus := s.health.CheckService(serviceName, result)
	if healthStatus.Status != "healthy" {
		s.logger.Warnf("Service %s health check failed: %s", serviceName, healthStatus.Message)
	}

	// Log monitoring result
	s.logger.WithFields(map[string]interface{}{
		"service":       serviceName,
		"status":        result.Status,
		"response_time": result.ResponseTime,
		"error_rate":    result.ErrorRate,
	}).Debug("Service monitoring completed")
}

// GetServiceStatus returns the current status of a service
func (s *System) GetServiceStatus(serviceName string) (*collectors.Result, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	collector, exists := s.collectors[serviceName]
	if !exists {
		return nil, fmt.Errorf("service %s not found", serviceName)
	}

	ctx, cancel := context.WithTimeout(s.ctx, time.Duration(s.config.Monitoring.Timeout)*time.Second)
	defer cancel()

	return collector.Collect(ctx)
}

// GetAllServicesStatus returns the status of all services
func (s *System) GetAllServicesStatus() map[string]*collectors.Result {
	s.mu.RLock()
	defer s.mu.RUnlock()

	results := make(map[string]*collectors.Result)
	for serviceName, collector := range s.collectors {
		ctx, cancel := context.WithTimeout(s.ctx, time.Duration(s.config.Monitoring.Timeout)*time.Second)
		result, err := collector.Collect(ctx)
		cancel()

		if err != nil {
			s.logger.Errorf("Failed to get status for service %s: %v", serviceName, err)
			continue
		}
		results[serviceName] = result
	}

	return results
}

// GetMetrics returns the current metrics
func (s *System) GetMetrics() map[string]interface{} {
	return s.metrics.GetAllMetrics()
}

// GetHealthStatus returns the health status of all services
func (s *System) GetHealthStatus() map[string]*health.Status {
	return s.health.GetAllStatuses()
}
