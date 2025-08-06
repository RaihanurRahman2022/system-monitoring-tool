package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

// Config represents the application configuration
type Config struct {
	Environment string           `mapstructure:"environment"`
	Server      ServerConfig     `mapstructure:"server"`
	Monitoring  MonitoringConfig `mapstructure:"monitoring"`
	Database    DatabaseConfig   `mapstructure:"database"`
	Auth        AuthConfig       `mapstructure:"auth"`
}

// ServerConfig represents HTTP server configuration
type ServerConfig struct {
	Address        string   `mapstructure:"address"`
	Port           int      `mapstructure:"port"`
	ReadTimeout    int      `mapstructure:"read_timeout"`
	WriteTimeout   int      `mapstructure:"write_timeout"`
	MaxHeaderBytes int      `mapstructure:"max_header_bytes"`
	AllowedOrigins []string `mapstructure:"allowed_origins"`
}

// MonitoringConfig represents monitoring configuration
type MonitoringConfig struct {
	Interval int                      `mapstructure:"interval"`
	Timeout  int                      `mapstructure:"timeout"`
	Retries  int                      `mapstructure:"retries"`
	Services map[string]ServiceConfig `mapstructure:"services"`
	Metrics  MetricsConfig            `mapstructure:"metrics"`
	Alerts   AlertsConfig             `mapstructure:"alerts"`
}

// ServiceConfig represents individual service configuration
type ServiceConfig struct {
	Name        string            `mapstructure:"name"`
	URL         string            `mapstructure:"url"`
	Environment string            `mapstructure:"environment"`
	Project     string            `mapstructure:"project"`
	Type        string            `mapstructure:"type"` // http, tcp, custom
	HealthCheck string            `mapstructure:"health_check"`
	Headers     map[string]string `mapstructure:"headers"`
	Timeout     int               `mapstructure:"timeout"`
	Retries     int               `mapstructure:"retries"`
	Thresholds  ThresholdConfig   `mapstructure:"thresholds"`
}

// ThresholdConfig represents monitoring thresholds
type ThresholdConfig struct {
	ResponseTime int     `mapstructure:"response_time"`
	ErrorRate    float64 `mapstructure:"error_rate"`
	Availability float64 `mapstructure:"availability"`
}

// MetricsConfig represents metrics configuration
type MetricsConfig struct {
	Enabled    bool     `mapstructure:"enabled"`
	Port       int      `mapstructure:"port"`
	Path       string   `mapstructure:"path"`
	Collectors []string `mapstructure:"collectors"`
}

// AlertsConfig represents alerting configuration
type AlertsConfig struct {
	Enabled    bool     `mapstructure:"enabled"`
	WebhookURL string   `mapstructure:"webhook_url"`
	Email      []string `mapstructure:"email"`
	Slack      string   `mapstructure:"slack"`
}

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Type     string `mapstructure:"type"` // sqlite, postgres, mysql
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
	SSLMode  string `mapstructure:"ssl_mode"`
}

// AuthConfig represents authentication configuration
type AuthConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	Secret     string `mapstructure:"secret"`
	Expiration int    `mapstructure:"expiration"`
	Issuer     string `mapstructure:"issuer"`
}

// Load loads configuration from file and environment variables
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/system-monitoring")

	// Set default values
	setDefaults()

	// Read environment variables
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Read config file
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Validate configuration
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

// setDefaults sets default configuration values
func setDefaults() {
	// Server defaults
	viper.SetDefault("server.address", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.read_timeout", 30)
	viper.SetDefault("server.write_timeout", 30)
	viper.SetDefault("server.max_header_bytes", 1<<20)

	// Monitoring defaults
	viper.SetDefault("monitoring.interval", 60)
	viper.SetDefault("monitoring.timeout", 10)
	viper.SetDefault("monitoring.retries", 3)

	// Metrics defaults
	viper.SetDefault("monitoring.metrics.enabled", true)
	viper.SetDefault("monitoring.metrics.port", 9090)
	viper.SetDefault("monitoring.metrics.path", "/metrics")

	// Database defaults
	viper.SetDefault("database.type", "sqlite")
	viper.SetDefault("database.database", "monitoring.db")

	// Auth defaults
	viper.SetDefault("auth.enabled", false)
	viper.SetDefault("auth.expiration", 24)
	viper.SetDefault("auth.issuer", "system-monitoring")
}

// validateConfig validates the configuration
func validateConfig(config *Config) error {
	if config.Environment == "" {
		config.Environment = getEnvironment()
	}

	if config.Server.Port == 0 {
		config.Server.Port = 8080
	}

	if config.Monitoring.Interval <= 0 {
		config.Monitoring.Interval = 60
	}

	return nil
}

// getEnvironment determines the current environment
func getEnvironment() string {
	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = os.Getenv("ENV")
	}
	if env == "" {
		env = "development"
	}
	return env
}

// GetServiceConfig returns service configuration for a specific service
func (c *Config) GetServiceConfig(serviceName string) (ServiceConfig, bool) {
	service, exists := c.Monitoring.Services[serviceName]
	return service, exists
}

// GetServicesByProject returns all services for a specific project
func (c *Config) GetServicesByProject(project string) []ServiceConfig {
	var services []ServiceConfig
	for _, service := range c.Monitoring.Services {
		if service.Project == project {
			services = append(services, service)
		}
	}
	return services
}

// GetServicesByEnvironment returns all services for a specific environment
func (c *Config) GetServicesByEnvironment(environment string) []ServiceConfig {
	var services []ServiceConfig
	for _, service := range c.Monitoring.Services {
		if service.Environment == environment {
			services = append(services, service)
		}
	}
	return services
}
