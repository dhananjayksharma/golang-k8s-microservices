# Order Service with PostgreSQL

The API stores orders in PostgreSQL `order_db` using UUID order IDs, idempotency keys, paise-based monetary values, and optimistic versioning.

## Start dependencies

```bash
cd deploy/local
docker compose up -d postgres rabbitmq
cd ../..
```

## Configure

```bash
export ORDER_PORT=8081
export DATABASE_URL='postgres://order_user:order_any@localhost:5432/order_db?sslmode=disable'
```

## Reset an incompatible local schema

The fixed migration uses the UUID production schema. If an older/simple migration has already been applied locally, reset the development volume:

```bash
cd deploy/local
docker compose down -v
docker compose up -d postgres rabbitmq
cd ../..
```

This deletes local development data.

## Run migrations

```bash
migrate -path migrations -database "$DATABASE_URL" up
migrate -path migrations -database "$DATABASE_URL" version
```

Rollback one migration:

```bash
migrate -path migrations -database "$DATABASE_URL" down 1
```

## Start the API

```bash
go mod tidy
go run .
```

Readiness:

```bash
curl -i http://localhost:8081/health/ready
```

## Create an order

All monetary values are in paise. The service calculates `subtotal`, `total_amount`, defaults `currency/status/version`, and generates `request_hash`.

```bash
curl -X POST http://localhost:8081/orders/ \
  -H 'Content-Type: application/json' \
  -d '{
    "customer_id": "22222222-2222-4222-8222-222222222222",
    "idempotency_key": "mouse-order-0011",
    "sku": "MOUSE-001",
    "quantity": 5,
    "unit_price": 2225,
    "currency": "INR",
    "tax_amount": 225,
    "shipping_amount": 750
  }'
```

## API endpoints

- `POST /orders`
- `GET /orders`
- `GET /orders/:id`
- `GET /orders/:id/status` (`verifyOrderStatus`)
- `GET /orders/idempotency/:idempotencyKey` (`verifyIdempotencyKey`)
- `PUT /orders/:id`
- `DELETE /orders/:id`
- `GET /health/live`
- `GET /health/ready`

## Tests

```bash
go test ./service -v
go test ./... -cover
```

Coverage report:

```bash
go test ./... -coverpkg=./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

## Inventory integration
See `docs/SERVICE_COMMUNICATION.md`. Order Service keeps `database/sql` and does not use GORM.

## Unified response contract

All JSON endpoints use the OpenAPI contract in `internal/openapi/openapi.yaml`.

```json
{
  "kind": "standard",
  "data": {},
  "meta": {"request_id": "..."}
}
```

Errors use `kind=error` with `error.code` and `error.message`. Load tests have been updated to read order fields from `data`.


## Verification endpoints

Verify the current status for an order:

```bash
curl -s http://localhost:8081/orders/11111111-1111-4111-8111-111111111111/status
```

Example response:

```json
{
  "kind": "standard",
  "data": {
    "order_id": "11111111-1111-4111-8111-111111111111",
    "status": "PENDING"
  },
  "meta": {
    "request_id": "..."
  }
}
```

Verify whether an idempotency key has already been used:

```bash
curl -s http://localhost:8081/orders/idempotency/mouse-order-0011
```

When the key exists:

```json
{
  "kind": "standard",
  "data": {
    "idempotency_key": "mouse-order-0011",
    "exists": true,
    "order_id": "11111111-1111-4111-8111-111111111111",
    "status": "PENDING"
  },
  "meta": {
    "request_id": "..."
  }
}
```

An unused key returns HTTP 200 with `exists: false`; this keeps the verification endpoint easy to use without treating an unused key as an API error.

## OpenAPI / Swagger

Validate and regenerate models after contract changes:

```bash
go generate ./internal/openapi
```

Run Swagger UI from the service directory:

```bash
docker run --rm \
  --name order-swagger-ui-v1 \
  -p 8088:8080 \
  -e SWAGGER_JSON=/spec/openapi.yaml \
  -v "$PWD/order-service/cmd/api/openapi.yaml:/spec/openapi.yaml:ro" \
  docker.swagger.io/swaggerapi/swagger-ui

```

Open `http://localhost:8088`.
