package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"system-monitoring/internal/config"
	"system-monitoring/internal/monitor"
	"system-monitoring/pkg/logger"

	"github.com/gin-contrib/cors"
	ginzap "github.com/gin-contrib/zap"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Server represents the HTTP server
type Server struct {
	config        *config.Config
	monitorSystem *monitor.System
	logger        logger.Logger
	router        *gin.Engine
	server        *http.Server
}

// New creates a new HTTP server
func New(cfg *config.Config, monitorSystem *monitor.System, log logger.Logger) *Server {
	// Create Gin router
	router := gin.New()

	// Create server instance
	server := &Server{
		config:        cfg,
		monitorSystem: monitorSystem,
		logger:        log,
		router:        router,
	}

	// Setup middleware and routes
	server.setupMiddleware()
	server.setupRoutes()

	return server
}

// setupMiddleware configures Gin middleware
func (s *Server) setupMiddleware() {
	// Recovery middleware
	s.router.Use(gin.Recovery())

	// CORS middleware
	corsConfig := cors.DefaultConfig()
	if len(s.config.Server.AllowedOrigins) > 0 {
		corsConfig.AllowOrigins = s.config.Server.AllowedOrigins
	} else {
		corsConfig.AllowAllOrigins = true
	}
	s.router.Use(cors.New(corsConfig))

	// Logging middleware
	if s.config.Environment == "production" {
		// Use structured logging in production
		zapLogger, _ := zap.NewProduction()
		s.router.Use(ginzap.Ginzap(zapLogger, time.RFC3339, true))
		s.router.Use(ginzap.RecoveryWithZap(zapLogger, true))
	} else {
		// Use simple logging in development
		s.router.Use(gin.Logger())
	}
}

// setupRoutes configures API routes
func (s *Server) setupRoutes() {
	// Health check endpoint
	s.router.GET("/health", s.healthCheck)

	// API v1 routes
	v1 := s.router.Group("/api/v1")
	{
		// Services endpoints
		services := v1.Group("/services")
		{
			services.GET("", s.getAllServices)
			services.GET("/:name", s.getService)
			services.GET("/:name/status", s.getServiceStatus)
			services.GET("/:name/metrics", s.getServiceMetrics)
		}

		// Health endpoints
		health := v1.Group("/health")
		{
			health.GET("", s.getOverallHealth)
			health.GET("/services", s.getAllHealthStatus)
			health.GET("/services/:name", s.getServiceHealth)
		}

		// Metrics endpoints
		metrics := v1.Group("/metrics")
		{
			metrics.GET("", s.getAllMetrics)
			metrics.GET("/services/:name", s.getServiceMetrics)
		}

		// Configuration endpoints
		config := v1.Group("/config")
		{
			config.GET("", s.getConfiguration)
			config.GET("/services", s.getServicesConfig)
		}

		// Dashboard endpoints
		dashboard := v1.Group("/dashboard")
		{
			dashboard.GET("", s.getDashboardData)
			dashboard.GET("/summary", s.getDashboardSummary)
		}
	}

	// WebSocket endpoint for real-time updates
	s.router.GET("/ws", s.handleWebSocket)
}

// Start starts the HTTP server
func (s *Server) Start() error {
	addr := fmt.Sprintf("%s:%d", s.config.Server.Address, s.config.Server.Port)

	s.server = &http.Server{
		Addr:           addr,
		Handler:        s.router,
		ReadTimeout:    time.Duration(s.config.Server.ReadTimeout) * time.Second,
		WriteTimeout:   time.Duration(s.config.Server.WriteTimeout) * time.Second,
		MaxHeaderBytes: s.config.Server.MaxHeaderBytes,
	}

	s.logger.Infof("Starting HTTP server on %s", addr)
	return s.server.ListenAndServe()
}

// Shutdown gracefully shuts down the HTTP server
func (s *Server) Shutdown(ctx context.Context) error {
	if s.server == nil {
		return nil
	}

	s.logger.Info("Shutting down HTTP server...")
	return s.server.Shutdown(ctx)
}

// healthCheck returns a simple health check response
func (s *Server) healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"version":   "1.0.0",
	})
}

// getAllServices returns all configured services
func (s *Server) getAllServices(c *gin.Context) {
	services := s.config.Monitoring.Services
	c.JSON(http.StatusOK, gin.H{
		"services": services,
		"total":    len(services),
	})
}

// getService returns a specific service configuration
func (s *Server) getService(c *gin.Context) {
	serviceName := c.Param("name")
	service, exists := s.config.GetServiceConfig(serviceName)

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Service not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"service": service,
	})
}

// getServiceStatus returns the current status of a service
func (s *Server) getServiceStatus(c *gin.Context) {
	serviceName := c.Param("name")
	result, err := s.monitorSystem.GetServiceStatus(serviceName)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"service": serviceName,
		"status":  result,
	})
}

// getServiceMetrics returns metrics for a specific service
func (s *Server) getServiceMetrics(c *gin.Context) {
	serviceName := c.Param("name")
	metrics := s.monitorSystem.GetMetrics()

	serviceMetrics, exists := metrics[serviceName]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Metrics not found for service",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"service": serviceName,
		"metrics": serviceMetrics,
	})
}

// getOverallHealth returns the overall health status
func (s *Server) getOverallHealth(c *gin.Context) {
	healthStatus := s.monitorSystem.GetHealthStatus()

	// Calculate overall health
	healthy := 0
	unhealthy := 0
	warning := 0

	for _, status := range healthStatus {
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
	if unhealthy > 0 {
		overallStatus = "unhealthy"
	} else if warning > 0 {
		overallStatus = "warning"
	}

	c.JSON(http.StatusOK, gin.H{
		"overall_status": overallStatus,
		"total":          len(healthStatus),
		"healthy":        healthy,
		"unhealthy":      unhealthy,
		"warning":        warning,
		"services":       healthStatus,
	})
}

// getAllHealthStatus returns health status for all services
func (s *Server) getAllHealthStatus(c *gin.Context) {
	healthStatus := s.monitorSystem.GetHealthStatus()
	c.JSON(http.StatusOK, gin.H{
		"services": healthStatus,
	})
}

// getServiceHealth returns health status for a specific service
func (s *Server) getServiceHealth(c *gin.Context) {
	serviceName := c.Param("name")
	healthStatus := s.monitorSystem.GetHealthStatus()

	status, exists := healthStatus[serviceName]
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Health status not found for service",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"service": serviceName,
		"health":  status,
	})
}

// getAllMetrics returns all metrics
func (s *Server) getAllMetrics(c *gin.Context) {
	metrics := s.monitorSystem.GetMetrics()
	c.JSON(http.StatusOK, gin.H{
		"metrics": metrics,
	})
}

// getConfiguration returns the current configuration
func (s *Server) getConfiguration(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"config": s.config,
	})
}

// getServicesConfig returns services configuration
func (s *Server) getServicesConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"services": s.config.Monitoring.Services,
	})
}

// getDashboardData returns data for the dashboard
func (s *Server) getDashboardData(c *gin.Context) {
	// Get all service statuses
	allStatus := s.monitorSystem.GetAllServicesStatus()
	healthStatus := s.monitorSystem.GetHealthStatus()
	metrics := s.monitorSystem.GetMetrics()

	// Group services by project and environment
	projects := make(map[string]interface{})
	environments := make(map[string]interface{})

	for serviceName, status := range allStatus {
		serviceConfig, exists := s.config.GetServiceConfig(serviceName)
		if !exists {
			continue
		}

		// Group by project
		if projects[serviceConfig.Project] == nil {
			projects[serviceConfig.Project] = make(map[string]interface{})
		}
		projectServices := projects[serviceConfig.Project].(map[string]interface{})
		projectServices[serviceName] = status

		// Group by environment
		if environments[serviceConfig.Environment] == nil {
			environments[serviceConfig.Environment] = make(map[string]interface{})
		}
		envServices := environments[serviceConfig.Environment].(map[string]interface{})
		envServices[serviceName] = status
	}

	c.JSON(http.StatusOK, gin.H{
		"timestamp":    time.Now().Unix(),
		"services":     allStatus,
		"health":       healthStatus,
		"metrics":      metrics,
		"projects":     projects,
		"environments": environments,
	})
}

// getDashboardSummary returns a summary for the dashboard
func (s *Server) getDashboardSummary(c *gin.Context) {
	healthStatus := s.monitorSystem.GetHealthStatus()

	// Calculate summary
	total := len(healthStatus)
	healthy := 0
	unhealthy := 0
	warning := 0

	for _, status := range healthStatus {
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
	if unhealthy > 0 {
		overallStatus = "unhealthy"
	} else if warning > 0 {
		overallStatus = "warning"
	}

	c.JSON(http.StatusOK, gin.H{
		"timestamp":      time.Now().Unix(),
		"overall_status": overallStatus,
		"total":          total,
		"healthy":        healthy,
		"unhealthy":      unhealthy,
		"warning":        warning,
		"uptime":         "99.9%", // This would be calculated from historical data
	})
}

// handleWebSocket handles WebSocket connections for real-time updates
func (s *Server) handleWebSocket(c *gin.Context) {
	// WebSocket implementation would go here
	// For now, return a placeholder response
	c.JSON(http.StatusOK, gin.H{
		"message": "WebSocket endpoint - implementation pending",
	})
}
