# Contributing Guide

Thank you for considering contributing to the Paxel Monorepo project!

## Development Setup

1. **Prerequisites**:
   - Go 1.21 or higher
   - Docker and Docker Compose
   - Make

2. **Clone and Setup**:
   ```bash
   git clone <repository-url>
   cd paxel
   make setup
   ```

## Project Structure

```
.
├── services/           # Microservices
│   ├── user-service/
│   │   ├── domain/    # Business entities and interfaces
│   │   ├── usecase/   # Business logic
│   │   ├── repository/# Data access layer
│   │   └── delivery/  # HTTP handlers
│   ├── order-service/
│   └── api-gateway/
├── lib/               # Shared libraries
├── plugin/            # Plugin system
└── scripts/           # Helper scripts
```

## Clean Architecture Guidelines

Each service follows Clean Architecture principles:

1. **Domain Layer**: 
   - Contains business entities
   - Defines repository interfaces
   - No external dependencies

2. **Usecase Layer**:
   - Implements business logic
   - Depends only on domain layer
   - Independent of delivery mechanism

3. **Repository Layer**:
   - Implements data access
   - Depends on domain interfaces
   - Can use plugins

4. **Delivery Layer**:
   - HTTP handlers
   - Request/response DTOs
   - Depends on usecase layer

## Adding a New Service

1. **Create Service Directory**:
   ```bash
   mkdir -p services/new-service/{domain,usecase,repository,delivery/http,config}
   ```

2. **Define Domain Entities**:
   ```go
   // services/new-service/domain/entity.go
   package domain
   
   type Entity struct {
       ID   string
       Name string
   }
   
   type EntityRepository interface {
       Create(ctx context.Context, entity *Entity) error
       GetByID(ctx context.Context, id string) (*Entity, error)
   }
   ```

3. **Implement Usecase**:
   ```go
   // services/new-service/usecase/entity_usecase.go
   package usecase
   
   type EntityUsecase struct {
       repo domain.EntityRepository
   }
   ```

4. **Add Tests**:
   ```go
   // services/new-service/usecase/entity_usecase_test.go
   package usecase
   
   func TestCreateEntity_Success(t *testing.T) {
       // Test implementation
   }
   ```

## Testing

- Write unit tests for all usecases
- Use mocks for repository dependencies
- Run tests: `make test`
- Check coverage: `make test-coverage`

## Code Style

- Follow standard Go conventions
- Use `gofmt` for formatting
- Run linter: `make lint`

## Plugin Development

To add a new plugin:

1. **Define Interface**:
   ```go
   // plugin/newtype/newtype.go
   package newtype
   
   type Plugin interface {
       Connect(ctx context.Context) error
       Disconnect(ctx context.Context) error
   }
   ```

2. **Implement Plugin**:
   ```go
   // plugin/newtype/implementation.go
   package newtype
   
   type ImplementationPlugin struct {
       // fields
   }
   
   func NewImplementation(config Config) *ImplementationPlugin {
       return &ImplementationPlugin{}
   }
   ```

## Pull Request Process

1. Create a feature branch
2. Make your changes
3. Add tests
4. Run `make test` and `make lint`
5. Update documentation
6. Submit PR with clear description

## Commit Messages

Use conventional commits:
- `feat:` New feature
- `fix:` Bug fix
- `docs:` Documentation
- `test:` Tests
- `refactor:` Code refactoring
- `chore:` Maintenance

Example: `feat: add user authentication usecase`

## Questions?

Open an issue for discussion!
