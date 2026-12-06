# Go Store API

**[English](README.md)** · [Español](README.es.md)

**REST API for an online store, built in Go.** Catalog, search, authentication,
cart, checkout, orders and reviews — ready to plug into any frontend.

Go 1.2x · Gin · GORM · PostgreSQL · JWT · Swagger

---

## What it solves

| Business need | What the API provides |
|---|---|
| "I need a store that can grow" | Layered architecture (handler → service → repository) with clean boundaries |
| "Customers must log in safely" | JWT access + refresh tokens, bcrypt password hashing, role-based routes |
| "Checkout must never oversell" | Transactional checkout: validates stock, discounts it and creates the order atomically |
| "I want to integrate it with anything" | Documented REST contract with **Swagger UI at `/swagger`** |
| "It has to be tested" | Automated tests for services, repositories and handlers |

---

## Features

- **Catalog**: categories and products with pagination, filtering and search.
- **Auth**: register, login, refresh token, roles (customer / admin).
- **Cart**: per-user cart persisted in PostgreSQL, add / update / remove items.
- **Checkout**: transactional order creation with stock validation and discount.
- **Orders**: history per user, status and totals.
- **Reviews**: one review per user and product.
- **Admin**: soft delete, product and category management.
- **Docs**: interactive Swagger UI served by the API itself (no CDN).

---

## Stack

| Layer | Technology |
|---|---|
| Language | Go |
| HTTP | Gin |
| ORM | GORM |
| Database | PostgreSQL |
| Auth | JWT (access + refresh), bcrypt |
| Docs | OpenAPI / Swagger UI embedded |
| Tests | `go test` with temporary SQLite |

---

## Quick start

```bash
cp .env.example .env      # database credentials and JWT secret
go run ./cmd/api          # migrations and seed run on start
```

- API: `http://localhost:8080/api/v1`
- Swagger: `http://localhost:8080/swagger`

```bash
go test ./...             # all tests
go test ./internal/services/ -v
```

---

## Security

- Passwords hashed with bcrypt; never stored or logged in plain text.
- JWT signed with a secret from the environment, not the repository.
- Role checks per route; admin endpoints protected.
- Input validation and consistent error responses.
- `.env` ignored by Git.

---

## License

Proprietary. Copyright © 2026 Segar Devs. All rights reserved.
Reading and evaluation allowed; use, copying, modification or distribution without
written permission is not. See [LICENSE](LICENSE).
