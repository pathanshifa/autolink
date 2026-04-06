# Autolink

A multitenant REST API with RBAC, user management, and JWT auth — built in Go with Gin and PostgreSQL.

---

## Architecture

```
autolink/
├── cmd/
│   ├── api/
│   │   └── main.go                        # Entrypoint — wires all layers
│   └── seed/
│       └── main.go                        # Seeds admin user, tenant, roles
├── docs/                                  # Auto-generated Swagger docs
├── migrations/
│   └── 001_init.sql                       # Database schema
├── internal/
│   ├── controller/
│   │   ├── interfaces.go                  # Controller interfaces
│   │   ├── controllers.go                 # Controller DI container
│   │   ├── auth_controller.go
│   │   ├── user_controller.go
│   │   ├── tenant_controller.go
│   │   ├── role_controller.go
│   │   └── user_tenant_controller.go
│   ├── domain/                            # Pure domain models (no framework deps)
│   │   ├── user.go
│   │   ├── tenant.go
│   │   ├── role.go
│   │   └── user_tenant.go
│   ├── dto/
│   │   ├── request/                       # Request DTOs with validation tags
│   │   │   ├── auth.go
│   │   │   ├── user.go
│   │   │   ├── tenant.go
│   │   │   ├── role.go
│   │   │   └── user_tenant.go
│   │   └── response/                      # Response DTOs
│   │       ├── auth.go
│   │       ├── user.go
│   │       ├── tenant.go
│   │       ├── role.go
│   │       ├── user_tenant.go
│   │       └── common.go
│   ├── infrastructure/                    # All external concerns
│   │   ├── config/
│   │   │   └── config.go                  # Env config loader
│   │   ├── database/
│   │   │   └── postgres.go                # PostgreSQL connection pool
│   │   └── jwt/
│   │       └── jwt.go                     # JWT generation & validation
│   ├── middleware/
│   │   ├── auth.go                        # JWT auth + RequireRole
│   │   └── tenant.go                      # Tenant validation + isolation
│   ├── repository/
│   │   ├── interfaces.go                  # Repository interfaces
│   │   ├── repositories.go                # Repository DI container
│   │   └── postgres/                      # PostgreSQL implementations
│   │       ├── user_repository.go
│   │       ├── tenant_repository.go
│   │       ├── role_repository.go
│   │       └── user_tenant_repository.go
│   ├── router/
│   │   └── router.go                      # Route registration
│   ├── server/
│   │   ├── server.go                      # Server setup + Start
│   │   └── routes/                        # Route groups per domain
│   │       ├── auth_routes.go
│   │       ├── health_routes.go
│   │       ├── user_routes.go
│   │       └── tenant_routes.go
│   └── service/
│       ├── interfaces.go                  # Service interfaces
│       ├── services.go                    # Service DI container
│       ├── auth_service.go
│       ├── user_service.go
│       ├── tenant_service.go
│       ├── role_service.go
│       └── user_tenant_service.go
├── .air.toml                              # Live reload config
├── .env.example
├── Makefile
└── go.mod
```

---

## Layer flow

```
HTTP Request
    → Middleware          (JWT auth → tenant validation → tenant isolation → RBAC)
    → Controller          (parse & validate request DTO)
    → Service             (business logic, through interface)
    → Repository          (DB access, through interface)
    → Domain              (pure models, no framework deps)
    → Response DTO        (shape the output)
```

---

## Dependency injection pattern

Every layer has a container that wires dependencies behind interfaces:

```go
repo := repository.NewRepositories(db)       // wires postgres impls → repo interfaces
svc  := service.NewServices(repo, cfg)       // wires services       → service interfaces
ctrl := controller.NewControllers(svc)       // wires controllers    → controller interfaces
srv  := server.NewServer(ctrl, svc, cfg)     // wires server + router
```

---

## Multitenant auth layer

Every protected request passes through 4 middleware layers in order:

```
Auth()                 → validates JWT, extracts user_id, tenant_id, role
ValidateTenant()       → checks tenant exists and is active in DB
EnforceTenantAccess()  → blocks cross-tenant access (path :tenant_id must match JWT)
RequireRole("admin")   → RBAC check for sensitive routes
```

A user can have **different roles in different tenants** simultaneously — e.g. `admin` in Tenant A and `member` in Tenant B.

---

## Setup

```bash
# 1. Copy and fill in environment variables
cp .env.example .env

# 2. Install tools
make setup

# 3. Run database migration
psql -U postgres -d autolink -f migrations/001_init.sql

# 4. Seed admin user, tenant, and roles
make seed

# 5. Start development server with live reload
make dev
```

---

## Available make commands

| Command | Description |
|---------|-------------|
| `make dev` | Start with live reload (auto swag + rebuild on save) |
| `make run` | Start server once without live reload |
| `make build` | Generate swagger docs and build binary |
| `make swag` | Regenerate swagger docs |
| `make seed` | Seed admin user, tenant, and roles |
| `make migrate` | Run database migrations |
| `make tidy` | Tidy go dependencies |
| `make setup` | Install swag and air tools |

---

## API Reference

### Public
| Method | Route | Description |
|--------|-------|-------------|
| GET | `/health` | Health check |
| GET | `/swagger/index.html` | Swagger UI |
| POST | `/auth/register` | Register user into a tenant |
| POST | `/auth/login` | Login and receive JWT |

### Users (protected)
| Method | Route | Role | Description |
|--------|-------|------|-------------|
| GET | `/api/users` | admin | List all users |
| GET | `/api/users/:user_id` | any | Get user by ID |
| PATCH | `/api/users/:user_id` | self or admin | Update user |
| POST | `/api/users/:user_id/change-password` | self | Change password |
| DELETE | `/api/users/:user_id` | admin | Delete user |
| GET | `/api/users/:user_id/tenants` | any | List tenants for user |

### Tenants (protected)
| Method | Route | Role | Description |
|--------|-------|------|-------------|
| POST | `/api/tenants` | admin | Create tenant |
| GET | `/api/tenants` | any | List tenants |
| GET | `/api/tenants/:tenant_id` | any | Get tenant |
| DELETE | `/api/tenants/:tenant_id` | admin | Delete tenant |

### Roles (protected, per-tenant)
| Method | Route | Role | Description |
|--------|-------|------|-------------|
| POST | `/api/tenants/:tenant_id/roles` | admin | Create role |
| GET | `/api/tenants/:tenant_id/roles` | any | List roles in tenant |
| DELETE | `/api/tenants/:tenant_id/roles/:role_id` | admin | Delete role |

### User-Tenant membership (protected)
| Method | Route | Role | Description |
|--------|-------|------|-------------|
| POST | `/api/tenants/:tenant_id/users` | admin | Assign user to tenant |
| GET | `/api/tenants/:tenant_id/users` | any | List users in tenant with roles |
| PATCH | `/api/tenants/:tenant_id/users/:user_id/role` | admin | Update user role in tenant |
| DELETE | `/api/tenants/:tenant_id/users/:user_id` | admin | Remove user from tenant |

---

## Example requests

```bash
# Login
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@autolink.dev","password":"Admin@1234","tenant_id":"<tenant_id>"}'

# List users (admin)
curl http://localhost:8080/api/users \
  -H "Authorization: Bearer <token>"

# Assign user to tenant
curl -X POST http://localhost:8080/api/tenants/<tenant_id>/users \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"user_id":"<user_id>","tenant_id":"<tenant_id>","role_id":"<role_id>"}'

# Update user role in tenant
curl -X PATCH http://localhost:8080/api/tenants/<tenant_id>/users/<user_id>/role \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"role_id":"<role_id>"}'
```

---

## Key design decisions

- **DI containers per layer** — `NewRepositories`, `NewServices`, `NewControllers` wire each layer behind interfaces, making the system easy to test and extend.
- **Every layer communicates through interfaces** — controllers depend on service interfaces, services depend on repository interfaces. Concrete types never leak across layer boundaries.
- **Role-per-tenant RBAC** — a user can be `admin` in Tenant A and `member` in Tenant B simultaneously. Role is embedded in the JWT scoped to the login tenant.
- **Multitenant isolation middleware** — `EnforceTenantAccess()` blocks any attempt to access another tenant's resources even with a valid JWT.
- **Infrastructure separation** — config, database, and JWT are in `internal/infrastructure/` keeping external concerns isolated from business logic.
- **Domain per file** — each domain model, DTO, and route group has its own file for clarity and scalability.
- **Live reload with swagger** — `make dev` runs Air which triggers `swag init` on every save, keeping docs always in sync.