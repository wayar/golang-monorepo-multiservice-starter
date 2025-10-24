# Monorepo Starter Project - Clean Architecture Multi-Service

A Go monorepo demonstrating clean architecture principles with multiple microservices, shared libraries, and plugin system.

## Project Structure

```
.
├── services/           # Microservices
│   ├── user-service/   # User management service
│   ├── order-service/  # Order management service
│   └── api-gateway/    # Dynamic API gateway
├── lib/                # Shared libraries
│   ├── config/         # Configuration management
│   ├── logger/         # Logging utilities
│   └── response/       # Standard API response
├── plugin/             # Plugin system
│   ├── database/       # Database plugins (MySQL, MongoDB)
│   ├── cache/          # Cache plugins (Redis)
│   └── queue/          # Message queue plugins (RabbitMQ)
└── docker-compose.yml  # Infrastructure setup

## Architecture

Each service follows Clean Architecture with:
- **Domain**: Business entities and interfaces
- **Usecase**: Business logic
- **Repository**: Data access implementations
- **Delivery**: HTTP handlers (Gin framework)

## Features

- ✅ Clean Architecture
- ✅ Multiple database support (MySQL, MongoDB)
- ✅ Caching with Redis
- ✅ Message queue with RabbitMQ
- ✅ Plugin system for easy extension
- ✅ Unit tests with mocks
- ✅ Dynamic API gateway
- ✅ Dockerized infrastructure

## Quick Start

1. **Start infrastructure**:
   ```bash
   docker-compose up -d
   ```

2. **Run services**:
   ```bash
   # User Service
   make run-user-service
   
   # Order Service
   make run-order-service
   
   # API Gateway
   make run-gateway
   ```

3. **Run tests**:
   ```bash
   make test
   ```

## API Endpoints

### User Service (Port 8081)
- POST /api/users - Create user
- GET /api/users/:id - Get user
- GET /api/users - List users
- PUT /api/users/:id - Update user
- DELETE /api/users/:id - Delete user

### Order Service (Port 8082)
- POST /api/orders - Create order
- GET /api/orders/:id - Get order
- GET /api/orders/user/:userId - List user orders
- PUT /api/orders/:id/status - Update order status

### API Gateway (Port 8080)
- Routes dynamically to all services
- Supports service discovery
- Load balancing ready

## Configuration

Each service uses YAML configuration in `config/config.yaml`:

```yaml
server:
  port: 8081
database:
  mysql:
    host: localhost
    port: 3306
    user: root
    password: password
  mongodb:
    uri: mongodb://localhost:27017
redis:
  host: localhost
  port: 6379
rabbitmq:
  url: amqp://guest:guest@localhost:5672/
```

## Testing

Run all tests:
```bash
make test
```

Run with coverage:
```bash
make test-coverage
```

## License

MIT
