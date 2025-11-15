# API Examples

This document provides ready-to-use examples for testing the Shipment Tracker API.

## Prerequisites

Start the service:
```bash
make docker-up
```

## 1. Authentication

### Register a Customer
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice_customer",
    "email": "alice@example.com",
    "password": "secure123",
    "role": "customer"
  }' | jq .
```

### Register a Courier
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "bob_courier",
    "email": "bob@courier.com",
    "password": "secure123",
    "role": "courier"
  }' | jq .
```

### Login as Customer
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "alice_customer",
    "password": "secure123"
  }' | jq .
```

**Save the token from the response:**
```bash
export TOKEN="your-jwt-token-here"
```

### Get Profile
```bash
curl -X GET http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer $TOKEN" | jq .
```

## 2. Shipment Operations (Courier/Admin)

### Create a Shipment
```bash
curl -X POST http://localhost:8080/api/v1/shipments \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "tracking_number": "SHIP2024001",
    "courier_id": "COURIER_ABC",
    "status": "PENDING",
    "current_location_lat": 37.7749,
    "current_location_lon": -122.4194,
    "current_location_address": "123 Market Street",
    "current_location_city": "San Francisco",
    "current_location_country": "USA",
    "notes": "Package ready for pickup",
    "estimated_delivery_hours": 48.0
  }' | jq .
```

### Update Shipment Status
```bash
curl -X PUT http://localhost:8080/api/v1/shipments/SHIP2024001 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "PICKED_UP",
    "current_location_lat": 37.7749,
    "current_location_lon": -122.4194,
    "current_location_city": "San Francisco",
    "notes": "Package picked up from sender"
  }' | jq .
```

### Update to In Transit
```bash
curl -X PUT http://localhost:8080/api/v1/shipments/SHIP2024001 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "IN_TRANSIT",
    "current_location_lat": 34.0522,
    "current_location_lon": -118.2437,
    "current_location_city": "Los Angeles",
    "notes": "Package in transit"
  }' | jq .
```

### Mark as Delivered
```bash
curl -X PUT http://localhost:8080/api/v1/shipments/SHIP2024001 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "DELIVERED",
    "current_location_lat": 32.7157,
    "current_location_lon": -117.1611,
    "current_location_city": "San Diego",
    "notes": "Package delivered successfully"
  }' | jq .
```

## 3. Query Shipments (All Authenticated Users)

### Get Specific Shipment
```bash
curl -X GET http://localhost:8080/api/v1/shipments/SHIP2024001 \
  -H "Authorization: Bearer $TOKEN" | jq .
```

### List All Shipments (Paginated)
```bash
curl -X GET "http://localhost:8080/api/v1/shipments?limit=10&offset=0" \
  -H "Authorization: Bearer $TOKEN" | jq .
```

### Get Shipment History
```bash
curl -X GET http://localhost:8080/api/v1/shipments/SHIP2024001/history \
  -H "Authorization: Bearer $TOKEN" | jq .
```

## 4. gRPC Examples

### Install grpcurl
```bash
# macOS
brew install grpcurl

# Linux
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
```

### Update Shipment via gRPC
```bash
grpcurl -plaintext -d '{
  "tracking_number": "SHIP2024002",
  "courier_id": "COURIER_XYZ",
  "status": 2,
  "current_location": {
    "latitude": 40.7128,
    "longitude": -74.0060,
    "address": "789 Broadway",
    "city": "New York",
    "country": "USA"
  },
  "notes": "Package arrived at NYC hub",
  "estimated_delivery_hours": 24.0
}' localhost:9090 shipment.ShipmentService/UpdateShipment
```

### Batch Update via gRPC
```bash
grpcurl -plaintext -d '{
  "updates": [
    {
      "tracking_number": "SHIP2024001",
      "courier_id": "COURIER_ABC",
      "status": 3,
      "notes": "In transit to destination"
    },
    {
      "tracking_number": "SHIP2024002",
      "courier_id": "COURIER_XYZ",
      "status": 3,
      "notes": "In transit to destination"
    },
    {
      "tracking_number": "SHIP2024003",
      "courier_id": "COURIER_DEF",
      "status": 4,
      "notes": "Out for delivery"
    }
  ]
}' localhost:9090 shipment.ShipmentService/BatchUpdateShipments
```

### Get Shipment Status via gRPC
```bash
grpcurl -plaintext -d '{
  "tracking_number": "SHIP2024001"
}' localhost:9090 shipment.ShipmentService/GetShipmentStatus
```

### List Available gRPC Services
```bash
grpcurl -plaintext localhost:9090 list
```

### Describe gRPC Service
```bash
grpcurl -plaintext localhost:9090 describe shipment.ShipmentService
```

## 5. WebSocket Connection

### JavaScript Example
```html
<!DOCTYPE html>
<html>
<head>
    <title>Shipment Tracker WebSocket</title>
</head>
<body>
    <h1>Real-time Shipment Updates</h1>
    <div id="updates"></div>

    <script>
        const token = 'YOUR_JWT_TOKEN_HERE';
        const ws = new WebSocket(`ws://localhost:8080/api/v1/ws?token=${token}`);

        ws.onopen = () => {
            console.log('Connected to WebSocket');
            document.getElementById('updates').innerHTML += '<p>✓ Connected</p>';
        };

        ws.onmessage = (event) => {
            const update = JSON.parse(event.data);
            console.log('Shipment update:', update);

            const updateDiv = document.createElement('div');
            updateDiv.innerHTML = `
                <p><strong>Tracking:</strong> ${update.data.tracking_number}</p>
                <p><strong>Status:</strong> ${update.data.status}</p>
                <p><strong>Location:</strong> ${update.data.current_location_city}</p>
                <p><strong>Time:</strong> ${new Date(update.data.updated_at).toLocaleString()}</p>
                <hr>
            `;
            document.getElementById('updates').appendChild(updateDiv);
        };

        ws.onerror = (error) => {
            console.error('WebSocket error:', error);
        };

        ws.onclose = () => {
            console.log('WebSocket disconnected');
            document.getElementById('updates').innerHTML += '<p>✗ Disconnected</p>';
        };
    </script>
</body>
</html>
```

### Python Example
```python
import asyncio
import websockets
import json

async def connect_websocket():
    token = "YOUR_JWT_TOKEN_HERE"
    uri = f"ws://localhost:8080/api/v1/ws?token={token}"

    async with websockets.connect(uri) as websocket:
        print("Connected to WebSocket")

        while True:
            message = await websocket.recv()
            update = json.loads(message)
            print(f"Shipment Update: {update}")

asyncio.run(connect_websocket())
```

## 6. Anomaly Detection Test

### Create a Shipment and Wait
```bash
# Create a shipment
curl -X POST http://localhost:8080/api/v1/shipments \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "tracking_number": "STALE_TEST_001",
    "courier_id": "COURIER_TEST",
    "status": "IN_TRANSIT",
    "current_location_city": "Test City",
    "notes": "Testing anomaly detection"
  }' | jq .

# Wait 2+ hours or adjust anomaly threshold in code
# Then check if anomaly_flag is set to true
curl -X GET http://localhost:8080/api/v1/shipments/STALE_TEST_001 \
  -H "Authorization: Bearer $TOKEN" | jq .anomaly_flag
```

## 7. Monitoring and Metrics

### View Prometheus Metrics
```bash
curl http://localhost:9091/metrics
```

### View Specific Metrics
```bash
# Shipment delays (anomalies)
curl -s http://localhost:9091/metrics | grep shipment_delays_total

# Total shipments
curl -s http://localhost:9091/metrics | grep shipments_total

# HTTP requests
curl -s http://localhost:9091/metrics | grep http_requests_total

# Cache metrics
curl -s http://localhost:9091/metrics | grep cache
```

### Access Grafana
```
URL: http://localhost:3001
Username: admin
Password: admin
```

### Access Prometheus UI
```
URL: http://localhost:9092
```

## 8. Database Access

### PostgreSQL Shell
```bash
make db-shell

# Or directly
docker-compose exec postgres psql -U shipment_user -d shipment_db
```

### Query Examples
```sql
-- View all shipments
SELECT tracking_number, status, anomaly_flag, updated_at
FROM shipments
ORDER BY updated_at DESC;

-- View anomalies
SELECT tracking_number, status, courier_id, updated_at
FROM shipments
WHERE anomaly_flag = TRUE;

-- View shipment history
SELECT h.tracking_number, h.status, h.location_city, h.timestamp
FROM shipment_history h
WHERE h.tracking_number = 'SHIP2024001'
ORDER BY h.timestamp DESC;

-- View all users
SELECT username, email, role, created_at
FROM users;
```

### Redis CLI
```bash
make redis-cli

# Or directly
docker-compose exec redis redis-cli
```

### Redis Commands
```bash
# List all keys
KEYS *

# Get a shipment from cache
GET shipment:SHIP2024001

# View pub/sub channels
PUBSUB CHANNELS

# Monitor all commands
MONITOR
```

## 9. Health Check
```bash
curl http://localhost:8080/health | jq .
```

## 10. Complete Workflow Example

```bash
# 1. Start services
make docker-up

# 2. Register a courier
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "courier_john",
    "email": "john@courier.com",
    "password": "secure123",
    "role": "courier"
  }' | jq .

# 3. Login as courier
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "courier_john",
    "password": "secure123"
  }' | jq -r .token)

echo "Token: $TOKEN"

# 4. Create shipment
curl -X POST http://localhost:8080/api/v1/shipments \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "tracking_number": "DEMO2024001",
    "courier_id": "COURIER_JOHN",
    "status": "PENDING",
    "current_location_city": "San Francisco",
    "notes": "Package created"
  }' | jq .

# 5. Update to picked up
curl -X PUT http://localhost:8080/api/v1/shipments/DEMO2024001 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "PICKED_UP",
    "current_location_city": "San Francisco",
    "notes": "Package picked up"
  }' | jq .

# 6. Update to in transit
curl -X PUT http://localhost:8080/api/v1/shipments/DEMO2024001 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "IN_TRANSIT",
    "current_location_city": "Los Angeles",
    "notes": "In transit"
  }' | jq .

# 7. Mark as delivered
curl -X PUT http://localhost:8080/api/v1/shipments/DEMO2024001 \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "status": "DELIVERED",
    "current_location_city": "San Diego",
    "notes": "Package delivered"
  }' | jq .

# 8. View history
curl -X GET http://localhost:8080/api/v1/shipments/DEMO2024001/history \
  -H "Authorization: Bearer $TOKEN" | jq .

# 9. View metrics
curl -s http://localhost:9091/metrics | grep shipments_total

# 10. Clean up
make docker-down
```

## Status Codes Reference

| Code | Status | Description |
|------|--------|-------------|
| 0 | UNKNOWN | Unknown status |
| 1 | PENDING | Awaiting pickup |
| 2 | PICKED_UP | Picked up by courier |
| 3 | IN_TRANSIT | In transit |
| 4 | OUT_FOR_DELIVERY | Out for delivery |
| 5 | DELIVERED | Delivered |
| 6 | FAILED | Delivery failed |
| 7 | RETURNED | Returned to sender |

## Troubleshooting

### Token Expired
Re-login to get a new token:
```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"your_username","password":"your_password"}' \
  | jq -r .token)
```

### Permission Denied
Ensure you're using a courier or admin token for create/update operations.

### Shipment Not Found
Check the tracking number is correct and the shipment exists.

### WebSocket Connection Failed
Verify the token is valid and not expired.
