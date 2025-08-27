# Test Auth Backend

Go backend with JWT auth, PostgreSQL, MongoDB, Redis.

## What it does

- User registration and login with JWT tokens
- Dynamic tables with CRUD operations
- Token storage in Redis
- User data in PostgreSQL
- Table data in MongoDB

## API

### Auth

- `POST /api/v1/register` - Register user (username, password)
- `POST /api/v1/login` - Login user
- `POST /api/v1/logout` - Logout user

### Tables (requires JWT)

- `POST /api/v1/tables` - Create table
- `POST /api/v1/tables/{id}/rows` - Add row
- `GET /api/v1/tables/{id}/rows` - Get rows
- `PUT /api/v1/tables/{id}/rows/{row_id}` - Update row
- `DELETE /api/v1/tables/{id}/rows/{row_id}` - Delete row

### Other

- `GET /health` - Health check

## Quick start

1. Copy `.env.example` to `.env`
2. Run: `docker-compose up -d`
3. Test: `curl http://localhost:8080/health`

## Development

```bash
# Run databases only
make dev

# Run app locally
go run cmd/server/main.go

# Run tests
make test

# Build
make build
```

## Example usage

Register:

```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{"username": "test", "password": "pass123"}'
```

Login:

```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username": "test", "password": "pass123"}'
```

Create table:

```bash
curl -X POST http://localhost:8080/api/v1/tables \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"table_id": "users"}'
```

Add row:

```bash
curl -X POST http://localhost:8080/api/v1/tables/users/rows \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"data": {"name": "John", "age": 30}}'
```

## Environment

Required in `.env`:

```
DB_PASSWORD=your_db_password
JWT_SECRET=your_jwt_secret
MONGO_URI=mongodb://localhost:27017
REDIS_ADDR=localhost:6379
```
