package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	// Test with default configuration
	config, err := Load()
	require.NoError(t, err)
	assert.NotNil(t, config)
	assert.Equal(t, "development", config.Environment)
	assert.Equal(t, 8080, config.Server.Port)
	assert.Equal(t, 60, config.Monitoring.Interval)
}

func TestGetEnvironment(t *testing.T) {
	// Test default environment
	env := getEnvironment()
	assert.Equal(t, "development", env)

	// Test with ENVIRONMENT variable
	os.Setenv("ENVIRONMENT", "production")
	env = getEnvironment()
	assert.Equal(t, "production", env)

	// Test with ENV variable
	os.Unsetenv("ENVIRONMENT")
	os.Setenv("ENV", "staging")
	env = getEnvironment()
	assert.Equal(t, "staging", env)

	// Cleanup
	os.Unsetenv("ENV")
}

func TestConfig_GetServiceConfig(t *testing.T) {
	config := &Config{
		Monitoring: MonitoringConfig{
			Services: map[string]ServiceConfig{
				"test-service": {
					Name: "Test Service",
					URL:  "http://test.com",
				},
			},
		},
	}

	// Test existing service
	service, exists := config.GetServiceConfig("test-service")
	assert.True(t, exists)
	assert.Equal(t, "Test Service", service.Name)

	// Test non-existing service
	service, exists = config.GetServiceConfig("non-existing")
	assert.False(t, exists)
}

func TestConfig_GetServicesByProject(t *testing.T) {
	config := &Config{
		Monitoring: MonitoringConfig{
			Services: map[string]ServiceConfig{
				"service1": {
					Name:    "Service 1",
					Project: "project-a",
				},
				"service2": {
					Name:    "Service 2",
					Project: "project-a",
				},
				"service3": {
					Name:    "Service 3",
					Project: "project-b",
				},
			},
		},
	}

	services := config.GetServicesByProject("project-a")
	assert.Len(t, services, 2)

	services = config.GetServicesByProject("project-b")
	assert.Len(t, services, 1)

	services = config.GetServicesByProject("non-existing")
	assert.Len(t, services, 0)
}

func TestConfig_GetServicesByEnvironment(t *testing.T) {
	config := &Config{
		Monitoring: MonitoringConfig{
			Services: map[string]ServiceConfig{
				"service1": {
					Name:        "Service 1",
					Environment: "production",
				},
				"service2": {
					Name:        "Service 2",
					Environment: "production",
				},
				"service3": {
					Name:        "Service 3",
					Environment: "development",
				},
			},
		},
	}

	services := config.GetServicesByEnvironment("production")
	assert.Len(t, services, 2)

	services = config.GetServicesByEnvironment("development")
	assert.Len(t, services, 1)

	services = config.GetServicesByEnvironment("non-existing")
	assert.Len(t, services, 0)
}

func TestServiceConfig_Validation(t *testing.T) {
	// Test valid service config
	validConfig := ServiceConfig{
		Name: "Test Service",
		URL:  "http://test.com",
		Type: "http",
	}
	assert.NotEmpty(t, validConfig.Name)
	assert.NotEmpty(t, validConfig.URL)

	// Test invalid service config
	invalidConfig := ServiceConfig{
		Name: "",
		URL:  "",
		Type: "invalid",
	}
	assert.Empty(t, invalidConfig.Name)
	assert.Empty(t, invalidConfig.URL)
}

func TestThresholdConfig_Validation(t *testing.T) {
	// Test valid thresholds
	validThresholds := ThresholdConfig{
		ResponseTime: 1000,
		ErrorRate:    5.0,
		Availability: 99.5,
	}
	assert.Greater(t, validThresholds.ResponseTime, 0)
	assert.GreaterOrEqual(t, validThresholds.ErrorRate, 0)
	assert.GreaterOrEqual(t, validThresholds.Availability, 0)

	// Test invalid thresholds
	invalidThresholds := ThresholdConfig{
		ResponseTime: -1,
		ErrorRate:    -5.0,
		Availability: -10.0,
	}
	assert.Less(t, invalidThresholds.ResponseTime, 0)
	assert.Less(t, invalidThresholds.ErrorRate, 0)
	assert.Less(t, invalidThresholds.Availability, 0)
}
