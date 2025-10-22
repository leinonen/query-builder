.PHONY: test test-unit test-integration test-integration-up test-integration-down test-all

# Run unit tests only
test: test-unit

# Run unit tests (non-integration)
# Integration tests are automatically skipped when INTEGRATION_TEST is not set
test-unit:
	go test -v ./...

# Start PostgreSQL container for integration tests
test-integration-up:
	docker compose up -d postgres-test
	@echo "Waiting for PostgreSQL to be ready..."
	@timeout 30 sh -c 'until docker compose exec -T postgres-test pg_isready -U testuser -d testdb > /dev/null 2>&1; do sleep 1; done' || (echo "PostgreSQL did not start in time" && exit 1)
	@echo "PostgreSQL is ready!"

# Stop PostgreSQL container
test-integration-down:
	docker compose down

# Run integration tests (requires PostgreSQL to be running)
test-integration:
	INTEGRATION_TEST=1 go test -v -run '^TestIntegration' ./...

# Run all tests (starts postgres, runs all tests, stops postgres)
test-all: test-integration-up
	@echo "Running unit tests..."
	@$(MAKE) test-unit
	@echo ""
	@echo "Running integration tests..."
	@$(MAKE) test-integration
	@$(MAKE) test-integration-down
