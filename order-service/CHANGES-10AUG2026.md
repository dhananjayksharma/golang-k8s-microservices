# Order verification endpoint extension

Added two explicit verification endpoints without URL-based dispatch:

- `GET /orders/{id}/status` — OpenAPI operationId `verifyOrderStatus`
- `GET /orders/idempotency/{idempotencyKey}` — OpenAPI operationId `verifyIdempotencyKey`

Implementation follows the existing controller -> service -> repository structure and reuses the centralized `api.Success`, `api.Failure`, and `api.ServiceError` response writers.

## Behavior

### verifyOrderStatus

Returns the current persisted order status. Missing orders return the existing `ORDER_NOT_FOUND` error contract.

### verifyIdempotencyKey

Returns `exists=true` together with the owning order ID and status when a key has been used. An unused key returns HTTP 200 with `exists=false`.

## Additional fixes

- Added SKU validation because SKU is required for inventory integration.
- Fixed the PostgreSQL UPDATE `RETURNING` column list to include `sku`, matching `scanOrder`.
- Expanded `internal/openapi/openapi.yaml` from schemas-only documentation to the current HTTP paths and the two new verification operations.
- OpenAPI version bumped to `1.1.0`.
- Added service tests for both verification operations.


## Verification response writer refactor

- `VerifyOrderStatus` and `VerifyIdempotencyKey` now share one controller response writer: `writeVerifyResponse`.
- The writer centralizes success vs service-error handling for both verification endpoints.
- The OpenAPI source contract and `oapi-codegen` config now live in `internal/openapi/` as the single source of truth.
- Updated `go:generate`, contract validation, Makefile linting, and Swagger documentation paths accordingly.

## v4: dual OpenAPI contracts

The service now intentionally keeps two OpenAPI contracts with different responsibilities:

- `cmd/api/openapi.yaml` — public HTTP/Swagger contract. Contains all REST paths, status codes, request schemas, response schemas, and verification operations.
- `internal/openapi/openapi.yaml` — internal model-generation contract. Contains shared request/response/error/verification schemas and is the only source used by `oapi-codegen`.

`go generate ./internal/openapi` therefore cannot accidentally regenerate code from the public Swagger contract. `make openapi-lint` validates both files.

### Testing:
 - http://localhost:8081/orders/01be49c7-3b77-4b72-b9b4-ce5ffaabc948/status
 - http://localhost:8081/idempotency/mouse-order-0011