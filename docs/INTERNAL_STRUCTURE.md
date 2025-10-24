# Internal Package Structure

This document describes the `internal/` directory structure for each service. The `internal/` packages are **service-specific** and should only be used within their respective service.

## Purpose

The `internal/` directory follows Go's convention where packages under `internal/` cannot be imported by code outside their parent directory. This ensures:

1. **Encapsulation** - Service-specific logic stays within the service
2. **Maintainability** - Changes don't affect other services
3. **Clear boundaries** - Prevents tight coupling between services

## Structure by Service

### User Service (`services/user-service/internal/`)

```
internal/
├── validator/         # Input validation
│   └── user_validator.go
├── security/          # Security utilities
│   └── password.go    # Password hashing with Argon2
├── mapper/            # Domain ↔ DTO mapping
│   └── user_mapper.go
└── errors/            # Service-specific errors
    └── errors.go
```

#### Components

**Validator** (`internal/validator/`)
- Validates user input (email, name, password, ID)
- Email format validation with regex
- Password strength requirements
- Name length constraints

**Security** (`internal/security/`)
- Password hashing using Argon2id
- Secure salt generation
- Constant-time password verification
- Configurable hash parameters

**Mapper** (`internal/mapper/`)
- Converts domain entities to DTOs
- Removes sensitive data (passwords)
- Formats timestamps for API responses

**Errors** (`internal/errors/`)
- Custom error types (UserNotFound, UserAlreadyExists, etc.)
- HTTP status code mapping
- Structured error responses

### Order Service (`services/order-service/internal/`)

```
internal/
├── validator/         # Input validation
│   └── order_validator.go
├── calculator/        # Business calculations
│   └── order_calculator.go
├── mapper/            # Domain ↔ DTO mapping
│   └── order_mapper.go
├── events/            # Event building
│   └── order_events.go
└── errors/            # Service-specific errors
    └── errors.go
```

#### Components

**Validator** (`internal/validator/`)
- Validates order items (quantity, price limits)
- Order status validation
- User ID and Order ID validation
- Maximum items per order enforcement

**Calculator** (`internal/calculator/`)
- Subtotal, tax, shipping calculations
- Discount logic based on item count
- Total order amount computation
- Precision handling for financial calculations

**Mapper** (`internal/mapper/`)
- Order to DTO conversion
- Order summary view generation
- Item-level subtotal calculation
- Multiple DTO types (full, summary)

**Events** (`internal/events/`)
- Order event building (created, updated, cancelled)
- Event type constants
- Timestamp management
- Event ID generation

**Errors** (`internal/errors/`)
- Order-specific errors (OrderNotFound, InvalidStatus, etc.)
- HTTP status code mapping
- Business rule violation errors

### API Gateway (`services/api-gateway/internal/`)

```
internal/
├── router/            # Service routing
│   └── service_router.go
├── middleware/        # HTTP middleware
│   ├── logging.go
│   └── ratelimit.go
└── health/            # Health checking
    └── health_checker.go
```

#### Components

**Router** (`internal/router/`)
- Service resolution from request path
- Route pattern matching
- Resource to service mapping
- Path parsing and validation

**Middleware** (`internal/middleware/`)
- **Logging**: Request/response logging with duration
- **Rate Limiting**: Token bucket algorithm per client IP
  - Configurable rate and time window
  - Automatic cleanup of old buckets
  - Per-client rate tracking

**Health** (`internal/health/`)
- Periodic health checks for backend services
- Service status tracking (healthy, unhealthy, down)
- Concurrent health monitoring
- Health status API

## Usage Guidelines

### ✅ DO

1. **Use `internal/` for service-specific code**
   ```go
   import "github.com/wayar/golang-monorepo-multiservice-starter/services/user-service/internal/validator"
   ```

2. **Create utilities that enhance the service**
   - Validators specific to service domain
   - Calculators for business logic
   - Mappers for API transformations

3. **Keep internal packages focused**
   - Single responsibility per package
   - Clear, descriptive names
   - Well-documented public APIs

### ❌ DON'T

1. **Import internal packages from other services**
   ```go
   // ❌ BAD - Order service cannot import User service internals
   import "github.com/wayar/golang-monorepo-multiservice-starter/services/user-service/internal/validator"
   ```

2. **Put shared code in internal/**
   - Shared utilities belong in `lib/`
   - Cross-service contracts belong in shared packages

3. **Make internal packages too generic**
   - If it's useful across services, move to `lib/`
   - Keep internal truly internal

## Adding New Internal Packages

When adding a new internal package:

1. **Identify the need** - Is it truly service-specific?
2. **Choose location** - Which service does it belong to?
3. **Create package** - Follow naming conventions
4. **Document** - Add godoc comments
5. **Test** - Write unit tests
6. **Update this doc** - Keep documentation current

## Example: Adding a New Validator

```go
// services/user-service/internal/validator/email_validator.go
package validator

type EmailValidator struct {
    // fields
}

func NewEmailValidator() *EmailValidator {
    return &EmailValidator{}
}

func (v *EmailValidator) ValidateDomain(email string) error {
    // service-specific email domain validation
    return nil
}
```

## Benefits

1. **Encapsulation** - Service internals are hidden
2. **Flexibility** - Change internals without affecting others
3. **Clarity** - Clear service boundaries
4. **Maintainability** - Easier to understand and modify
5. **Testing** - Easier to test in isolation

## Related Documentation

- [Clean Architecture Guidelines](../CONTRIBUTING.md#clean-architecture-guidelines)
- [Service Development Guide](../CONTRIBUTING.md#adding-a-new-service)
- [Plugin System](../README.md#plugin-system)
