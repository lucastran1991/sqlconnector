# SQL Connector - REST API Backend

## Overview
A production-ready Go REST API backend for SQL CRUD operations on PostgreSQL databases with encrypted schemas. It automatically translates user-friendly model and field names to encrypted table and column names using mappings from `models_map.json`.

## Features
- ✅ RESTful API with Gin framework
- ✅ Full CRUD operations (Create, Read, Update, Delete)
- ✅ Connect to PostgreSQL (Docker or local)
- ✅ Automatic field name encryption/decryption using JSON mappings
- ✅ Type-safe query building with parameterized queries
- ✅ Support for 305+ models
- ✅ CORS enabled
- ✅ Health check endpoint
- ✅ Comprehensive error handling
- ✅ Request logging middleware

## Project Structure
```
go-sql-utility/
├── cmd/
│   └── main.go              # Application entry point & HTTP server
├── internal/
│   ├── api/
│   │   ├── handlers.go      # API request handlers
│   │   └── routes.go        # Route definitions & middleware
│   ├── db/
│   │   ├── connect.go       # Database connection
│   │   ├── db_config.go     # Configuration management
│   │   ├── crud.go          # Create operations
│   │   ├── find.go          # Find/Read operations
│   │   ├── update.go        # Update operations
│   │   └── delete.go        # Delete operations
│   └── models/
│       └── mapper.go        # Field mapping utilities
├── go.mod
├── API_DOCUMENTATION.md     # Complete API documentation
└── README.md
```

## Setup Instructions

1. **Navigate to the project directory**
   ```bash
   cd go-sql-utility
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Configure database connection**
   Create or edit `postgres.config` in the parent directory:
   ```
   DB_HOST=127.0.0.1
   DB_PORT=5432
   DB_USER=your_username
   DB_PASSWORD=your_password
   DB_NAME=your_database
   ```

4. **Ensure `models_map.json` is available**
   The utility expects `Schema/models_map.json` in the parent directory.

## Usage

### Starting the API Server
```bash
cd cmd
go run main.go
```

The server will start on port 8080 (or the port specified in the `PORT` environment variable).

### API Endpoints

#### Health Check
```bash
curl http://localhost:8080/health
```

#### Find Records (READ)
```bash
curl -X POST http://localhost:8080/api/v1/find \
  -H "Content-Type: application/json" \
  -d '{
    "model": "AqueductProject",
    "filters": {
      "enterpriseId": "Test"
    }
  }'
```

#### Create Record (CREATE)
```bash
curl -X POST http://localhost:8080/api/v1/create \
  -H "Content-Type: application/json" \
  -d '{
    "model": "AqueductProject",
    "data": {
      "enterpriseId": "MyEnterprise",
      "projectName": "New Project",
      "owner": "admin"
    }
  }'
```

#### Update Record (UPDATE)
```bash
curl -X POST http://localhost:8080/api/v1/update \
  -H "Content-Type: application/json" \
  -d '{
    "model": "AqueductProject",
    "filters": {
      "enterpriseId": "MyEnterprise"
    },
    "data": {
      "projectName": "Updated Project Name"
    }
  }'
```

#### Delete Record (DELETE)
```bash
curl -X POST http://localhost:8080/api/v1/delete \
  -H "Content-Type: application/json" \
  -d '{
    "model": "AqueductProject",
    "filters": {
      "enterpriseId": "MyEnterprise"
    }
  }'
```

#### Get Model Information
```bash
curl http://localhost:8080/api/v1/model/AqueductProject
```

For complete API documentation, see [API_DOCUMENTATION.md](API_DOCUMENTATION.md)

## How It Works

1. **Model Mapping**: The utility loads `models_map.json` which contains:
   - Model names → Encrypted table names
   - Field names → Encrypted column names

2. **Query Translation**: When you query with user-friendly names:
   ```
   Model: "AqueductProject" → Table: "mk33x3ddgnn56vwj"
   Field: "enterpriseId" → Column: "v6xtta7jsl7libut"
   ```

3. **SQL Generation**: Generates proper SQL with encrypted names:
   ```sql
   SELECT * FROM mk33x3ddgnn56vwj WHERE v6xtta7jsl7libut = $1
   ```

## Testing
```bash
go test ./...
```

## Dependencies
- `github.com/gin-gonic/gin` - Web framework
- `github.com/lib/pq` - PostgreSQL driver

## Production Deployment

### Environment Variables
- `PORT`: Server port (default: 8080)

### Running in Production
```bash
# Build the binary
cd cmd
go build -o sqlconnector-api main.go

# Run the binary
./sqlconnector-api
```

### Docker Deployment
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o sqlconnector-api cmd/main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/sqlconnector-api .
COPY postgres.config .
COPY Schema/models_map.json Schema/
EXPOSE 8080
CMD ["./sqlconnector-api"]
```

## Notes
- If running PostgreSQL in Docker, ensure port 5432 is exposed
- Stop local PostgreSQL services if they conflict with Docker
- The API uses parameterized queries for SQL injection protection
- CORS is enabled by default for all origins
- All requests and responses are logged with timestamps and latency
