# System Monitoring Tool

A production-grade, modular system monitoring tool built in Go that can monitor microservices and business-specific services across different environments and organizations.

## Features

### 🚀 Core Features
- **Multi-Environment Support**: Monitor services across development, staging, and production environments
- **Flexible Service Types**: Support for HTTP, TCP, and custom monitoring protocols
- **Real-time Health Checks**: Continuous monitoring with configurable intervals
- **Prometheus Metrics**: Built-in Prometheus metrics collection and exposure
- **RESTful API**: Comprehensive API for dashboard integration and automation
- **Modular Architecture**: Easy to extend and customize for different organizations

### 📊 Monitoring Capabilities
- **Health Status Monitoring**: Real-time health status of all services
- **Response Time Tracking**: Monitor service response times and performance
- **Error Rate Monitoring**: Track error rates and availability
- **Threshold-based Alerts**: Configurable thresholds for different metrics
- **Service Grouping**: Organize services by project and environment

### 🔧 Technical Features
- **Gin Framework**: Fast and lightweight HTTP framework
- **Structured Logging**: Comprehensive logging with different levels
- **Graceful Shutdown**: Proper cleanup and resource management
- **Configuration Management**: Flexible YAML-based configuration
- **CORS Support**: Cross-origin resource sharing for web dashboards

## Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   HTTP Server   │    │  Monitor System │    │   Collectors    │
│   (Gin)         │◄──►│   (Scheduler)   │◄──►│  (HTTP/TCP/    │
│                 │    │                 │    │   Custom)       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Health Check  │    │   Metrics       │    │   Configuration │
│   (Evaluator)   │    │   (Prometheus)  │    │   (Viper)       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## Quick Start

### Prerequisites
- Go 1.21 or higher
- Git

### Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd system-monitoring
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Configure the system**
   ```bash
   cp config.yaml.example config.yaml
   # Edit config.yaml with your services
   ```

4. **Run the application**
   ```bash
   go run main.go
   ```

### Configuration

The system uses a YAML configuration file (`config.yaml`) to define:

- **Server settings**: Port, timeouts, CORS
- **Monitoring services**: URLs, health checks, thresholds
- **Environment-specific settings**: Different configurations per environment
- **Metrics and alerts**: Prometheus settings, alerting rules

Example configuration:
```yaml
environment: development

server:
  port: 8080
  address: "0.0.0.0"

monitoring:
  interval: 60  # seconds
  services:
    user-service:
      name: "User Service"
      url: "https://user-service.company.com"
      environment: "production"
      project: "company-wide"
      type: "http"
      health_check: "https://user-service.company.com/health"
      thresholds:
        response_time: 2000  # milliseconds
        error_rate: 5.0      # percentage
        availability: 99.5   # percentage
```

## API Endpoints

### Health Check
- `GET /health` - Application health status

### Services
- `GET /api/v1/services` - List all services
- `GET /api/v1/services/{name}` - Get service configuration
- `GET /api/v1/services/{name}/status` - Get service status
- `GET /api/v1/services/{name}/metrics` - Get service metrics

### Health Status
- `GET /api/v1/health` - Overall health status
- `GET /api/v1/health/services` - All services health status
- `GET /api/v1/health/services/{name}` - Specific service health

### Metrics
- `GET /api/v1/metrics` - All metrics
- `GET /api/v1/metrics/services/{name}` - Service-specific metrics
- `GET /metrics` - Prometheus metrics endpoint

### Dashboard
- `GET /api/v1/dashboard` - Dashboard data
- `GET /api/v1/dashboard/summary` - Dashboard summary

### Configuration
- `GET /api/v1/config` - Current configuration
- `GET /api/v1/config/services` - Services configuration

## Service Types

### HTTP Services
Monitor HTTP/HTTPS endpoints with health checks:
```yaml
service-name:
  type: "http"
  url: "https://api.example.com"
  health_check: "https://api.example.com/health"
  headers:
    Authorization: "Bearer token"
```

### TCP Services
Monitor TCP-based services (databases, message queues):
```yaml
database-service:
  type: "tcp"
  url: "database.example.com:5432"
```

### Custom Services
Extend with custom monitoring logic:
```yaml
custom-service:
  type: "custom"
  url: "custom-endpoint"
  # Custom configuration
```

## Environment Support

The system supports multiple environments:

### Development
- Local service monitoring
- Relaxed thresholds
- Debug logging

### Staging
- Pre-production testing
- Medium thresholds
- Info logging

### Production
- Production monitoring
- Strict thresholds
- Error logging only
- JSON structured logging

## Metrics and Monitoring

### Prometheus Metrics
The system exposes the following Prometheus metrics:

- `service_up` - Service availability (0/1)
- `service_response_time_seconds` - Response time histogram
- `service_error_rate` - Error rate percentage
- `service_availability` - Availability percentage
- `health_check_total` - Health check counter
- `health_check_duration_seconds` - Health check duration

### Dashboard Integration
The API provides endpoints for dashboard integration:

- Real-time service status
- Historical metrics
- Health summaries
- Project and environment grouping

## Extending the System

### Adding New Collectors
1. Implement the `Collector` interface
2. Add collector type to the factory
3. Update configuration schema

### Custom Health Checks
1. Extend the health checker
2. Add custom evaluation logic
3. Configure thresholds

### Custom Metrics
1. Add new Prometheus metrics
2. Update metrics manager
3. Configure collection

## Deployment

### Docker
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o monitoring .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/monitoring .
COPY config.yaml .
CMD ["./monitoring"]
```

### Kubernetes
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: system-monitoring
spec:
  replicas: 1
  selector:
    matchLabels:
      app: system-monitoring
  template:
    metadata:
      labels:
        app: system-monitoring
    spec:
      containers:
      - name: monitoring
        image: system-monitoring:latest
        ports:
        - containerPort: 8080
        - containerPort: 9090
        volumeMounts:
        - name: config
          mountPath: /app/config.yaml
          subPath: config.yaml
      volumes:
      - name: config
        configMap:
          name: monitoring-config
```

## Development

### Project Structure
```
system-monitoring/
├── main.go                 # Application entry point
├── config.yaml            # Configuration file
├── go.mod                 # Go module file
├── internal/
│   ├── config/           # Configuration management
│   ├── monitor/          # Core monitoring system
│   │   ├── collectors/   # Service collectors
│   │   ├── health/       # Health checking
│   │   └── metrics/      # Metrics management
│   └── server/           # HTTP server
├── pkg/
│   └── logger/           # Logging utilities
└── README.md             # This file
```

### Running Tests
```bash
go test ./...
```

### Building
```bash
go build -o monitoring main.go
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For support and questions:
- Create an issue in the repository
- Check the documentation
- Review the configuration examples

## Roadmap

- [ ] WebSocket support for real-time updates
- [ ] Database persistence for historical data
- [ ] Advanced alerting with multiple channels
- [ ] Service discovery integration
- [ ] Custom dashboard templates
- [ ] Multi-tenant support
- [ ] Performance optimization
- [ ] More collector types (gRPC, GraphQL, etc.) 