# Polyloft Package Registry Server

This directory contains the Polyloft package registry server infrastructure. The server will be moved to a separate repository in the future.

## Architecture

- `api/` - RESTful API endpoints for package operations
- `web/` - Web interface for browsing packages
- `db/` - Database models and migrations
- `auth/` - Authentication and user management

## Features (Planned)

### Package Registry
- RESTful API for package operations (upload, search, download)
- Web interface for browsing and discovering packages
- Package search and discovery
- Package statistics and metrics

### Package Identification
- Packages identified as `{package}@{author}` (npm-style)
- Version management: `{package}@{author}@{version}`
- Default to first published package when author not specified
- Support for scoped packages

### User Management
- User account creation and authentication
- OAuth integration (GitHub, Google, etc.)
- API tokens for CLI authentication
- Organization/team support
- Package ownership and permissions

## Configuration

The server URL will be configured via the `POLYLOFT_REGISTRY_URL` environment variable. The CLI will use this URL to interact with the registry.

Default: `https://registry.polyloft.dev` (to be determined)

## Development

### Prerequisites
- Go 1.22.0 or later
- PostgreSQL (or compatible database)

### Running Locally

```bash
# Install dependencies
go mod download

# Start server
go run ./server/cmd/server
```

## API Endpoints

### Package Operations
- `GET /api/packages` - List packages with pagination
- `GET /api/packages/{author}/{name}` - Get latest package version details
- `GET /api/packages/{author}/{name}/{version}` - Get specific version details
- `POST /api/packages` - Publish package with binary data (requires auth)
- `GET /api/download/{author}/{name}` - Download latest package binary
- `GET /api/download/{author}/{name}/{version}` - Download specific version binary

### User Operations
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login and get authentication token
- `POST /api/auth/token` - Generate new API token (requires auth)

### Search
- `GET /api/search?q={query}` - Search packages by name, author, or description

### Health
- `GET /health` - Server health check

## Status

✅ **Fully Implemented** - Phase 2 Complete!

The Polyloft Package Registry is now fully functional with:
- ✅ Complete REST API implementation
- ✅ User registration and authentication
- ✅ Package publishing and retrieval
- ✅ Full-text search
- ✅ In-memory database (ready for production DB integration)
- ✅ Token-based authentication
- ✅ CORS support
- ✅ Standalone server binary

### Quick Start

```bash
# Build and run the server
cd server/cmd
go build -o polyloft-server
./polyloft-server -addr :8080
```

Or run directly:
```bash
go run ./server/cmd/main.go -addr :8080
```

### Example Usage

```bash
# Register a user
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"myuser","email":"user@example.com","password":"mypassword"}'

# Login
TOKEN=$(curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"myuser","password":"mypassword"}' | jq -r '.token')

# Publish a package
curl -X POST http://localhost:8080/api/packages \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name":"mypackage","version":"1.0.0","description":"My package","license":"MIT","entry_point":"main.pf"}'

# Search for packages
curl "http://localhost:8080/api/search?q=mypackage" | jq .

# List all packages
curl http://localhost:8080/api/packages | jq .

# Get specific package
curl http://localhost:8080/api/packages/myuser/mypackage | jq .

# Download package binary
curl -o mypackage.tar.gz http://localhost:8080/api/download/myuser/mypackage
```

See [ROADMAP.md](../ROADMAP.md) for more information.
