# Product Catalog API

## Postman Documentation

Official published Postman documentation:

<https://documenter.getpostman.com/view/17094614/2sBXqGq1Z7>

Production-grade REST API for managing the Super Indo product catalog with Go, PostgreSQL, and Redis.

## Overview

This service exposes four public routes:

- `GET /health`
- `POST /products`
- `GET /products`
- `GET /products/{id}`

The API supports product creation, filtered listing, keyset cursor pagination, and single-product lookup. List responses are cached in Redis and invalidated on writes.

## Features

- Product creation with request validation
- Product listing with search, filtering, sorting, and pagination
- Search by product name substring or exact UUID
- Product type normalisation for `Sayuran`, `Protein`, `Buah`, and `Snack`
- Bidirectional cursor pagination with `next_cursor`, `prev_cursor`, and `total_count`
- Redis-backed caching for list endpoints
- RFC 7807 Problem Details for error responses
- PostgreSQL migration and seed scripts
- Unit and integration test coverage
- Docker Compose workflow for local development

## Tech Stack

- Go 1.26
- Chi v5 for HTTP routing
- Google Wire for dependency injection
- PostgreSQL 16
- Redis 7
- Testcontainers for integration tests
- Docker and Docker Compose

## Repository Layout

```text
cmd/api               Application entrypoint and dependency injection bootstrap
internal/             Core application code
docs/                 OpenAPI documentation
migrations/           Database schema migrations
seeder/               Seed data scripts
tests/integration/    Integration test suite
pkg/response/         Shared HTTP response helpers
```

## Prerequisites

- Go 1.26+
- Docker and Docker Compose
- PostgreSQL client tools (`psql`) if you want to run migrations from the host

## Quick Start With Docker Compose

This is the simplest way to run the full stack locally.

1. Start the API, PostgreSQL, and Redis:

```bash
docker compose up -d --build
```

2. Apply the database migration:

```bash
docker exec -i product-catalog-postgres psql -U postgres -d product_catalog < migrations/000001_create_products.up.sql
```

3. Seed sample data:

```bash
docker exec -i product-catalog-postgres psql -U postgres -d product_catalog < seeder/000001_seed_products.sql
```

4. Verify the service:

```bash
curl http://localhost:8081/health
```

Expected response:

```text
ok
```

Notes:

- The containerised API is published on `http://localhost:8081`.
- Inside the container, the application still listens on port `8080`.

## Run The API Natively

If you want to run the Go process directly and keep PostgreSQL and Redis in Docker:

1. Copy the example environment file:

```bash
cp .env.example .env
```

2. Start PostgreSQL and Redis only:

```bash
docker compose up -d postgres redis
```

3. Apply the migration:

```bash
psql "postgres://postgres:postgres@localhost:5432/product_catalog?sslmode=disable" -f migrations/000001_create_products.up.sql
```

4. Seed sample data:

```bash
psql "postgres://postgres:postgres@localhost:5432/product_catalog?sslmode=disable" -f seeder/000001_seed_products.sql
```

5. Start the API:

```bash
go run ./cmd/api
```

With the default `.env.example`, the native process listens on `http://localhost:8080`.

## Configuration

The application reads configuration from environment variables.

| Variable | Default | Description |
| --- | --- | --- |
| `APP_PORT` | `8080` | HTTP listen port for the Go process |
| `APP_ENV` | `development` | Runtime environment label |
| `DB_DSN` | `postgres://postgres:postgres@localhost:5432/product_catalog?sslmode=disable` | PostgreSQL connection string |
| `REDIS_ADDR` | `localhost:6379` | Redis host and port |
| `REDIS_PASSWORD` | empty | Redis password |
| `REDIS_DB` | `0` | Redis database index |
| `CACHE_TTL_SECONDS` | `60` | Cache TTL for product list responses |

## API Summary

### Health Check

`GET /health`

- Returns plain text `ok`
- Intended for local liveness and readiness checks

### Create Product

`POST /products`

Request body:

```json
{
  "name": "Apel Fuji",
  "type": "Buah",
  "price": 25000
}
```

Successful responses return a JSON envelope with `error`, `message`, and `data`.

### List Products

`GET /products`

Supported query parameters:

- `search`: product name substring or UUID
- `type`: `Sayuran`, `Protein`, `Buah`, or `Snack`
- `sort`: `date`, `price`, or `name`
- `order`: `asc` or `desc`
- `limit`: page size, default `20`, maximum `100`
- `cursor`: cursor for forward pagination
- `prev_cursor`: cursor for backward pagination

Example:

```bash
curl "http://localhost:8081/products?search=apel&type=Buah&sort=price&order=desc&limit=2"
```

### Get Product By ID

`GET /products/{id}`

Example:

```bash
curl http://localhost:8081/products/e9a9c15a-b2cc-4a29-a5de-319f95596ef3
```

## Response Conventions

Successful JSON responses use an envelope shape similar to:

```json
{
  "error": false,
  "data": {},
  "meta": {}
}
```

Errors use `application/problem+json` and follow RFC 7807 Problem Details, for example:

```json
{
  "type": "about:blank",
  "title": "Bad Request",
  "status": 400,
  "detail": "invalid request body",
  "instance": "/products"
}
```

## Testing

Run unit tests:

```bash
go test ./...
```

Run integration tests:

```bash
go test -v -tags=integration ./tests/integration/...
```

## API Documentation

The OpenAPI 3.1 specification is maintained at `docs/openapi.yaml`.

To lint the spec with Redocly:

```bash
npx @redocly/cli lint docs/openapi.yaml
```

## Operational Notes

- Product list cache keys are prefixed with `products:list:`.
- Cache entries are invalidated after successful product creation.
- Cursor values are opaque base64url-encoded tokens.
- `sort=date` maps to `created_at` ordering internally.
- Product type input is case-insensitive and normalised before storage.
