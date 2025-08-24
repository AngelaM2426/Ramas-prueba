# Build stage
FROM golang:1.24 AS builder

# Set working dir before copying
WORKDIR /app

# Copy the entire monorepo (from root)
COPY . .

# Move into the service directory
WORKDIR /app

RUN make tidy && make build-service name=admin-service

# ----------------------------------------------

# Final stage
FROM gcr.io/distroless/base-debian12

WORKDIR /app
COPY --from=builder /app/services/admin-service/bin/main .
COPY --from=builder /app/services/admin-service/.env .

CMD ["./main"]
