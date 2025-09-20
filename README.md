# API Concentradora - User Management

This is a Go REST API following Clean Architecture principles for user management.

## Getting Started

### Prerequisites
- Go 1.21 or higher

### Installation
1. Clone the repository
2. Install dependencies:
```bash
go mod tidy
```

3. Run the application:
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### User Management

#### Create User
```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{
    "user": "johndoe",
    "pass": "password123",
    "company": "TechCorp",
    "rol": "admin"
  }'
```

#### Get All Users
```bash
curl -X GET http://localhost:8080/api/users
```

#### Get User by ID
```bash
curl -X GET http://localhost:8080/api/users/{user_id}
```

#### Update User
```bash
curl -X PUT http://localhost:8080/api/users/{user_id} \
  -H "Content-Type: application/json" \
  -d '{
    "user": "johndoe_updated",
    "company": "NewTechCorp",
    "rol": "manager"
  }'
```

#### Delete User
```bash
curl -X DELETE http://localhost:8080/api/users/{user_id}
```

## User Entity Structure

```json
{
  "id": "string (UUID)",
  "user": "string (username)",
  "pass": "string (password)",
  "company": "string (company name)",
  "rol": "string (user role)"
}
```

## Response Examples

### Successful User Creation
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "user": "johndoe",
  "company": "TechCorp",
  "rol": "admin"
}
```

### Error Response
```json
{
  "error": "validation_failed",
  "message": "username is required"
}
```

## Architecture

The project follows Clean Architecture with the following structure:

- `app/`: Application configuration
- `core/`: Business logic (entities, use cases, errors)
- `infrastructure/`: External concerns (handlers, repositories, adapters)

## Testing

Run the application and test with the provided CURL commands above.
