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

- `ENV`, `PORT`, `API_VERSION`, `ALLOWED_ORIGINS`
- Do not set `VERSION`: the Square SDK sends it as the `Square-Version` header
- `SUPERTOKENS_CONNECTION_URI`, `SUPERTOKENS_APP_NAME`,
  `SUPERTOKENS_API_DOMAIN`, `SUPERTOKENS_WEBSITE_DOMAIN`
- Optional SuperTokens settings: `SUPERTOKENS_API_KEY`,
  `SUPERTOKENS_API_BASE_PATH`, `SUPERTOKENS_WEBSITE_BASE_PATH`
- `ENV` must be `DEV` (Square Sandbox) or `PROD` (Square Production)
- Square access token: `SQUARE_TOKEN` for `DEV`, `PROD_SQUARE_TOKEN` for `PROD`
- Optional Square webhook settings: `SQUARE_WEBHOOK_SIGNATURE_KEY` and
  `SQUARE_WEBHOOK_NOTIFICATION_URL`, prefixed with `TEST_` for `DEV` or `PROD_`
  for `PROD`
- Optional `BREVO_API_KEY` for newsletter subscription routes

Google, Apple, and GitHub sign-in providers are configured in SuperTokens Core.
The API's SQL Server connection string is retrieved from Azure Key Vault rather
than assembled from `DB_HOST`/`DB_USER` environment variables.
RabbitMQ helper code remains in the repository, but `cmd/api` does not currently
start queue consumers or connect to RabbitMQ.

## API reference

The Huma-generated OpenAPI document is available at `/openapi.json`; Scalar is
available at `/docs`. Configure `ALLOWED_ORIGINS` with the exact browser origin.
Authenticated requests should use the SuperTokens client/session flow.

The active REST resources include bags, bag items, option types and values,
orders and order items, order statuses, products and product variations,
product options, roles, newsletter subscriptions, and the current user profile.
Catalog reads are public. Bag operations are restricted to the signed-in user,
except the `/api/bagitems` routes; admin-only writes require `User.IsAdmin`.

Shoppers use `GET /api/bagitems`, `POST /api/bagitems/add` and
`DELETE /api/bagitems/remove`. The bag belongs to the signed-in user, or for a
guest to the random ID in the `X-Bag-Session-ID` header. A guest bag moves to the
account when both are present. Adding checks live Square inventory.
`GET /api/products/{id}/variants` lists a product's variations with option names,
and `GET /api/products/{id}/images` lists all its Square photos.

The `GET /api/users/me` endpoint provisions a basic non-admin application user
from the authenticated SuperTokens identity on first access. It never links
accounts solely by matching email. Login-method records and newsletter
verification tokens are not exposed through CRUD routes.

`GET /api/login-methods/me` returns safe sign-in method details for the
authenticated user only. There are no general login-method routes, and
authentication identifiers are never returned or writable through the API.

Square webhooks are received at `POST /api/square/webhook` and verified against
the configured signature key and notification URL. Subscribe to
`inventory.count.updated` and `catalog.version.updated`. Either event queues a
background sync of the whole catalog and inventory, which also runs at every
startup to recover missed changes. Items removed from Square are marked out of
stock. Run a single API instance so that syncs cannot overlap.

The host must start the API on incoming requests (or keep it running) and must
not suspend the CPU after a response, or background syncs will stall.

Authenticated `GET` and
`PUT /api/account/shipping-address` routes use the Square Customer API; set
the Square access token only in the API process.

Brevo routes are `POST /api/brevo/subscribe?email=...` and
`POST /api/brevo/unsubscribe?email=...`. `GET /api/brevo/verified` is reserved
and currently returns `501 Not Implemented`.

Checkout requires a signed-in shopper. `GET /api/checkout/config` returns the
public IDs for Square's Web Payments SDK (card, Apple Pay, Google Pay, Cash App
Pay and Afterpay), `POST /api/checkout/shippingRates` quotes EasyPost rates for
the shopper's bag, and `POST /api/checkout` takes payment. The order is saved as
`Pending` before the charge and marked `Paid` after it. `OrderStatus` must
contain both names.

Administrators (`User.IsAdmin`) can open the order overview at
`/admin/orders`. `GET /api/admin/orders` is administrator-only and returns
orders in pages of 25, using the `offset` query parameter. Product names and
SKUs come from the current catalog rather than historical snapshots. This
overview does not yet support buying labels or payment recovery. Checkout does
not purchase shipping labels; until the admin
purchase flow is implemented, purchase labels manually in EasyPost and verify
the shipment and address there.

Customers and administrators can request live EasyPost shipment tracking and
saved tracking updates from the order pages when an EasyPost shipment ID is
associated with the order. The API does not associate manually purchased labels
with orders automatically, or update Square fulfillment.

Saved updates require `migrations/003_tracking_events.sql`, which must first be
tested in an isolated SQL Server database and applied separately; the API does
not apply migrations. Configure `EASYPOST_WEBHOOK_SECRET` with the EasyPost
webhook signing secret and `EASYPOST_WEBHOOK_MODE` as `test` or `production`.
In the matching EasyPost account and mode, configure a webhook pointing to
`POST /api/easypost/webhook` and subscribe to `tracker.updated`. The API
authenticates deliveries, stores events by their EasyPost event ID, and displays
up to 50 updates ordered by tracker and event timestamps. Events without an
associated shipment ID are ignored. Timestamps can tie and do not guarantee
causal order; saved events do not replace the live tracking lookup. Verify the
migration, signature handling, and real event delivery in test mode before
relying on tracking history. The current EasyPost SDK validates the signature
but does not enforce a timestamp replay window; retain event IDs to deduplicate
replayed deliveries.

An unconfirmed payment keeps the local pending order for review. The browser
discourages another attempt after an ambiguous response, but this is not a
server-side idempotency or inventory reservation system and cannot prevent
retries from another device. Do not use checkout for real sales yet.

Refund requests require the SQL Server migration
`migrations/001_refund_requests.sql`. Back up and verify the target database
before applying it; the API does not apply migrations automatically. Customers
may request a full or partial amount from their account. Administrators can
review and close requests in the order overview. Dashboard refunds require
`migrations/002_refund_operations.sql` and are disabled unless
`ENABLE_DASHBOARD_REFUNDS=true` is explicitly set. Test both migrations and
the refund flow in isolated SQL Server and Square Sandbox environments before
enabling this. Submitting or closing a request alone does not issue a refund.
An unconfirmed refund must be reconciled in Square; never create a second
refund for the same unresolved operation. Unknown operations older than 12
hours cannot be retried automatically.

Shipping quotes require the recipient's name and use EasyPost delivery verification. An unverified address
returns HTTP 422; the shopper may confirm it and retry with
`allowUnverified: true`. Verification service failures do not allow bypass.
Configure `EASYPOST_API_KEY` on the API. For optional address suggestions, set
`VITE_GEOAPIFY_API_KEY` when building the storefront and restrict that browser
key to the storefront's origin in Geoapify. Address searches are sent to
Geoapify; suggestions do not guarantee deliverability.

`SQUARE_PAYMENTS_ENV=sandbox` takes test payments (with `SQUARE_TOKEN`) while
the catalog stays live. Never buy a real shipping label for a test order.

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
