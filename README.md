

## Project Overview

The Digital Citizen Charter (DCC) is an e-governance application that provides a platform for government agencies to publish notices and citizens to access government services digitally.


## Architecture

The application follows a **4-layer Architecture**:

1. **Domain Layer** (`internal/domain/`): Pure business logic
2. **Application Layer** (`internal/application/`): Use cases and application services
3. **Infrastructure Layer** (`internal/infrastructure/`): External integrations
4. **Interface Layer** (`internal/interfaces/`): API endpoints and handlers

### Data Flow
```
HTTP Request → Traefik → GraphQL Resolver → Application Service → Domain Service → Repository → Database
```

### Key Design Patterns
- **Repository Pattern**: Data access abstraction
- **Dependency Injection**: Constructor-based DI
- **Command/Query Separation**: Separate read/write operations
- **Domain Events**: Business event handling

---

## Technology Stack

### Backend
- **Language**: Go 1.24+
- **API**: GraphQL with [gqlgen](https://github.com/99designs/gqlgen)
- **Database**: YugabyteDB (PostgreSQL-compatible)
- **ORM**: [SQLC](https://sqlc.dev/) for type-safe SQL
- **Migrations**: [Goose](https://github.com/pressly/goose)
- **Authentication**: [Authelia](https://www.authelia.com/)
- **Authorization**: [OpenFGA](https://openfga.dev/)
- **Hot Reload**: [Air](https://github.com/cosmtrek/air)

### Frontend
- **Framework**: React 18 with TypeScript
- **Build Tool**: Vite
- **Styling**: Tailwind CSS + Carbon Design System
- **State Management**: TanStack Query
- **Routing**: TanStack Router
- **Package Manager**: PNPM

### Infrastructure
- **Containerization**: Docker & Docker Compose
- **Reverse Proxy**: Traefik v3
- **SSL/TLS**: Self-signed certificates (dev), Let's Encrypt (prod)
- **Service Discovery**: Docker labels

---

## Project Structure

```
dcc/
├── cmd/app/                    # Application entrypoint
├── internal/                   # Private application code
│   ├── application/           # Application services & DTOs
│   ├── config/               # Configuration management
│   ├── domain/               # Domain entities & business logic
│   ├── fga/                 # OpenFGA client & middleware
│   ├── infrastructure/      # External service integrations
│   └── interfaces/          # API interfaces & handlers
├── graph/                    # GraphQL schema & resolvers
│   ├── generated/           # Auto-generated GraphQL code
│   ├── resolver/           # GraphQL resolvers
│   └── schema/            # GraphQL schema definitions
├── migrations/             # Database migrations
├── scripts/               # Development & deployment scripts
├── web/                  # React frontend (citizens)
│   ├── src/
│   │   ├── components/   # React components
│   │   ├── hooks/       # Custom React hooks
│   │   ├── lib/        # Utility libraries
│   │   └── routes/     # Application routes
├── admin/               # React admin frontend
├── authelia/           # Authelia configuration
├── openfga/           # OpenFGA models & configuration
├── traefik/          # Traefik configuration & certificates
├── docker-compose.yml    # Container orchestration
├── Makefile             # Development commands
├── gqlgen.yml          # GraphQL code generation config
├── sqlc.yaml          # SQL code generation config
└── .air.toml         # Hot reload configuration
```

---

## Development Setup

### Prerequisites

- Go 1.24+
- Docker & Docker Compose
- PNPM
- Make

### Quick Start

1. **Clone and setup environment**:
```bash
git clone <repository-url>
cd dcc
make setup
```

2. **Start infrastructure**:
```bash
make docker-up
```

3. **Initialize database**:
```bash
make db-setup
```

4. **Start development server**:
```bash
make dev
```

5. **Access applications**:
- Citizens Portal: https://dcc.local
- Admin Portal: https://admin.dcc.local
- GraphQL Playground: https://api.dcc.local
- Traefik Dashboard: https://traefik.dcc.local

### Hosts File Configuration

Add to `/etc/hosts`:
```
127.0.0.1 dcc.local admin.dcc.local auth.dcc.local api.dcc.local traefik.dcc.local fga.dcc.local
```

### Environment Variables

Key environment variables (see `.env.example`):

```bash
# Application
APP_NAME=DCC
ENV=development
PORT=8081

# Database
DATABASE_URL=postgres://dcc_user:dcc_password@localhost:5433/dcc?sslmode=disable

# OpenFGA
OPENFGA_STORE_ID=your_store_id
OPENFGA_API_HOST=http://openfga:8080

# Logging
LOG_LEVEL=info
```

---

## Authentication & Authorization

### Authelia Authentication

**Current Implementation**: Authelia handles authentication with file-based user store.

**Configuration**: `authelia/configuration.yml`
- Session management
- Access control rules
- User database

**Default Users** (see `authelia/users_database.yml`):
- `admin@dcc.local` / `password` (admin group)
- `user@dcc.local` / `password` (users group)

### Switching to Authelia HTTP API

**Recommendation**: Yes, switching to Authelia's HTTP API would provide more flexibility:

#### Benefits:
1. **Direct API Integration**: Programmatic user management
2. **Custom Authentication Flows**: Build custom login/logout pages
3. **Better Frontend Integration**: JWT token handling
4. **Dynamic Permission Management**: Real-time permission updates

#### Implementation Steps:

1. **Update Authelia Configuration**:
```yaml
# authelia/configuration.yml
api:
  enable: true
  address: "tcp://:9091"

authentication_backend:
  ldap:  # or database backend
    url: ldap://openldap:389
    # ... ldap config
```

2. **Backend Integration** (`internal/auth/authelia.go`):
```go
type AutheliaClient struct {
    baseURL string
    httpClient *http.Client
}

func (c *AutheliaClient) ValidateSession(token string) (*User, error) {
    // Validate session via Authelia API
    // Return user info with roles/groups
}

func (c *AutheliaClient) Login(username, password string) (*AuthResponse, error) {
    // Direct login via Authelia API
}
```

3. **Frontend Updates**:
```typescript
// auth service
export const authService = {
    login: async (username: string, password: string) => {
        const response = await fetch('/auth/api/firstfactor', {
            method: 'POST',
            body: JSON.stringify({ username, password }),
        });
        return response.json();
    },
    
    getUser: async () => {
        const response = await fetch('/auth/api/user');
        return response.json();
    }
};
```

### OpenFGA Authorization

**Fine-grained permissions** using relationship-based access control.

#### Authorization Model

```fga
model
  schema 1.1

type user

type organization
  relations
    define member: [user]
    define admin: [user]
    define can_view: member or admin
    define can_edit: admin
    define can_delete: admin

type notice
  relations
    define project: [project]
    define author: [user]
    define assignee: [user]
    define can_view: author or assignee or project->can_view
    define can_edit: author or project->can_edit
    define can_delete: author or project->can_delete
```

#### Backend Usage

```go
// Check permission
allowed, err := fgaClient.Check(ctx, "user:john", "can_edit", "notice:123")

// Grant permission  
err = fgaClient.Write(ctx, "user:jane", "editor", "project:456")

// Helper methods
canEdit, err := fgaClient.CanEditNotice(ctx, userID, noticeID)
```

#### Frontend Usage

```typescript
const { canEditNotice } = usePermissions();

const canEdit = await canEditNotice(userId, noticeId);
if (canEdit) {
    // Show edit button
}
```

---

## Database Management

### Database Schema

**Primary Database**: PostgreSQL-compatible (YugabyteDB)
**Migration Tool**: Goose

### Migration Workflow

1. **Create Migration**:
```bash
make migrate-create NAME=add_user_preferences
```

2. **Run Migrations**:
```bash
make migrate-up
```

3. **Rollback**:
```bash
make migrate-down
```

4. **Check Status**:
```bash
make migrate-status
```

### SQLC Code Generation

**Configuration**: `sqlc.yaml`

1. **Write SQL queries** in `internal/db/queries/`:
```sql
-- name: GetNoticeByID :one
SELECT * FROM notices WHERE id = $1;

-- name: CreateNotice :one
INSERT INTO notices (title, content, category, priority, published_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;
```

2. **Generate Go code**:
```bash
make sqlc-gen
```

3. **Use generated code**:
```go
notice, err := q.GetNoticeByID(ctx, noticeID)
newNotice, err := q.CreateNotice(ctx, CreateNoticeParams{
    Title: "New Notice",
    Content: "Notice content",
    // ...
})
```

### Database Seeding

**Seed data**: `scripts/seed.sql`
```bash
make db-seed
```

### Backup & Restore

```bash
# Backup
make db-backup

# Connect to database
make db-connect
```

---

## API Development

### GraphQL API

**Schema Definition**: `graph/schema/*.graphqls`

#### Adding New Types

1. **Define schema** (`graph/schema/user.graphqls`):
```graphql
type User {
  id: ID!
  email: String!
  name: String!
}

extend type Query {
  users: [User!]!
  user(id: ID!): User
}

extend type Mutation {
  createUser(input: NewUser!): User!
}
```

2. **Generate code**:
```bash
make graphql-gen
```

3. **Implement resolver** (`graph/resolver/user.resolvers.go`):
```go
func (r *queryResolver) Users(ctx context.Context) ([]*dto.User, error) {
    return r.UserHandler.GetUsers(ctx)
}

func (r *mutationResolver) CreateUser(ctx context.Context, input dto.NewUser) (*dto.User, error) {
    return r.UserHandler.CreateUser(ctx, input)
}
```

#### GraphQL Queries & Mutations

**Example Queries**:
```graphql
# Get active notices
query GetActiveNotices {
  activeNotices {
    id
    title
    content
    category
    priority
  }
}

# Create notice
mutation CreateNotice($input: NewNotice!) {
  createNotice(input: $input) {
    id
    title
  }
}
```

### Error Handling

**Custom Error Types**:
```go
type DomainError struct {
    Code    string
    Message string
    Details map[string]interface{}
}

func (e DomainError) Error() string {
    return e.Message
}

// Usage in resolvers
func (r *noticeResolver) UpdateNotice(ctx context.Context, input dto.UpdateNotice) (*dto.Notice, error) {
    notice, err := r.noticeService.Update(ctx, input)
    if err != nil {
        return nil, &DomainError{
            Code:    "NOTICE_UPDATE_FAILED",
            Message: "Failed to update notice",
            Details: map[string]interface{}{"noticeId": input.ID},
        }
    }
    return notice, nil
}
```

### API Testing

**GraphQL Playground**: Available at https://api.dcc.local

**Example Test**:
```bash
curl -X POST https://api.dcc.local/query \
  -H "Content-Type: application/json" \
  -d '{"query": "{ activeNotices { id title } }"}'
```

---

## Frontend Development

### Web Application (Citizens)

**Location**: `web/`
**Tech Stack**: React + TypeScript + Vite + Tailwind CSS

#### Component Structure

```typescript
// Component example
import { Notice } from '../lib/graphql';

interface NoticeCardProps {
  notice: Notice;
}

export function NoticeCard({ notice }: NoticeCardProps) {
  return (
    <div className="bg-white rounded-lg shadow-md p-6">
      <h3 className="text-lg font-semibold">{notice.title}</h3>
      <p className="text-gray-600 mt-2">{notice.content}</p>
      <div className="mt-4 flex gap-2">
        <span className={`px-2 py-1 rounded text-sm ${getCategoryStyle(notice.category)}`}>
          {notice.category}
        </span>
        <span className={`px-2 py-1 rounded text-sm ${getPriorityStyle(notice.priority)}`}>
          {notice.priority}
        </span>
      </div>
    </div>
  );
}
```

#### State Management

**TanStack Query** for server state:
```typescript
// hooks/useNotices.ts
import { useQuery } from '@tanstack/react-query';
import { graphqlClient, GET_ACTIVE_NOTICES } from '../lib/graphql';

export function useActiveNotices() {
  return useQuery({
    queryKey: ['notices', 'active'],
    queryFn: () => graphqlClient.request(GET_ACTIVE_NOTICES),
  });
}
```

#### Routing

**TanStack Router**:
```typescript
// routes/index.tsx
import { createFileRoute } from '@tanstack/react-router';
import { NoticesList } from '../components/NoticesList';

export const Route = createFileRoute('/')({
  component: HomePage,
});

function HomePage() {
  return (
    <div>
      <h1>Digital Citizen Charter</h1>
      <NoticesList />
    </div>
  );
}
```

### Admin Application

**Location**: `admin/`
**Similar structure** to web app but with admin-specific features

#### Permission-Based UI

```typescript
// components/PermissionGate.tsx
import { usePermissions } from '../lib/fga';

interface PermissionGateProps {
  userId: string;
  relation: string;
  object: string;
  children: React.ReactNode;
  fallback?: React.ReactNode;
}

export function PermissionGate({ userId, relation, object, children, fallback }: PermissionGateProps) {
  const { checkPermission } = usePermissions();
  const [hasPermission, setHasPermission] = useState(false);

  useEffect(() => {
    checkPermission(userId, relation, object).then(setHasPermission);
  }, [userId, relation, object]);

  return hasPermission ? children : fallback || null;
}

// Usage
<PermissionGate userId={user.id} relation="can_edit" object={`notice:${notice.id}`}>
  <EditButton />
</PermissionGate>
```

### Development Commands

```bash
# Frontend development
make frontend-dev      # Start web dev server
make frontend-build    # Build for production
make frontend-lint     # Lint frontend code

# Admin development  
make admin-dev         # Start admin dev server
make admin-build       # Build admin for production
make admin-lint        # Lint admin code
```

---

## Docker & Deployment

### Container Architecture

**Services**:
- `yugabyte-master` & `yugabyte-tserver`: Database cluster
- `traefik`: Reverse proxy with automatic SSL
- `authelia`: Authentication server
- `openfga`: Authorization server
- `dcc-app`: Go backend application
- `dcc-web`: React frontend (citizens)
- `dcc-admin`: React admin frontend

### Development Deployment

```bash
# Start all services
make docker-up

# View logs
make docker-logs
make docker-logs-app    # Backend logs only
make docker-logs-web    # Frontend logs only

# Rebuild and restart
make docker-rebuild

# Clean reset
make docker-reset
```

### Production Deployment

1. **Environment Configuration**:
```bash
# .env.production
ENV=production
DATABASE_URL=postgres://user:pass@prod-db:5432/dcc
OPENFGA_STORE_ID=prod_store_id
```

2. **SSL Certificates**:
```yaml
# traefik/certificates.yml
tls:
  stores:
    default:
      defaultCertificate:
        certFile: /etc/traefik/certs/cert.pem
        keyFile: /etc/traefik/certs/key.pem
```

3. **Deploy**:
```bash
docker-compose -f docker-compose.yml -f docker-compose.prod.yml up -d
```

### Health Checks

**Application Health**: `/health`
```json
{
  "status": "healthy",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

**Service Monitoring**:
```bash
# Check service status
docker-compose ps

# Health check specific service
docker-compose exec dcc-app curl http://localhost:8081/health
```

---

## Testing

### Backend Testing

**Test Structure**:
```
internal/
├── domain/
│   └── notice/
│       ├── entity.go
│       └── entity_test.go
├── application/
│   └── notice/
│       ├── service.go
│       └── service_test.go
└── infrastructure/
    └── repository/
        ├── notice_repository.go
        └── notice_repository_test.go
```

**Unit Tests**:
```go
// internal/domain/notice/entity_test.go
func TestNotice_Validate(t *testing.T) {
    tests := []struct {
        name    string
        notice  Notice
        wantErr bool
    }{
        {
            name: "valid notice",
            notice: Notice{
                Title:       "Test Notice",
                Content:     "Test content",
                Category:    "GENERAL",
                Priority:    "MEDIUM",
                PublishedBy: "admin",
            },
            wantErr: false,
        },
        {
            name: "empty title",
            notice: Notice{
                Content: "Test content",
            },
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.notice.Validate()
            if (err != nil) != tt.wantErr {
                t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

**Integration Tests**:
```go
// internal/infrastructure/repository/notice_repository_test.go
func TestNoticeRepository_Integration(t *testing.T) {
    db := setupTestDB(t)
    defer db.Close()

    repo := NewNoticeRepository(db, logger.New("test"))
    
    notice := &domain.Notice{
        Title:    "Test Notice",
        Content:  "Test content",
        Category: "GENERAL",
        Priority: "MEDIUM",
    }

    created, err := repo.Create(context.Background(), notice)
    require.NoError(t, err)
    assert.NotEmpty(t, created.ID)
    assert.Equal(t, notice.Title, created.Title)
}
```

### Frontend Testing

**Test Setup** (`web/src/test-setup.ts`):
```typescript
import { vi } from 'vitest';
import { render } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';

export function renderWithProviders(ui: React.ReactElement) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });

  return render(
    <QueryClientProvider client={queryClient}>
      {ui}
    </QueryClientProvider>
  );
}
```

**Component Tests**:
```typescript
// components/NoticeCard.test.tsx
import { describe, it, expect } from 'vitest';
import { screen } from '@testing-library/react';
import { renderWithProviders } from '../test-setup';
import { NoticeCard } from './NoticeCard';

describe('NoticeCard', () => {
  it('renders notice information correctly', () => {
    const notice = {
      id: '1',
      title: 'Test Notice',
      content: 'Test content',
      category: 'GENERAL',
      priority: 'MEDIUM',
      // ... other properties
    };

    renderWithProviders(<NoticeCard notice={notice} />);

    expect(screen.getByText('Test Notice')).toBeInTheDocument();
    expect(screen.getByText('Test content')).toBeInTheDocument();
    expect(screen.getByText('GENERAL')).toBeInTheDocument();
  });
});
```

### Running Tests

```bash
# Backend tests
make test

# Frontend tests
cd web && pnpm test
cd admin && pnpm test

# E2E tests (if implemented)
make test-e2e
```

---

## Best Practices

### Code Organization

1. **Domain-Driven Design**: Keep business logic in domain layer
2. **Dependency Injection**: Use constructor injection
3. **Interface Segregation**: Small, focused interfaces
4. **Error Handling**: Use typed errors with context

### Security

1. **Input Validation**: Validate all inputs at application boundary
2. **SQL Injection Prevention**: Use SQLC parameterized queries
3. **XSS Prevention**: Sanitize HTML content
4. **CSRF Protection**: Use proper CORS configuration
5. **Authentication**: Always verify user identity
6. **Authorization**: Check permissions before operations

### Performance

1. **Database Indexing**: Index frequently queried columns
2. **Query Optimization**: Use EXPLAIN ANALYZE for slow queries
3. **Caching**: Implement appropriate caching strategies
4. **Pagination**: Limit query results
5. **Connection Pooling**: Configure database connection limits

### Git Workflow

1. **Feature Branches**: Create feature branches from `main`
2. **Conventional Commits**: Use conventional commit messages
3. **Pull Requests**: Require code review before merging
4. **Testing**: Ensure tests pass before merging

### Code Quality

1. **Linting**: Use golangci-lint for Go, ESLint for TypeScript
2. **Formatting**: Use gofmt for Go, Prettier for TypeScript
3. **Documentation**: Document public APIs and complex logic
4. **Testing**: Maintain good test coverage

---

## Troubleshooting

### Common Issues

#### Database Connection Issues

**Problem**: Cannot connect to database
**Solution**:
```bash
# Check if database is running
docker-compose ps yugabyte-tserver

# Check database logs
docker-compose logs yugabyte-tserver

# Reset database
make docker-down docker-up db-setup
```

#### GraphQL Schema Issues

**Problem**: GraphQL resolver compilation errors
**Solution**:
```bash
# Regenerate GraphQL code
make graphql-gen

# Check schema syntax
gqlgen validate
```

#### Frontend Build Issues

**Problem**: TypeScript compilation errors
**Solution**:
```bash
# Clear node_modules and reinstall
cd web && rm -rf node_modules && pnpm install

# Check for type errors
cd web && pnpm build
```

#### SSL Certificate Issues

**Problem**: HTTPS not working in development
**Solution**:
```bash
# Regenerate certificates
make setup-certs

# Check certificate validity
openssl x509 -in traefik/certs/dcc.local.crt -text -noout
```

#### OpenFGA Permission Issues

**Problem**: Permission checks always return false
**Solution**:
```bash
# Check OpenFGA service
curl -X GET http://localhost:8080/stores

# Verify store ID configuration
echo $OPENFGA_STORE_ID

# Check authorization model
curl -X GET http://localhost:8080/stores/$OPENFGA_STORE_ID/authorization-models
```

### Debug Tools

**Backend Debugging**:
```bash
# Enable debug logging
export LOG_LEVEL=debug

# Use Go debugger
dlv debug cmd/app/main.go
```

**Database Debugging**:
```bash
# Connect to database
make db-connect

# Query logs
docker-compose logs yugabyte-tserver | grep -i error
```

**Frontend Debugging**:
```bash
# Development mode with source maps
cd web && pnpm dev

# Build analysis
cd web && pnpm build --analyze
```

---

## Migration Guides

### Migrating to Authelia HTTP API

1. **Update Authelia Configuration**:
```yaml
# authelia/configuration.yml
server:
  address: "tcp://:9091"
  endpoints:
    enable: true
    authz:
      forward-auth:
        implementation: 'ForwardAuth'
```

2. **Implement Backend Auth Service**:
```go
// internal/auth/authelia_http.go
type AutheliaHTTPClient struct {
    baseURL    string
    httpClient *http.Client
}

func (c *AutheliaHTTPClient) ValidateToken(token string) (*UserInfo, error) {
    req, _ := http.NewRequest("GET", c.baseURL+"/api/user", nil)
    req.Header.Set("Authorization", "Bearer "+token)
    
    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var userInfo UserInfo
    json.NewDecoder(resp.Body).Decode(&userInfo)
    return &userInfo, nil
}
```

3. **Update Frontend Authentication**:
```typescript
// lib/auth.ts
export const authAPI = {
    login: async (credentials: LoginCredentials) => {
        const response = await fetch('/auth/api/firstfactor', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(credentials),
        });
        return response.json();
    },
    
    logout: async () => {
        await fetch('/auth/api/logout', { method: 'POST' });
    },
    
    getUser: async () => {
        const response = await fetch('/auth/api/user');
        if (!response.ok) throw new Error('Not authenticated');
        return response.json();
    },
};
```

### Adding gRPC Support

While the current architecture uses GraphQL, adding gRPC support would follow these steps:

1. **Add Protocol Buffers**:
```protobuf
// proto/notice.proto
syntax = "proto3";
package notice;

service NoticeService {
  rpc GetNotices(GetNoticesRequest) returns (GetNoticesResponse);
  rpc CreateNotice(CreateNoticeRequest) returns (Notice);
  rpc UpdateNotice(UpdateNoticeRequest) returns (Notice);
  rpc DeleteNotice(DeleteNoticeRequest) returns (DeleteNoticeResponse);
}

message Notice {
  string id = 1;
  string title = 2;
  string content = 3;
  string category = 4;
  string priority = 5;
  bool is_active = 6;
}
```

2. **Generate Go Code**:
```bash
# Install protoc and Go plugins
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Generate code
protoc --go_out=. --go-grpc_out=. proto/*.proto
```

3. **Implement gRPC Server**:
```go
// internal/interfaces/grpc/notice_server.go
type NoticeServer struct {
    noticeService *application.NoticeService
    pb.UnimplementedNoticeServiceServer
}

func (s *NoticeServer) GetNotices(ctx context.Context, req *pb.GetNoticesRequest) (*pb.GetNoticesResponse, error) {
    notices, err := s.noticeService.GetNotices(ctx, req.Filter)
    if err != nil {
        return nil, err
    }
    
    var pbNotices []*pb.Notice
    for _, notice := range notices {
        pbNotices = append(pbNotices, noticeToPB(notice))
    }
    
    return &pb.GetNoticesResponse{Notices: pbNotices}, nil
}
```

4. **Update Main Server**:
```go
// cmd/app/main.go
func setupGRPCServer(app *Application) *grpc.Server {
    s := grpc.NewServer()
    
    noticeServer := grpc_interface.NewNoticeServer(app.NoticeService)
    pb.RegisterNoticeServiceServer(s, noticeServer)
    
    return s
}

func main() {
    // ... existing setup
    
    grpcServer := setupGRPCServer(app)
    go func() {
        log.Fatal(grpcServer.Serve(lis))
    }()
    
    // ... rest of main
}
```

### Database Migration from PostgreSQL to Other Systems

If migrating from YugabyteDB to another database:

1. **Update SQLC Configuration**:
```yaml
# sqlc.yaml
version: "2"
sql:
  - engine: "mysql"  # or "sqlite"
    queries: "internal/db/queries"
    schema: "migrations"
    gen:
      go:
        package: "models"
        out: "internal/db/models"
```

2. **Update Migration Tool**:
```bash
# For MySQL
goose -dir migrations mysql "user:pass@/dbname" up

# For SQLite
goose -dir migrations sqlite3 db.sqlite3 up
```

3. **Update Connection String**:
```go
// internal/infrastructure/database/connection.go
func NewConnection(cfg *config.DatabaseConfig) (*sql.DB, error) {
    switch cfg.Engine {
    case "postgres":
        return sql.Open("postgres", cfg.URL)
    case "mysql":
        return sql.Open("mysql", cfg.URL)
    case "sqlite3":
        return sql.Open("sqlite3", cfg.URL)
    default:
        return nil, fmt.Errorf("unsupported database engine: %s", cfg.Engine)
    }
}
```

---

## Additional Resources

### Official Documentation
- [Go Documentation](https://golang.org/doc/)
- [GraphQL Specification](https://graphql.org/learn/)
- [OpenFGA Documentation](https://openfga.dev/docs)
- [Authelia Documentation](https://www.authelia.com/docs/)
- [Docker Compose Reference](https://docs.docker.com/compose/)

### Development Tools
- [gqlgen](https://gqlgen.com/) - GraphQL server library for Go
- [SQLC](https://sqlc.dev/) - Generate type-safe Go from SQL
- [Air](https://github.com/cosmtrek/air) - Live reload for Go apps
- [TanStack Query](https://tanstack.com/query) - Data fetching for React

### Community Resources
- [Go Best Practices](https://github.com/golang-standards/project-layout)
- [Clean Architecture Guide](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [GraphQL Best Practices](https://graphql.org/learn/best-practices/)

---

This guide provides a comprehensive overview of the DCC application architecture, development practices, and deployment strategies. For specific questions or issues not covered here, consult the relevant documentation or reach out to the development team.
