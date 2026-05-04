# URL Shortener

A Go-based URL shortener service with JWT authentication, PostgreSQL persistence, and click analytics.

## Features

- **Create short URLs** with optional custom codes and expiration
- **Redirect** short URLs with 301 redirect + click tracking
- **Click analytics** with recent click history
- **JWT authentication** for protected endpoints
- **Rate limiting** middleware

## Tech Stack

- Go 1.21+
- PostgreSQL
- JWT (stateless auth)
- Docker + Docker Compose

## Quick Start

### Prerequisites

- Go 1.21+
- PostgreSQL
- Docker (optional)

### Setup

1. Clone and install dependencies:
```bash
go mod download
```

2. Copy environment config:
```bash
cp .env.example .env
# Edit .env with your database credentials
```

3. Run database migrations:
```bash
psql -U postgres -d urlshortener -f migrations/001_init.sql
```

4. Start the server:
```bash
go run cmd/server/main.go
```

Or with Docker:
```bash
docker-compose up
```

## API Endpoints

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| POST | `/api/auth/register` | Register new user | No |
| POST | `/api/auth/login` | Login, get JWT | No |
| GET | `/api/auth/me` | Get current user | Yes |
| POST | `/api/urls` | Create short URL | Yes |
| GET | `/api/urls` | List user's URLs | Yes |
| GET | `/api/urls/{code}` | Redirect to original | No* |
| DELETE | `/api/urls/{id}` | Delete a URL | Yes |
| GET | `/api/urls/{id}/stats` | Get click statistics | Yes |

*Public but tracks clicks

## API Documentation

Swagger docs available at `/swagger/`

Regenerate with:
```bash
make swagger
```

## Project Structure

```
url-shortener/
├── cmd/server/        # Entry point
├── internal/
│   ├── config/        # Configuration
│   ├── handler/       # HTTP handlers
│   ├── middleware/    # Auth, logging, rate limit
│   ├── model/         # Domain models
│   ├── repository/    # Data access
│   └── service/       # Business logic
├── pkg/response/      # Shared response types
├── migrations/        # SQL migrations
├── docs/              # Swagger docs
└── docker-compose.yml
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DATABASE_URL` | PostgreSQL connection string | Required |
| `JWT_SECRET` | Secret for JWT signing | Required |
| `JWT_EXPIRY` | Token expiration time | `24h` |
| `APP_PORT` | HTTP server port | `8080` |
| `APP_ENV` | Environment | `development` |