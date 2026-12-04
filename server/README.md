# E-commerce microservices

An API gateway plus ten Laravel-Go services, each in its own folder under `server/`.

## Gateway

Clients use one address, `http://localhost:8000` (`GATEWAY_PORT` in `.env`). The gateway is nginx. Its configuration lives in `gateway/config/`:

| File | Holds |
|---|---|
| `nginx.conf` | main settings: port (`GATEWAY_PORT`), rate limit (`GATEWAY_RATE_LIMIT`), request IDs, JSON error replies, blocked paths |
| `upstreams.conf` | where each service listens (`<NAME>_SERVICE_HOST` and `_PORT` from `.env`) |
| `routes.conf` | which path goes to which service |

It passes each request unchanged to the service that owns its path:

| Path | Service |
|---|---|
| `/api/v1/auth/*` | auth-service |
| `/api/v1/profiles/*` | user-service |
| `/api/v1/inventory/*` | inventory-service |
| `/api/v1/products/*` | product-service |
| `/api/v1/categories/*` | category-service |
| `/api/v1/payments/*` | payment-service |
| `/api/v1/orders/*` | order-service |
| `/api/v1/notifications/*` | notification-service |
| `/api/v1/cart/*` | cart-service |
| `/api/v1/search` | search-service |

It also does the following:
- answers every other path with 404, including the services' `/api/v1/internal/*` routes, so those can't be reached from outside;
- limits each client IP to `GATEWAY_RATE_LIMIT` requests per minute (120 by default), with short bursts allowed, and answers `429` beyond that;
- gives each request an `X-Request-ID`, passes it to the service and returns it in the response;
- answers its own health check at `GET /up`;
- returns nginx's own errors (429, 502, 504) as JSON, like the services do.

To add a service, add its `_PORT`, `_HOST` and `_URL` to `.env`, an `upstream` block to `upstreams.conf` and a `location` block to `routes.conf`.

## Services
 Each one is an independent Go module with its own database, Dockerfile and migrations.

Every service has the same folders:

| Folder | Holds |
|---|---|
| `bootstrap/` | `app.go`: routes, database driver, migrations and services for the framework |
| `routes/` | `api.go`: the service's URLs |
| `middleware/` | the login check, which verifies the JWT (and the internal-key check where needed) |
| `controller/` | request handlers and input validation |
| `services/` | business logic, plus `services.go`, which builds everything once at startup |
| `repository/` | all database queries |
| `models/` | one struct per table |
| `migrations/` | schema changes, listed in `migrations.go` |
| `utils/` | small helpers: reading `{id}`, `{"message": …}` replies, required settings, JWT checking (`jwt.go`) and CORS (`cors.go`) |

| Service | Port | Owns |
|---|---|---|
| auth-service | 8001 | accounts, passwords, Google login, JWTs and refresh tokens |
| user-service | 8002 | user profiles |
| inventory-service | 8003 | stock per product |
| product-service | 8004 | products and prices |
| category-service | 8005 | categories |
| payment-service | 8006 | payments |
| order-service | 8007 | orders and order items |
| notification-service | 8008 | notifications sent to users (by email) |
| cart-service | 8009 | each user's shopping cart |
| search-service | 8010 | a searchable copy of the catalogue |

Every service answers `GET /up` for health checks and serves its API under `/api/v1`.

## Configuration: one `.env` for everything

All settings live in a single `server/.env` (copy it from `server/.env.example`). Services have no `.env` files of their own, and no port or URL is hard-coded in the compose file, the Dockerfiles, the nginx config or the Go code.

| In `.env` | Example | Used by |
|---|---|---|
| `<NAME>_SERVICE_PORT` | `ORDER_SERVICE_PORT=8007` | the service's `SERVER_PORT`, its published port, and the gateway |
| `<NAME>_SERVICE_HOST` | `ORDER_SERVICE_HOST=order-service` | the gateway's `upstreams.conf` |
| `<NAME>_SERVICE_URL` | `ORDER_SERVICE_URL=http://${ORDER_SERVICE_HOST}:${ORDER_SERVICE_PORT}` | services that call that service |
| `<NAME>_DATABASE_URL` | `ORDER_DATABASE_URL=postgres://…/order_service` | the service's `DATABASE_URL` |
| `GATEWAY_PORT`, `GATEWAY_RATE_LIMIT` | `8000`, `120` | the gateway |
| `INTERNAL_API_KEY` | a long random string | every service-to-service call |
| `JWT_PRIVATE_KEY` | 64 hex characters | auth-service only: signs access tokens |
| `JWT_PUBLIC_KEY` | 64 hex characters | every service: checks access tokens |
| `JWT_ISSUER` | `ecommerce-auth-service` | written into each token and checked by every service |
| `JWT_ACCESS_TOKEN_EXPIRE_MINUTES` | `15` | how long an access token works |
| `JWT_REFRESH_TOKEN_EXPIRE_DAYS` | `30` | how long a refresh token works |
| `JWT_COOKIE_SECURE` | `false` (`true` in production) | send the login cookies over HTTPS only |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:3000` | browser frontends allowed to call the API with the login cookies |
| `POSTGRES_*`, `PAYMENT_CURRENCY`, `MAIL_*`, timeouts | | Postgres, payment- and notification-service |

To move a service to another port, change its `<NAME>_SERVICE_PORT`. Its URL is built from the port, so every caller, the gateway and the published port all follow. `docker-compose.yml` maps the shared names onto what each service reads (`ORDER_DATABASE_URL` becomes order-service's `DATABASE_URL`, for example), and it stops with a message naming any value missing from `.env`.

## Run everything

```shell
cp .env.example .env
# In .env, set:
#   INTERNAL_API_KEY   openssl rand -hex 32
#   AUTH_APP_KEY       echo "base64:$(openssl rand -base64 32)"
#   JWT_PRIVATE_KEY and JWT_PUBLIC_KEY (see below)
docker compose up --build
```

Make the JWT key pair (Ed25519, 64 hex characters each) with openssl:

```shell
openssl genpkey -algorithm ed25519 -out jwt.pem
echo "JWT_PRIVATE_KEY=$(openssl pkey -in jwt.pem -outform DER | tail -c 32 | xxd -p -c 64)"
echo "JWT_PUBLIC_KEY=$(openssl pkey -in jwt.pem -pubout -outform DER | tail -c 32 | xxd -p -c 64)"
rm jwt.pem
```

Compose stops with a message naming any of these values that is still empty.

Postgres is published on `127.0.0.1:${POSTGRES_HOST_PORT}` (5433 by default). Each service has its own database, named after it (`auth_service`, `user_service`, `inventory_service`, `product_service`, `category_service`, `payment_service`, `order_service`, `notification_service`, `cart_service`, `search_service`). Each `*-migrate` container creates its database if it doesn't exist, runs that service's migrations and exits, and then the service starts.

## Run one service outside Docker

Load `server/.env`, then give the service its own port and database. The hosts in `.env` are Docker names, so point the URLs you need at `127.0.0.1` and the published ports:

```shell
cd server
set -a; . ./.env; set +a

cd product-service
SERVER_PORT=$PRODUCT_SERVICE_PORT \
DATABASE_URL=postgres://$POSTGRES_USER:$POSTGRES_PASSWORD@127.0.0.1:$POSTGRES_HOST_PORT/product_service?sslmode=disable \
go run .                # first time: add "migrate" after "go run ." to create the tables
```

## Authentication: JSON Web Tokens

Every login, by password or Google, gets two tokens:

| Token | What it is | Lifetime (from `.env`) | Where it goes |
|---|---|---|---|
| Access token | a JWT signed by auth-service with `JWT_PRIVATE_KEY` (Ed25519, `alg: EdDSA`) | `JWT_ACCESS_TOKEN_EXPIRE_MINUTES` (15) | `access_token` cookie, sent to every service |
| Refresh token | a random string; auth-service stores only its SHA-256 hash | `JWT_REFRESH_TOKEN_EXPIRE_DAYS` (30) | `refresh_token` cookie, sent only to `/api/v1/auth` |

Both cookies are `HttpOnly`, so page scripts can't read them, and `SameSite=Lax`, so other websites can't make the browser send them with a form post. With `JWT_COOKIE_SECURE=true` they are also `Secure` (HTTPS only).

The access token's claims are `sub` (the user's id), `name`, `email`, `iss` (`JWT_ISSUER`), `iat`, `exp` and `jti`.

Every service checks the access token itself with `JWT_PUBLIC_KEY`, so it no longer calls auth-service on each request. It takes the token from the `Authorization: Bearer` header, or else from the `access_token` cookie. It refuses tokens that are expired, from another issuer, signed with another key, or use any algorithm other than EdDSA (including `none`). The public key can check signatures but can't make them, so only auth-service can create a login.

```
POST /api/v1/auth/register  {"name", "email", "password"}   → 201
POST /api/v1/auth/login     {"email", "password"}           → 200
POST /api/v1/auth/refresh   (refresh_token cookie, or {"refresh_token"})  → 200 new pair, or 401
POST /api/v1/auth/logout    (refresh_token cookie, or {"refresh_token"})  → 204, cookies deleted
GET  /api/v1/auth/me        → the logged-in user
```

Register, login and refresh set both cookies and also answer with:

```json
{"user": {...}, "access_token": "eyJ...", "token_type": "Bearer", "expires_in": 900,
 "refresh_token": "8e15...", "refresh_expires_in": 2592000}
```

A **browser frontend** can ignore the tokens in the reply: it calls the API with `credentials: "include"`, and when a request answers `401` it calls `POST /api/v1/auth/refresh` once and retries. The frontend's origin must be listed in `CORS_ALLOWED_ORIGINS`. **Mobile apps and other API clients** store the two tokens, send `Authorization: Bearer <access_token>`, and send `{"refresh_token": "..."}` to refresh and to log out.

Each refresh token works once: refreshing deletes it and issues a new one. Logging out deletes it. A user who logs out still has a working access token until it expires, at most `JWT_ACCESS_TOKEN_EXPIRE_MINUTES` later, because JWTs can't be revoked. Keep that setting short.

Anyone may read products and categories. Every other route needs an access token.

## Continue with Google

auth-service supports Google OAuth 2.0 sign-in, built on Laravel-Go's `auth/social` package (state and PKCE checks included). It sets the same login cookies (JWT access token and refresh token) as a password login.

```
GET :8000/api/v1/auth/google/redirect   → sends the browser to Google's account chooser
GET :8000/api/v1/auth/google/callback   ← Google sends the browser back here
```

What the callback does:

| Who is signing in | Result |
|---|---|
| Someone who has used Google here before | Found by their Google account ID (not by email, which can change) and logged in |
| A new email address | Account created with no password and the email marked verified; welcome notification sent |
| An existing email/password account | The Google account is linked to it. Because that email was never verified, its password and refresh tokens are removed first, so nobody who registered with someone else's email can keep using that password. From then on the account signs in with Google |
| A Google account whose email Google hasn't verified | Refused |

Accounts created with Google have no password, so `POST /auth/login` refuses them.

On success the browser goes back to `GOOGLE_LOGIN_FRONTEND_URL` with the login cookies set, and the frontend can call `GET /api/v1/auth/me`. The tokens are never put in the URL. On failure it goes back with `#error=access_denied|expired|unverified_email|login_failed`. With no frontend URL set, the callback answers with the same JSON as `POST /auth/login` instead.

**Setup**

1. In [Google Cloud console](https://console.cloud.google.com/apis/credentials), create an **OAuth client ID** of type **Web application**.
2. Under **Authorized redirect URIs**, add the value of `GOOGLE_REDIRECT_URI` from `.env` (`http://localhost:8000/api/v1/auth/google/callback` by default; use your real domain in production).
3. Put the client ID and secret in `.env` as `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`.
4. Set `AUTH_APP_KEY`, which encrypts the session cookie used during the login: `cd auth-service && go run . key:generate --show`.

With `GOOGLE_CLIENT_ID` empty, the Google routes answer 404.

**Tests:** `auth-service/tests/feature/google_login_test.go` covers every case above using the framework's fake Google. Run them with a Postgres the tests may create databases in:

```shell
cd auth-service
DATABASE_URL=postgres://postgres:postgres@127.0.0.1:5433/auth_service?sslmode=disable go test ./tests/...
```

## Buying something

```
POST :8007/api/v1/orders     {"items": [{"product_id": 1, "quantity": 2}], "shipping_address": "…"}
  order-service → product-service    GET  /api/v1/products/1                (price)
  order-service → inventory-service  POST /api/v1/internal/inventory/reserve
  → order saved as "pending", stock reserved

POST :8006/api/v1/payments   {"order_id": 1, "method": "card"}
  payment-service → order-service    GET  /api/v1/orders/1   (as the customer, so only their own order)
  payment-service → payment gateway  charge order.total
  payment-service → order-service    POST /api/v1/internal/orders/1/paid
  order-service   → inventory-service POST /api/v1/internal/inventory/commit
  → payment "paid", order "paid", stock taken out of inventory

POST :8007/api/v1/orders/1/cancel
  order-service → inventory-service  POST /api/v1/internal/inventory/release
  → order "cancelled", reserved stock freed
```

Clients never send prices or amounts. Order totals come from product-service, and payment amounts come from the order.

`/api/v1/internal/*` routes only accept requests that carry the shared `INTERNAL_API_KEY` in an `X-Internal-Key` header. With no key configured, they refuse every request.

## Cart

Every route needs a logged-in user, and each user sees only their own cart.

```
GET    /api/v1/cart                          the cart at today's prices
POST   /api/v1/cart/items                    {"product_id", "quantity"}: adds to what's there
PUT    /api/v1/cart/items/{product_id}       {"quantity"}
DELETE /api/v1/cart/items/{product_id}
DELETE /api/v1/cart                          empty it
POST   /api/v1/cart/checkout                 {"shipping_address"} → 201 with the order
```

```json
{"items": [{"product_id": 1, "name": "Trail Running Shoes", "quantity": 3,
            "unit_price": "89.90", "line_total": "269.70", "available": true}],
 "item_count": 3, "total": "269.70"}
```

- **Prices are never stored in the cart.** It is priced each time it's shown, from product-service, with one request for all its products (`GET /products?ids=...`), so it always shows today's price. A product that was deleted stays in the cart with `"available": false` and no price.
- **Checkout** sends the cart to order-service as the user, which prices the order and reserves the stock exactly as `POST /orders` does, then empties the cart. If order-service refuses the order (out of stock `409`, product gone `422`), its answer is passed on and the cart is kept. The cart's rows stay locked until the order is placed, so two checkouts at once can't place two orders.
- A cart holds at most 50 different products (the most one order takes) and 1000 of each.
- **Storage:** one `cart_items` table with a unique `(user_id, product_id)` index. That index reads a user's cart, and lets "add to cart" be a single `INSERT ... ON CONFLICT DO UPDATE` that adds to the quantity.

## Search

```
GET /api/v1/search?q=running shoes&category_id=1&min_price=10&max_price=100&sort=relevance&page=1
```

| Parameter | Meaning |
|---|---|
| `q` | words to find in the name or description (up to 200 characters) |
| `category_id`, `min_price`, `max_price` | filters |
| `sort` | `relevance` (the default: best matches first, or newest first without `q`), `price_asc`, `price_desc`, `newest` |

The answer is paginated like other lists, 15 products per page. Anyone may search.

search-service keeps **its own copy of the catalogue** in `search_service.products`, so searching never touches product-service's database:

- It uses Laravel-Go's `search` package with Postgres **full-text search** on name and description. Words are stemmed, so `run` finds "Running Shoes", and results are ranked with `ts_rank`. A **GIN index** on the same `to_tsvector(...)` expression the search runs keeps it fast; filters and sorts use B-tree indexes on `(category_id, price)`, `price` and `created_at`.
- **Keeping it in step:** after each product create, update or delete, product-service sends the change to search-service's internal routes (`PUT`/`DELETE /api/v1/internal/search/products/{id}`, with `X-Internal-Key`), in the background and with retries. A late, older update can't overwrite a newer one (rows only change when `updated_at` is not older).
- **Rebuilding it:** `docker compose run --rm search-service search:reindex` copies every product from product-service, 100 at a time, paging by id (`GET /products?after_id=&per_page=100`, which reads straight from the primary key, with no `OFFSET` or `COUNT`), then removes products product-service no longer has. Run it once when you first deploy search-service onto an existing catalogue, and after search-service has been down.

## Notifications

auth-, order- and payment-service tell notification-service when something happens. They send it after the response, so a slow or failed notification never fails the request.

| Event | Sent by | Type |
|---|---|---|
| Account registered | auth-service | `welcome` |
| Order placed | order-service | `order_placed` |
| Order cancelled | order-service | `order_cancelled` |
| Payment received | payment-service | `payment_received` |

notification-service saves each notification and emails it. With `MAIL_MAILER=log` (the default), it writes each email to its log instead of sending it. Users read their own notifications:

```
GET  :8008/api/v1/notifications              (?unread=true for unread only)
GET  :8008/api/v1/notifications/{id}
POST :8008/api/v1/notifications/{id}/read
```

## Database performance

### Indexes

Every index matches a query the code runs. Postgres does not index foreign keys on its own, so those are indexed explicitly.

| Table | Index | Serves |
|---|---|---|
| `users` | `email` unique; `(provider, provider_id)` unique | password login; Google login |
| `refresh_tokens` | `token_hash` unique; `(user_id, expires_at)` | refresh and logout; "log out everywhere", clean-up of expired tokens at login, deleting a user |
| `orders` | `(user_id, id)` | a user's order list: `WHERE user_id = ? ORDER BY id DESC LIMIT 15` |
| `order_items` | `order_id`; `product_id` | loading orders' items (`WHERE order_id IN (...)`), deleting an order |
| `payments` | `(user_id, id)`; `(order_id, status)`; `(user_id, idempotency_key)` unique | payment list; the "already paid?" check; idempotent retries |
| `notifications` | `(user_id, id)`; partial `(user_id, id) WHERE read_at IS NULL` | notification list; `?unread=true`, which reads only the small index of unread rows |
| `inventory_items` | `product_id` unique | reserving, releasing and committing stock |
| `products` | `sku` unique; `category_id` | creating products; products by category |
| `categories` | `slug` unique; `parent_id` | creating categories; sub-categories |
| `profiles` | `user_id` unique | a user's profile |
| `cart_items` | `(user_id, product_id)` unique | a user's cart; "add to cart" upsert |
| search `products` | GIN full-text on `(name, description)`; `(category_id, price)`; `price`; `created_at` | `GET /search` |

A list ordered by `id` uses an index on `(user_id, id)`, not on `user_id` alone. Postgres then reads the newest 15 rows straight from the index, already in order, instead of finding all of the user's rows and sorting them.

### No N+1 queries

The number of queries a request makes doesn't grow with the number of rows it handles:

| Request | How |
|---|---|
| List orders with their items | `With("items")`: one query for the orders and one `WHERE order_id IN (...)` for every order's items |
| Place an order | one `GET /products?ids=1,2,3` to product-service for every line's price, one multi-row `INSERT` for all items |
| Reserve, release or commit stock | one `SELECT ... WHERE product_id IN (...) FOR UPDATE` and one `UPDATE ... FROM (VALUES ...)` for all lines |

Placing a 10-line order used to run 43 queries and make 10 calls to product-service. It now runs 8 queries and makes one call, however many lines it has (measured with Postgres's statement log). With 200,000 orders, loading a page of orders' items fell from 169 ms to 2 ms once `order_items.order_id` was indexed.

Stock rows are locked in `product_id` order, so two orders that share products wait for each other instead of deadlocking.

### Tuning settings (`.env`)

| Setting | Default | What it does |
|---|---|---|
| `DB_MAX_CONNECTIONS` | `10` | most open connections in each service's pool |
| `POSTGRES_MAX_CONNECTIONS` | `120` | Postgres's limit; must exceed 10 × `DB_MAX_CONNECTIONS` plus a few for migrations |
| `POSTGRES_SLOW_QUERY_MS` | `200` | Postgres logs every statement slower than this (`-1` turns it off) |

To tune a slow query, find it with `docker compose logs postgres | grep duration`, then look at its plan:

```shell
docker compose exec postgres psql -U postgres -d order_service \
  -c "EXPLAIN ANALYZE select * from orders where user_id = 7 order by id desc limit 15"
```

`Seq Scan` on a large table, or a `Sort` above a scan, usually means a missing index.

## Known gaps

- **Service ports are still published.** docker-compose.yml publishes each service's own port (8001–8008) for debugging, so clients can skip the gateway. In production, publish only port 8000.
- **The rate limit is counted per gateway instance.** nginx keeps the counts in its own memory, so with several gateway instances each one counts separately.
- **HTTPS is not set up.** In production, add a `listen 443 ssl` block with your certificate, or put the gateway behind a load balancer that handles HTTPS, and set `JWT_COOKIE_SECURE=true`.
- **Logging out doesn't stop the access token.** It works until it expires (`JWT_ACCESS_TOKEN_EXPIRE_MINUTES`). Ending it sooner would need a list of revoked tokens that every service checks.
- **The login cookies rely on `SameSite=Lax` against cross-site request forgery.** That holds while the frontend and the API share a site (`shop.com` and `api.shop.com`, or `localhost` on different ports). If they are on different sites, the browser won't send the cookies at all; serve them under one domain rather than loosening `SameSite`.
- **Changing the JWT keys logs everyone out.** Access tokens signed with the old key stop working at once. Refresh tokens still work, so browsers get new access tokens on their next refresh.

- **Fake payments.** `FakeGateway` in `payment-service/services/gateway.go` approves every charge. To take real payments, implement the `Gateway` interface for a real provider.
- **Search can lag behind.** Product changes reach search-service in the background, a moment after they're saved. If search-service is down for longer than the retries, the change is lost until the next `search:reindex`. A queue would make delivery reliable.
- **No admin role.** Any logged-in user can create or change products, categories and stock.
- **Notifications can be lost.** They are sent in the background with no retries, so a notification is lost if notification-service is down at that moment. To make delivery reliable, send them through a queue instead.
- **No automatic recovery after a partial failure.** If a charge succeeds but order-service can't be reached to mark the order paid, the payment stays `paid`, the order stays `pending`, and the error is logged. You have to fix the order by hand.
