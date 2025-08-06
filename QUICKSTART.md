# Quick Start Guide

This guide will help you get the System Monitoring Tool up and running in minutes.

## Prerequisites

- Go 1.21 or higher
- Git
- Docker (optional, for containerized deployment)

## Step 1: Clone and Setup

```bash
# Clone the repository
git clone <repository-url>
cd system-monitoring

# Install dependencies
go mod tidy
```

## Step 2: Configure Services

Edit the `config.yaml` file to add your services:

```yaml
environment: development

server:
  port: 8080
  address: "0.0.0.0"

monitoring:
  interval: 60  # Check every 60 seconds
  services:
    # Example HTTP service
    my-api:
      name: "My API Service"
      url: "https://api.example.com"
      environment: "production"
      project: "my-project"
      type: "http"
      health_check: "https://api.example.com/health"
      thresholds:
        response_time: 2000  # 2 seconds
        error_rate: 5.0      # 5%
        availability: 99.5   # 99.5%

    # Example TCP service (database)
    my-database:
      name: "My Database"
      url: "db.example.com:5432"
      environment: "production"
      project: "my-project"
      type: "tcp"
      thresholds:
        response_time: 1000
        error_rate: 1.0
        availability: 99.9
```

## Step 3: Run the Application

### Option A: Direct Run
```bash
# Run in development mode
go run main.go

# Or build and run
go build -o monitoring main.go
./monitoring
```

### Option B: Docker
```bash
# Build and run with Docker
docker build -t system-monitoring .
docker run -p 8080:8080 -p 9090:9090 -v $(pwd)/config.yaml:/app/config.yaml system-monitoring
```

### Option C: Docker Compose
```bash
# Start with Docker Compose (includes Prometheus and Grafana)
docker-compose up -d
```

## Step 4: Verify Installation

### Check Health Endpoint
```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "healthy",
  "timestamp": 1234567890,
  "version": "1.0.0"
}
```

### Check API Endpoints
```bash
# List all services
curl http://localhost:8080/api/v1/services

# Get overall health
curl http://localhost:8080/api/v1/health

# Get specific service status
curl http://localhost:8080/api/v1/services/my-api/status
```

### Check Prometheus Metrics
```bash
curl http://localhost:9090/metrics
```

## Step 5: View Dashboard

1. Open `examples/simple-dashboard.html` in your browser
2. Or access Grafana at `http://localhost:3000` (if using Docker Compose)
   - Username: `admin`
   - Password: `admin`

## Step 6: Monitor Your Services

The system will automatically:
- Check your services every 60 seconds (configurable)
- Collect response times and error rates
- Update health status based on thresholds
- Expose Prometheus metrics
- Provide REST API for integration

## Configuration Examples

### HTTP Service with Authentication
```yaml
auth-service:
  name: "Authentication Service"
  url: "https://auth.example.com"
  type: "http"
  health_check: "https://auth.example.com/health"
  headers:
    Authorization: "Bearer your-token-here"
  timeout: 10
  retries: 3
  thresholds:
    response_time: 3000
    error_rate: 2.0
    availability: 99.9
```

### Database Service
```yaml
postgres-main:
  name: "PostgreSQL Database"
  url: "db.example.com:5432"
  type: "tcp"
  timeout: 5
  retries: 2
  thresholds:
    response_time: 1000
    error_rate: 1.0
    availability: 99.9
```

### Custom Service
```yaml
custom-service:
  name: "Custom Business Logic"
  url: "https://custom.example.com"
  type: "custom"
  health_check: "https://custom.example.com/health"
  timeout: 15
  thresholds:
    response_time: 5000
    error_rate: 1.0
    availability: 99.5
```

## Environment Variables

You can override configuration with environment variables:

```bash
# Set environment
export ENVIRONMENT=production

# Set log level
export LOG_LEVEL=info

# Run the application
go run main.go
```

## Production Deployment

### Using Docker
```bash
# Build production image
docker build -t system-monitoring:latest .

# Run with production config
docker run -d \
  --name monitoring \
  -p 8080:8080 \
  -p 9090:9090 \
  -v /path/to/config.yaml:/app/config.yaml:ro \
  -e ENVIRONMENT=production \
  -e LOG_LEVEL=info \
  system-monitoring:latest
```

### Using Kubernetes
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
        env:
        - name: ENVIRONMENT
          value: "production"
        - name: LOG_LEVEL
          value: "info"
        volumeMounts:
        - name: config
          mountPath: /app/config.yaml
          subPath: config.yaml
      volumes:
      - name: config
        configMap:
          name: monitoring-config
```

## Troubleshooting

### Common Issues

1. **Service not responding**
   - Check if the service URL is correct
   - Verify network connectivity
   - Check if the service is running

2. **High response times**
   - Adjust timeout settings
   - Check network latency
   - Review service performance

3. **Configuration errors**
   - Validate YAML syntax
   - Check required fields
   - Verify environment variables

### Logs

Check application logs for detailed information:

```bash
# If running directly
go run main.go

# If running with Docker
docker logs system-monitoring

# If running with Docker Compose
docker-compose logs monitoring
```

### Metrics

Monitor the application itself:

```bash
# Check application metrics
curl http://localhost:9090/metrics

# Check health status
curl http://localhost:8080/health
```

## Next Steps

1. **Add more services** to your configuration
2. **Set up alerts** for critical services
3. **Integrate with existing monitoring** (Prometheus, Grafana)
4. **Create custom collectors** for specific needs
5. **Build a custom dashboard** using the REST API

## Support

- Check the main [README.md](README.md) for detailed documentation
- Review the API endpoints in the server code
- Look at the example dashboard for integration ideas
- Create an issue for bugs or feature requests 