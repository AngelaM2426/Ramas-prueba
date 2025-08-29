# Build the service binary
build:
	go build -o bin/analytics-service ./cmd/server

# Run the service locally
run:
	go run ./cmd/server

# Run tests (unit tests by default)
test:
	go test ./...

# Run tests in verbose mode
test-v:
	go test -v ./...

# Run only the integration tests (requires database and the 'integration' tag)
test-integration:
	go test -v -tags=integration ./...

# Format code
fmt:
	go fmt ./...

# Tidy dependencies
tidy:
	go mod tidy