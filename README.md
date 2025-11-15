# Shipment Tracker Service

> **⚠️ TODO: COME BACK TO THIS PROJECT**
> **Status:** Work in Progress - Needs further development and review

A production-ready, real-time shipment tracking backend service built with Go. This service provides comprehensive tracking capabilities with courier ingestion via gRPC, customer/admin APIs via REST and WebSocket, intelligent anomaly detection, and complete observability.

## Features

### Core Components

1. **Courier Ingestion Service (gRPC)**
   - Real-time shipment updates from couriers
   - Batch update support for multiple shipments
   - Status tracking and location updates
   - High-performance binary protocol

2. **REST API + WebSocket Layer**
   - RESTful endpoints for customers and admins
   - Real-time updates via WebSocket
   - JWT-based authentication
   - Role-based access control (Customer, Admin, Courier)

3. **Database Layer (PostgreSQL)**
   - Primary data store for shipments and users
   - Complete audit trail with shipment history
   - Optimized indexes for fast queries
   - Automatic timestamp management

4. **Caching Layer (Redis)**
   - Cache-first architecture for shipment lookups
   - Pub/Sub for real-time WebSocket updates
   - Configurable TTL
   - Graceful fallback to database

5. **Authentication Layer (JWT)**
   - Secure token-based authentication
   - Password hashing with bcrypt
   - Configurable token expiration
   - Role-based middleware

6. **Prometheus Metrics**
   - HTTP/gRPC request metrics
   - Shipment operation counters
   - WebSocket connection tracking
   - Cache hit/miss ratios
   - Anomaly detection metrics

7. **Anomaly Detection**
   - Background goroutine monitoring
   - Detects shipments with no updates > 2 hours
   - Automatic anomaly flagging
   - Prometheus counter integration
   - Configurable thresholds

## Architecture

```
┌─────────────┐         ┌─────────────┐         ┌─────────────┐
│   Couriers  │────────>│ gRPC Server │────────>│  Business   │
│             │  9090   │             │         │   Logic     │
└─────────────┘         └─────────────┘         └─────────────┘
                                                        │
┌─────────────┐         ┌─────────────┐               │
│  Customers  │────────>│ REST API    │───────────────┤
│   /Admins   │  8080   │  WebSocket  │               │
└─────────────┘         └─────────────┘               │
                                                       ▼
┌─────────────┐         ┌─────────────┐         ┌─────────────┐
│ Prometheus  │<────────│  Metrics    │         │  Anomaly    │
│             │  9091   │   Server    │         │  Detection  │
└─────────────┘         └─────────────┘         └─────────────┘
                                                       │
                    ┌──────────────────────────────────┤
                    │                                  │
              ┌─────▼──────┐                    ┌─────▼──────┐
              │ PostgreSQL │                    │   Redis    │
              │  (Primary) │                    │  (Cache)   │
              └────────────┘                    └────────────┘
```

## Technology Stack

- **Language**: Go 1.21+
- **Database**: PostgreSQL 15
- **Cache**: Redis 7
- **API**: REST (Gin), gRPC, WebSocket (Gorilla)
- **Auth**: JWT with bcrypt
- **Metrics**: Prometheus
- **Containerization**: Docker & Docker Compose

## Project Structure

```
shipment-tracker/
├── cmd/
│   └── server/           # Application entry point
│       └── main.go
├── internal/             # Private application code
│   ├── auth/            # JWT authentication
│   ├── config/          # Configuration management
│   ├── grpc/            # gRPC server implementation
│   ├── http/            # REST API handlers & middleware
│   ├── metrics/         # Prometheus metrics
│   ├── models/          # Data models
│   ├── repository/      # Database & cache layers
│   ├── service/         # Business logic
│   └── websocket/       # WebSocket hub & clients
├── pkg/
│   └── proto/           # Protocol buffer definitions
├── tests/               # Unit and integration tests
├── migrations/          # Database migrations
├── docker/              # Docker configuration files
├── Dockerfile           # Multi-stage Docker build
├── docker-compose.yml   # Service orchestration
├── Makefile            # Build and deployment tasks
└── README.md           # This file
```

## Getting Started

### Prerequisites

- Docker and Docker Compose
- Go 1.21+ (for local development)
- Make (optional, for convenience commands)

### Quick Start with Docker

1. **Clone and navigate to the repository:**
```bash
cd /Users/udaymukhija/shipment-tracker
```

2. **Start all services:**
```bash
make docker-up
# or
docker-compose up -d
```

3. **Verify services are running:**
```bash
docker-compose ps
```

4. **Access the application:**
   - REST API: http://localhost:8080
   - gRPC: localhost:9090
   - Prometheus Metrics: http://localhost:9091/metrics
   - Grafana: http://localhost:3001 (admin/admin)
   - Prometheus UI: http://localhost:9092

### Local Development

1. **Install dependencies:**
```bash
make deps
```

2. **Run tests:**
```bash
make test
```

3. **Build the application:**
```bash
make build
```

4. **Run locally** (requires PostgreSQL and Redis running):
```bash
make run
```

## API Documentation

### Authentication

All protected endpoints require a JWT token in the Authorization header:
```
Authorization: Bearer <token>
```

### REST API Endpoints

#### Authentication

**Register a new user:**
```bash
POST /api/v1/auth/register
Content-Type: application/json

{
  "username": "john_doe",
  "email": "john@example.com",
  "password": "secure_password",
  "role": "customer"  # customer, admin, or courier
}
```

**Login:**
```bash
POST /api/v1/auth/login
Content-Type: application/json

{
  "username": "john_doe",
  "password": "secure_password"
}

Response:
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_at": 1234567890,
  "user": {
    "id": "uuid",
    "username": "john_doe",
    "email": "john@example.com",
    "role": "customer"
  }
}
```

**Get profile:**
```bash
GET /api/v1/profile
Authorization: Bearer <token>
```

#### Shipments

**Get shipment by tracking number:**
```bash
GET /api/v1/shipments/:tracking_number
Authorization: Bearer <token>
```

**List shipments (with pagination):**
```bash
GET /api/v1/shipments?limit=20&offset=0
Authorization: Bearer <token>
```

**Get shipment history:**
```bash
GET /api/v1/shipments/:tracking_number/history
Authorization: Bearer <token>
```

**Create shipment (Admin/Courier only):**
```bash
POST /api/v1/shipments
Authorization: Bearer <token>
Content-Type: application/json

{
  "tracking_number": "SHIP123456",
  "courier_id": "COURIER1",
  "status": "PENDING",
  "current_location_lat": 37.7749,
  "current_location_lon": -122.4194,
  "current_location_address": "123 Market St",
  "current_location_city": "San Francisco",
  "current_location_country": "USA",
  "notes": "Package ready for pickup",
  "estimated_delivery_hours": 48
}
```

**Update shipment (Admin/Courier only):**
```bash
PUT /api/v1/shipments/:tracking_number
Authorization: Bearer <token>
Content-Type: application/json

{
  "status": "IN_TRANSIT",
  "current_location_lat": 34.0522,
  "current_location_lon": -118.2437,
  "current_location_city": "Los Angeles",
  "notes": "Package in transit"
}
```

#### Health Check

```bash
GET /health

Response:
{
  "status": "healthy",
  "service": "shipment-tracker"
}
```

### WebSocket API

**Connect to WebSocket** (for real-time updates):
```javascript
const token = "your-jwt-token";
const ws = new WebSocket(`ws://localhost:8080/api/v1/ws?token=${token}`);

ws.onmessage = (event) => {
  const update = JSON.parse(event.data);
  console.log("Shipment update:", update);
};
```

**Message format:**
```json
{
  "type": "shipment_update",
  "data": {
    "id": "uuid",
    "tracking_number": "SHIP123456",
    "status": "IN_TRANSIT",
    "current_location_city": "Los Angeles",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

### gRPC API

**Proto definition:** `pkg/proto/shipment.proto`

**Update single shipment:**
```bash
grpcurl -plaintext -d '{
  "tracking_number": "SHIP123456",
  "courier_id": "COURIER1",
  "status": 2,
  "current_location": {
    "latitude": 37.7749,
    "longitude": -122.4194,
    "address": "123 Market St",
    "city": "San Francisco",
    "country": "USA"
  },
  "notes": "Package picked up"
}' localhost:9090 shipment.ShipmentService/UpdateShipment
```

**Batch update shipments:**
```bash
grpcurl -plaintext -d '{
  "updates": [
    {
      "tracking_number": "SHIP001",
      "courier_id": "COURIER1",
      "status": 3
    },
    {
      "tracking_number": "SHIP002",
      "courier_id": "COURIER1",
      "status": 3
    }
  ]
}' localhost:9090 shipment.ShipmentService/BatchUpdateShipments
```

**Get shipment status:**
```bash
grpcurl -plaintext -d '{
  "tracking_number": "SHIP123456"
}' localhost:9090 shipment.ShipmentService/GetShipmentStatus
```

## Shipment Status Values

| Status | Code | Description |
|--------|------|-------------|
| UNKNOWN | 0 | Unknown status |
| PENDING | 1 | Shipment created, awaiting pickup |
| PICKED_UP | 2 | Picked up by courier |
| IN_TRANSIT | 3 | In transit to destination |
| OUT_FOR_DELIVERY | 4 | Out for final delivery |
| DELIVERED | 5 | Successfully delivered |
| FAILED | 6 | Delivery failed |
| RETURNED | 7 | Returned to sender |

## Anomaly Detection

The service includes a background goroutine that runs every 5 minutes to detect shipments with no updates:

- **Threshold**: 2 hours (configurable)
- **Action**: Sets `anomaly_flag = true` on stale shipments
- **Metric**: Increments `shipment_delays_total` counter
- **Scope**: Only active shipments (excludes DELIVERED, FAILED, RETURNED)

**Configuration** (in `cmd/server/main.go`):
```go
anomalyService := service.NewAnomalyDetectionService(
    db,
    5*time.Minute, // Check interval
    2*time.Hour,   // Stale threshold
)
```

## Metrics

Access Prometheus metrics at `http://localhost:9091/metrics`

**Key metrics:**
- `http_requests_total` - Total HTTP requests
- `http_request_duration_seconds` - HTTP request latency
- `grpc_requests_total` - Total gRPC requests
- `grpc_request_duration_seconds` - gRPC request latency
- `shipments_total` - Total shipments by status
- `shipments_created_total` - New shipments created
- `shipments_updated_total` - Shipment updates
- `shipment_delays_total` - Anomalies detected
- `websocket_connections_active` - Active WebSocket connections
- `cache_hits_total` - Redis cache hits
- `cache_misses_total` - Redis cache misses
- `auth_attempts_total` - Authentication attempts

## Testing

### Run all tests:
```bash
make test
```

### Run with coverage:
```bash
make test-coverage
```

### Test categories:
- **Authentication tests**: JWT generation, validation, password hashing
- **Model tests**: Data structures and helper methods
- **Service tests**: Business logic, cache fallback, anomaly detection
- **HTTP handler tests**: REST API endpoints, middleware
- **gRPC tests**: Shipment updates, batch operations

### Manual API testing:
```bash
# Register and login
make api-test

# Test gRPC endpoint
make grpc-test

# View metrics
make metrics
```

## Configuration

Environment variables (see `internal/config/config.go`):

### Server
- `SERVER_HOST` (default: 0.0.0.0)
- `SERVER_PORT` (default: 8080)
- `GRPC_PORT` (default: 9090)
- `PROMETHEUS_PORT` (default: 9091)

### Database
- `DB_HOST` (default: localhost)
- `DB_PORT` (default: 5432)
- `DB_USER` (default: shipment_user)
- `DB_PASSWORD` (default: shipment_pass)
- `DB_NAME` (default: shipment_db)
- `DB_SSL_MODE` (default: disable)

### Redis
- `REDIS_HOST` (default: localhost)
- `REDIS_PORT` (default: 6379)
- `REDIS_PASSWORD` (default: "")
- `REDIS_DB` (default: 0)
- `REDIS_TTL` (default: 1h)

### JWT
- `JWT_SECRET` (default: your-secret-key-change-in-production)
- `JWT_EXPIRATION` (default: 24h)
- `JWT_ISSUER` (default: shipment-tracker)

## Database Schema

### Users Table
```sql
CREATE TABLE users (
    id UUID PRIMARY KEY,
    username VARCHAR(100) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE
);
```

### Shipments Table
```sql
CREATE TABLE shipments (
    id UUID PRIMARY KEY,
    tracking_number VARCHAR(100) UNIQUE NOT NULL,
    courier_id VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL,
    current_location_lat DOUBLE PRECISION,
    current_location_lon DOUBLE PRECISION,
    current_location_address TEXT,
    current_location_city VARCHAR(100),
    current_location_country VARCHAR(100),
    notes TEXT,
    estimated_delivery_hours DOUBLE PRECISION,
    anomaly_flag BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE,
    updated_at TIMESTAMP WITH TIME ZONE
);
```

### Shipment History Table
```sql
CREATE TABLE shipment_history (
    id UUID PRIMARY KEY,
    shipment_id UUID REFERENCES shipments(id),
    tracking_number VARCHAR(100) NOT NULL,
    status VARCHAR(50) NOT NULL,
    location_lat DOUBLE PRECISION,
    location_lon DOUBLE PRECISION,
    location_address TEXT,
    location_city VARCHAR(100),
    location_country VARCHAR(100),
    notes TEXT,
    estimated_delivery_hours DOUBLE PRECISION,
    timestamp TIMESTAMP WITH TIME ZONE
);
```

## Make Commands

```bash
make help              # Show all available commands
make deps              # Install dependencies
make build             # Build the binary
make run               # Run locally
make test              # Run tests
make test-coverage     # Run tests with coverage
make docker-build      # Build Docker image
make docker-up         # Start all services
make docker-down       # Stop all services
make docker-logs       # View logs
make docker-clean      # Clean up Docker resources
make db-shell          # Connect to PostgreSQL
make redis-cli         # Connect to Redis
make api-test          # Test REST API
make grpc-test         # Test gRPC API
make metrics           # View Prometheus metrics
make clean             # Clean build artifacts
```

## Production Deployment Considerations

1. **Security**:
   - Change JWT secret in production
   - Use strong database passwords
   - Enable TLS for gRPC and HTTPS for REST
   - Implement rate limiting
   - Use secrets management (e.g., Vault, AWS Secrets Manager)

2. **Performance**:
   - Adjust connection pool sizes based on load
   - Configure Redis eviction policies
   - Use read replicas for PostgreSQL
   - Implement circuit breakers

3. **Monitoring**:
   - Set up Grafana dashboards
   - Configure Prometheus alerts
   - Implement distributed tracing (Jaeger, Zipkin)
   - Add structured logging

4. **Scaling**:
   - Run multiple application instances
   - Use load balancer (nginx, HAProxy)
   - Consider Redis Cluster for high availability
   - Use PostgreSQL replication

5. **High Availability**:
   - Implement health checks
   - Configure auto-restart policies
   - Use managed database services
   - Set up backup and disaster recovery

## Troubleshooting

### Service won't start
- Check if ports 8080, 9090, 9091 are available
- Verify Docker and Docker Compose are installed
- Check Docker logs: `make docker-logs`

### Database connection errors
- Ensure PostgreSQL is running: `docker-compose ps`
- Check connection settings in docker-compose.yml
- Verify migrations ran: `make migrate-up`

### Authentication failures
- Verify JWT secret is set correctly
- Check token expiration settings
- Ensure user exists in database

### Cache issues
- Verify Redis is running
- Check Redis connection: `make redis-cli`
- Monitor cache metrics at /metrics

## Contributing

This is a production-ready template. To extend:

1. Add new endpoints in `internal/http/handlers.go`
2. Create new services in `internal/service/`
3. Add metrics in `internal/metrics/metrics.go`
4. Update tests in `tests/`

## License

MIT License - feel free to use this for your projects!

## Support

For issues and questions:
- Review logs: `make docker-logs`
- Check metrics: `make metrics`
- Connect to database: `make db-shell`
- Test APIs: `make api-test`

---

**Built with Go, designed for production, ready to scale.**
