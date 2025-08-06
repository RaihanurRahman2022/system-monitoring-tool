package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"system-monitoring/internal/config"
	"system-monitoring/internal/monitor"
	"system-monitoring/internal/server"
	"system-monitoring/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize logger
	log := logger.New()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set Gin mode based on environment
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize monitoring system
	monitorSystem, err := monitor.NewSystem(cfg, log)
	if err != nil {
		log.Fatalf("Failed to initialize monitoring system: %v", err)
	}

	// Initialize HTTP server
	srv := server.New(cfg, monitorSystem, log)

	// Start monitoring in background
	go func() {
		if err := monitorSystem.Start(); err != nil {
			log.Errorf("Failed to start monitoring: %v", err)
		}
	}()

	// Start HTTP server
	go func() {
		log.Infof("Starting HTTP server on %s", cfg.Server.Address)
		if err := srv.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Create context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop monitoring
	if err := monitorSystem.Stop(); err != nil {
		log.Errorf("Error stopping monitoring: %v", err)
	}

	// Shutdown HTTP server
	if err := srv.Shutdown(ctx); err != nil {
		log.Errorf("Server forced to shutdown: %v", err)
	}

	log.Info("Server exiting")
}
