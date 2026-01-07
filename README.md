# User Management System

Clean architecture Go-based user management system with REST API, JWT authentication, and SQLite database.

## Quick Start

```bash
# Install dependencies
make install

# Seed database
make seed

# Start development server
make dev
```

## API Endpoints

- `POST /api/v1/login` - User login
- `POST /api/v1/users` - Register user
- `GET /api/v1/users` - Get all users (protected)
- `GET /api/v1/users/:id` - Get user by ID (protected)
- `PUT /api/v1/users/:id` - Update user (protected)
- `DELETE /api/v1/users/:id` - Delete user (protected)

## Test API

```bash
# Register user
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","password":"password123","role":"user"}'

# Login
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@example.com","password":"admin123"}'
```

Server runs on http://localhost:8080