# SQL Connector API Documentation

## Base URL
```
http://localhost:8080
```

## Endpoints

### Health Check
Check if the API and database are healthy.

**Endpoint:** `GET /health`

**Response:**
```json
{
  "success": true,
  "message": "Service is healthy",
  "data": {
    "status": "ok",
    "database": "connected"
  }
}
```

---

### List All Models
Get a list of available models.

**Endpoint:** `GET /api/v1/models`

**Response:**
```json
{
  "success": true,
  "message": "305 models available",
  "data": {
    "message": "Use GET /api/model/:modelName to get details about a specific model",
    "examples": ["AqueductProject", "ShapeFile", "ShapeFileLayer"]
  }
}
```

---

### Get Model Information
Get detailed information about a specific model including its encrypted table name and field mappings.

**Endpoint:** `GET /api/v1/model/:modelName`

**Parameters:**
- `modelName` (path): Name of the model (e.g., "AqueductProject")

**Example:**
```bash
curl http://localhost:8080/api/v1/model/AqueductProject
```

**Response:**
```json
{
  "success": true,
  "data": {
    "model": "AqueductProject",
    "table": "mk33x3ddgnn56vwj",
    "fieldCount": 11,
    "fields": {
      "enterpriseId": "v6xtta7jsl7libut",
      "owner": "f3lmipwewc4mlcss",
      "projectName": "vgnqgfulk7dh2pif",
      ...
    }
  }
}
```

---

### Find Records (READ)
Search for records in a model using filters.

**Endpoint:** `POST /api/v1/find`

**Request Body:**
```json
{
  "model": "AqueductProject",
  "filters": {
    "enterpriseId": "Test",
    "owner": "admin"
  }
}
```

**Example:**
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

**Response:**
```json
{
  "success": true,
  "message": "Records retrieved successfully",
  "data": {
    "count": 2,
    "columns": ["xi", "ru", "rt", "rm", "f3lmipwewc4mlcss", ...],
    "records": [
      {
        "xi": "123",
        "f3lmipwewc4mlcss": "admin",
        "vgnqgfulk7dh2pif": "Project 1",
        ...
      },
      ...
    ]
  }
}
```

---

### Create Record (CREATE)
Create a new record in a model.

**Endpoint:** `POST /api/v1/create`

**Request Body:**
```json
{
  "model": "AqueductProject",
  "data": {
    "enterpriseId": "MyEnterprise",
    "owner": "admin",
    "projectName": "New Project"
  }
}
```

**Example:**
```bash
curl -X POST http://localhost:8080/api/v1/create \
  -H "Content-Type: application/json" \
  -d '{
    "model": "AqueductProject",
    "data": {
      "enterpriseId": "MyEnterprise",
      "owner": "admin",
      "projectName": "New Project"
    }
  }'
```

**Response:**
```json
{
  "success": true,
  "message": "Record created successfully"
}
```

---

### Update Record (UPDATE)
Update existing records in a model.

**Endpoint:** `POST /api/v1/update`

**Request Body:**
```json
{
  "model": "AqueductProject",
  "filters": {
    "enterpriseId": "MyEnterprise"
  },
  "data": {
    "projectName": "Updated Project Name",
    "owner": "new_admin"
  }
}
```

**Example:**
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

**Response:**
```json
{
  "success": true,
  "message": "Record(s) updated successfully",
  "data": {
    "rowsAffected": 1
  }
}
```

---

### Delete Record (DELETE)
Delete records from a model.

**Endpoint:** `POST /api/v1/delete`

**Request Body:**
```json
{
  "model": "AqueductProject",
  "filters": {
    "enterpriseId": "MyEnterprise",
    "owner": "admin"
  }
}
```

**Example:**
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

**Response:**
```json
{
  "success": true,
  "message": "Record(s) deleted successfully",
  "data": {
    "rowsAffected": 1
  }
}
```

---

## Error Responses

All endpoints return consistent error responses:

```json
{
  "success": false,
  "error": "Error message describing what went wrong"
}
```

**Common HTTP Status Codes:**
- `200 OK`: Request successful
- `201 Created`: Resource created successfully
- `400 Bad Request`: Invalid request body or parameters
- `404 Not Found`: Model or resource not found
- `500 Internal Server Error`: Server or database error
- `503 Service Unavailable`: Database connection failed

---

## Request/Response Format

### General Response Structure
```json
{
  "success": boolean,
  "message": "string (optional)",
  "data": object (optional),
  "error": "string (optional, only when success is false)"
}
```

### Field Mapping
The API automatically translates user-friendly field names to encrypted column names:
- User provides: `"enterpriseId": "Test"`
- API translates to: `"v6xtta7jsl7libut": "Test"`
- SQL executed: `WHERE v6xtta7jsl7libut = $1`

This allows you to work with readable field names while the database uses encrypted column names for security.

---

## CORS

The API includes CORS middleware and accepts requests from any origin. All standard HTTP methods are supported.

---

## Notes

1. **Multiple Filters**: You can use multiple filters in find, update, and delete operations. They are combined with AND logic.
2. **Field Names**: Always use user-friendly field names (e.g., "enterpriseId", not "v6xtta7jsl7libut")
3. **Model Names**: Model names are case-sensitive (e.g., "AqueductProject", not "aqueductproject")
4. **Transactions**: Each request is executed as a single transaction
5. **SQL Injection Protection**: All queries use parameterized statements for security

