# E-commerce Backend Microservices (Go)

An e-commerce backend built with Go on the [Laravel-Go](https://go.laravel.com) framework. Ten independent microservices sit behind an nginx API gateway, and each one has its own PostgreSQL database. It covers accounts with JWT and Google login, a product catalogue with full-text search, a shopping cart, orders, payments, stock and email notifications.

```mermaid
flowchart LR
    client([Web / mobile client]) --> gw[nginx API gateway<br/>:8000]
    gw --> auth[auth-service]
    gw --> user[user-service]
    gw --> product[product-service]
    gw --> category[category-service]
    gw --> inventory[inventory-service]
    gw --> cart[cart-service]
    gw --> order[order-service]
    gw --> payment[payment-service]
    gw --> notification[notification-service]
    gw --> search[search-service]

    cart -- prices --> product
    cart -- checkout --> order
    order -- prices --> product
    order -- reserve / commit stock --> inventory
    payment -- mark paid --> order
    product -- sync changes --> search
    auth & order & payment -- events --> notification
```

## Features

- **API gateway (nginx):** a single entry point that routes requests to services, limits requests per IP, adds request IDs, returns JSON errors and blocks internal routes from outside.
- **Authentication:**
  - Short-lived JWT access tokens signed with Ed25519, plus refresh tokens that work once each.
  - Tokens are sent in HttpOnly cookies for browsers, or as `Authorization: Bearer` for mobile and API clients.
  - Every service checks tokens itself, without calling auth-service.
- **Continue with Google:** OAuth 2.0 sign-up and login, with PKCE and state checks.
- **Catalogue:** products and categories. Inventory reserves stock while an order waits for payment and commits it once the order is paid.
- **Cart and checkout:** carts are priced live from the catalogue. Checkout places an order and reserves its stock in one step, and the same cart can't be checked out twice.
- **Orders and payments:** order totals are always calculated on the server. Payments are idempotent: retrying the same request never charges twice.
- **Search:** PostgreSQL full-text search, with stemming and ranking, filters and sorting. It searches search-service's own copy of the catalogue, which product-service keeps up to date.
- **Notifications:** emails for sign-up, orders and payments, sent in the background.
- **Database performance:**
  - every query has a matching index, including the foreign keys;
  - there are no N+1 queries: a 10-line order runs 8 SQL queries instead of 43;
  - connection pools are sized for the shared server, and Postgres logs slow queries.

## Services

| Service | Port | Responsibility | Database |
|---|---|---|---|
| gateway | 8000 | nginx API gateway, the only public entry point | — |
| auth-service | 8001 | accounts, passwords, Google login, JWTs | `auth_service` |
| user-service | 8002 | user profiles | `user_service` |
| inventory-service | 8003 | stock per product | `inventory_service` |
| product-service | 8004 | products and prices | `product_service` |
| category-service | 8005 | categories | `category_service` |
| payment-service | 8006 | payments | `payment_service` |
| order-service | 8007 | orders and order items | `order_service` |
| notification-service | 8008 | email notifications | `notification_service` |
| cart-service | 8009 | shopping carts and checkout | `cart_service` |
| search-service | 8010 | product search | `search_service` |

Services talk to each other over REST. Calls between services go to `/api/v1/internal/*` routes, which require a shared `X-Internal-Key` header, and the gateway blocks those routes from outside.

## Tech stack

Go · Laravel-Go · PostgreSQL 17 · nginx · Docker Compose · JWT (EdDSA / Ed25519) · Google OAuth 2.0

## Getting started

**Requirements:** Docker with Docker Compose, and `openssl` (for generating secrets).

```shell
git clone https://github.com/Amir3356/Ecommerce-backend-microservices-go.git
cd Ecommerce-backend-microservices-go/server
cp .env.example .env
```

Fill in the secrets in `server/.env`:

```shell
# INTERNAL_API_KEY: the shared key for service-to-service calls
openssl rand -hex 32

# AUTH_APP_KEY: encrypts the session cookie during Google login
echo "base64:$(openssl rand -base64 32)"

# JWT_PRIVATE_KEY and JWT_PUBLIC_KEY: the Ed25519 key pair for login tokens
openssl genpkey -algorithm ed25519 -out jwt.pem
echo "JWT_PRIVATE_KEY=$(openssl pkey -in jwt.pem -outform DER | tail -c 32 | xxd -p -c 64)"
echo "JWT_PUBLIC_KEY=$(openssl pkey -in jwt.pem -pubout -outform DER | tail -c 32 | xxd -p -c 64)"
rm jwt.pem
```

Then start everything:

```shell
docker compose up --build
```

Each service creates its database and runs its migrations on first start. The API is then at `http://localhost:8000/api/v1`, and `GET http://localhost:8000/up` reports whether the gateway is up.

If products already exist when you first deploy search-service, copy them into its index once:

```shell
docker compose run --rm search-service search:reindex
```

Google login is optional: set `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET` to turn it on (see the [server guide](server/README.md#continue-with-google)).

## Quick tour of the API

```shell
API=http://localhost:8000/api/v1

# Register: returns the user plus access and refresh tokens (and sets them as cookies)
curl -X POST $API/auth/register -H 'Content-Type: application/json' \
  -d '{"name":"Ann","email":"ann@example.com","password":"secret123"}'

TOKEN=<access_token from the reply>

# Search the catalogue (no login needed)
curl "$API/search?q=running+shoes&max_price=100&sort=price_asc"

# Add to cart, view it, check out
curl -X POST $API/cart/items -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"product_id":1,"quantity":2}'
curl $API/cart -H "Authorization: Bearer $TOKEN"
curl -X POST $API/cart/checkout -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"shipping_address":"1 Main St"}'

# Pay for the order
curl -X POST $API/payments -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"order_id":1,"method":"card"}'
```

| Area | Endpoints |
|---|---|
| Auth | `POST /auth/register`, `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout`, `GET /auth/me`, `GET /auth/google/redirect` |
| Catalogue | `GET/POST /products`, `GET/PUT/DELETE /products/{id}`, `GET/POST /categories`, `GET/POST /inventory` |
| Search | `GET /search?q=&category_id=&min_price=&max_price=&sort=&page=` |
| Cart | `GET/DELETE /cart`, `POST /cart/items`, `PUT/DELETE /cart/items/{product_id}`, `POST /cart/checkout` |
| Orders | `GET/POST /orders`, `GET/PATCH /orders/{id}`, `POST /orders/{id}/cancel` |
| Payments | `GET/POST /payments`, `GET /payments/{id}` |
| Profile and notifications | `/profiles`, `GET /notifications`, `POST /notifications/{id}/read` |

## Project structure

```
server/
├── .env.example            every setting for every service, in one file
├── docker-compose.yml
├── gateway/                nginx API gateway
│   ├── config/             nginx.conf, upstreams.conf, routes.conf
│   ├── Dockerfile
│   └── .dockerignore
└── <name>-service/         one folder per service, each an independent Go module
    ├── bootstrap/          wiring: routes, database, migrations, services
    ├── routes/             URLs
    ├── middleware/         JWT check, internal-key check
    ├── controller/         request handlers and validation
    ├── services/           business logic and clients for other services
    ├── repository/         all database queries
    ├── models/             one struct per table
    ├── migrations/         schema changes and indexes
    ├── utils/              small helpers
    ├── Dockerfile
    └── .dockerignore
```

## Configuration

All configuration is in one file, `server/.env`, with every value documented in `server/.env.example`. Services have no `.env` files of their own, and no port, URL or secret is hard-coded. To move a service to another port, change its `<NAME>_SERVICE_PORT`.

## Documentation

The [server guide](server/README.md) covers the details:
- how the gateway routes requests;
- every setting;
- how login, refresh and Google sign-in work;
- the buying flow between services;
- the cart and search;
- the database indexes and query tuning;
- known limitations.

## Known limitations

- **Payments are fake.** `FakeGateway` approves every charge. To take real payments, implement the `Gateway` interface for a provider such as Stripe.
- **There's no admin role.** Any logged-in user can manage products, categories and stock.
- **Notifications and search updates can be lost.** They're sent in the background without a queue, so one is lost if the receiving service is down. For search, `search:reindex` repairs the index.
- **HTTPS is not set up in the gateway.** Terminate TLS in front of it and set `JWT_COOKIE_SECURE=true`.
