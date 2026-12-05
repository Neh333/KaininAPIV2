# Kainin API

Go HTTP API for Kainin Store. The active API uses Chi, Huma, GORM, and SQL
Server. It does not use the former PostgreSQL/sqlx server or migration runner.

## Run the API

Requirements:

- Go 1.26.10
- Azure credentials with permission to read the
  `KaininStoreUSDBConnString` secret from the `kaininkv` Key Vault
- A running SuperTokens Core instance

Load Azure credentials locally (for example, with `az login`), set the
environment variables below, then run:

```bash
go run ./cmd/api
```

The API reads its SQL Server connection string from Azure Key Vault. It opens
one GORM connection pool at startup and closes the pool when the process exits.
There is no PostgreSQL connection configuration or migration command in this
project.

## Configuration

`cmd/api` loads `.env` if present and also reads process environment variables.
Set the following values as needed:

- `ENV`, `PORT`, `VERSION`, `ALLOWED_ORIGINS`
- `SUPERTOKENS_CONNECTION_URI`, `SUPERTOKENS_APP_NAME`,
  `SUPERTOKENS_API_DOMAIN`, `SUPERTOKENS_WEBSITE_DOMAIN`
- Optional SuperTokens settings: `SUPERTOKENS_API_KEY`,
  `SUPERTOKENS_API_BASE_PATH`, `SUPERTOKENS_WEBSITE_BASE_PATH`
- Optional Square webhook settings: `SQUARE_WEBHOOK_SIGNATURE_KEY`,
  `SQUARE_WEBHOOK_NOTIFICATION_URL`
- `SQUARE_TOKEN` for authenticated Square customer-address requests
- Optional `BREVO_API_KEY` for newsletter subscription routes

Google, Apple, and GitHub sign-in providers are configured in SuperTokens Core.
The API's SQL Server connection string is retrieved from Azure Key Vault rather
than assembled from `DB_HOST`/`DB_USER` environment variables.
RabbitMQ helper code remains in the repository, but `cmd/api` does not currently
start queue consumers or connect to the RabbitMQ service in `docker-compose.yml`.

## API reference

The Huma-generated OpenAPI document is available at `/openapi.json`; Scalar is
available at `/docs`. Configure `ALLOWED_ORIGINS` with the exact browser origin.
Authenticated requests should use the SuperTokens client/session flow.

The active REST resources include bags, bag items, option types and values,
orders and order items, order statuses, products and product variations,
product options, roles, newsletter subscriptions, and the current user profile.
Catalog reads are public. Bag operations are restricted to the signed-in user;
admin-only writes require `User.IsAdmin`.

The `GET /api/users/me` endpoint provisions a basic non-admin application user
from the authenticated SuperTokens identity on first access. It never links
accounts solely by matching email. Login-method records and newsletter
verification tokens are not exposed through CRUD routes.

`GET /api/login-methods/me` returns safe sign-in method details for the
authenticated user only. There are no general login-method routes, and
authentication identifiers are never returned or writable through the API.

Square webhooks are received at `POST /api/square/webhook` and verified against
the configured signature key and notification URL. Authenticated `GET` and
`PUT /api/account/shipping-address` routes use the Square Customer API; set
`SQUARE_TOKEN` only in the API process.

Brevo routes are `POST /api/brevo/subscribe?email=...` and
`POST /api/brevo/unsubscribe?email=...`. `GET /api/brevo/verified` is reserved
and currently returns `501 Not Implemented`.

Checkout routes are registered, but their handler methods are placeholders and
do not implement checkout or cart behavior yet.

## Database repositories and handlers

Each GORM model has a typed repository in
`internal/service/repositories/model-repositories.go`. These repositories share
the generic `CrudRepository[T]` implementation while retaining model-specific
types and constructors. Huma creates a typed resource handler for each exposed
model and injects its matching repository. Model-specific DTOs and access rules
remain in `internal/transport/http/resources`.

`LoginMethod` has a session-scoped, read-only handler. Its authentication
identifiers remain private.

### Request contexts in Go

The Go equivalent relevant to a request-scoped database operation is
`context.Context` (not an EF-style `DbContext`). It carries cancellation,
deadlines, and request-scoped values. Pass the incoming request context down to
repository methods:

```go
products, err := productRepository.GetAll(r.Context())
```

Repository methods apply it to GORM with `db.WithContext(ctx)`. If the client
cancels the request or the deadline expires, the SQL operation can be canceled
as well. Do not store a request context in a handler or repository; pass it to
each operation.

GORM's `*gorm.DB` is the reusable database/query handle backed by
`database/sql`'s connection pool. Share that handle across handlers and
repositories; GORM builds a query from it for each operation. For a transaction,
use the request context and the transaction handle:

```go
err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
	return tx.Create(&record).Error
})
```

## Project layout

```text
cmd/api/                       API entrypoint and dependency wiring
config/                        Environment configuration
internal/model/                GORM models
internal/service/repositories/ Typed and shared GORM repositories
internal/transport/http/        Huma resources and external-service handlers
```

Run the relevant tests with:

```bash
go test ./...
```
