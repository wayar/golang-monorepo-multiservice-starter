# API Examples

This document provides example requests for testing the services.

## User Service Examples

### Create User
```bash
curl -X POST http://localhost:8081/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "alice@example.com",
    "name": "Alice Johnson",
    "password": "securepass123"
  }'
```

### Get User by ID
```bash
curl http://localhost:8081/api/users/550e8400-e29b-41d4-a716-446655440000
```

### List Users
```bash
curl "http://localhost:8081/api/users?limit=10&offset=0"
```

### Update User
```bash
curl -X PUT http://localhost:8081/api/users/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Updated",
    "email": "john.updated@example.com"
  }'
```

### Delete User
```bash
curl -X DELETE http://localhost:8081/api/users/550e8400-e29b-41d4-a716-446655440000
```

## Order Service Examples

### Create Order
```bash
curl -X POST http://localhost:8082/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "items": [
      {
        "product_id": "prod1",
        "name": "Laptop",
        "quantity": 1,
        "price": 999.99
      },
      {
        "product_id": "prod2",
        "name": "Mouse",
        "quantity": 2,
        "price": 29.99
      }
    ]
  }'
```

### Get Order by ID
```bash
curl http://localhost:8082/api/orders/ORDER_ID
```

### Get User Orders
```bash
curl http://localhost:8082/api/orders/user/user123
```

### Update Order Status
```bash
curl -X PUT http://localhost:8082/api/orders/ORDER_ID/status \
  -H "Content-Type: application/json" \
  -d '{
    "status": "confirmed"
  }'
```

Available statuses: `pending`, `confirmed`, `shipped`, `delivered`, `cancelled`

## API Gateway Examples

The gateway routes requests to the appropriate service:

### Via Gateway - Create User
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "bob@example.com",
    "name": "Bob Smith",
    "password": "password123"
  }'
```

### Via Gateway - Create Order
```bash
curl -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "items": [
      {
        "product_id": "prod1",
        "name": "Product",
        "quantity": 1,
        "price": 50.0
      }
    ]
  }'
```

### Health Check
```bash
curl http://localhost:8080/health
```

### Service Discovery
```bash
curl http://localhost:8080/services
```

## Testing Workflow

1. **Start Infrastructure**:
   ```bash
   make docker-up
   ```

2. **Start Services** (in separate terminals):
   ```bash
   # Terminal 1
   make run-user-service
   
   # Terminal 2
   make run-order-service
   
   # Terminal 3
   make run-gateway
   ```

3. **Create a User**:
   ```bash
   curl -X POST http://localhost:8080/api/users \
     -H "Content-Type: application/json" \
     -d '{
       "email": "test@example.com",
       "name": "Test User",
       "password": "password123"
     }'
   ```

4. **Create an Order**:
   ```bash
   curl -X POST http://localhost:8080/api/orders \
     -H "Content-Type: application/json" \
     -d '{
       "user_id": "USER_ID_FROM_STEP_3",
       "items": [
         {
           "product_id": "prod1",
           "name": "Test Product",
           "quantity": 1,
           "price": 99.99
         }
       ]
     }'
   ```

5. **Get User's Orders**:
   ```bash
   curl http://localhost:8080/api/orders/user/USER_ID_FROM_STEP_3
   ```
