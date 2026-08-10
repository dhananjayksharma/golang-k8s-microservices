.PHONY: openapi-generate openapi-lint openapi-lint-public openapi-lint-internal openapi-check

# Generate Go models only from the internal OpenAPI contract.
openapi-generate:
	go generate ./internal/openapi

# Validate both contracts.
openapi-lint: openapi-lint-public openapi-lint-internal

openapi-lint-public:
	npx @redocly/cli@latest lint cmd/api/openapi.yaml

openapi-lint-internal:
	npx @redocly/cli@latest lint internal/openapi/openapi.yaml

# Ensure generated internal models are committed and up to date.
openapi-check:
	$(MAKE) openapi-generate
	git diff --exit-code -- internal/openapi
