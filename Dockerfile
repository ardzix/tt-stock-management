# Build stage
# Using latest to get Go 1.24+ support, with auto toolchain for go1.25.4
FROM golang:latest-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata curl

WORKDIR /app

# Set GOTOOLCHAIN to auto to allow automatic toolchain download
# This will download go1.25.4 if the base image doesn't have it
ENV GOTOOLCHAIN=auto

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies (Go will automatically download required toolchain if needed)
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /app/stock-management ./main.go

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/stock-management .

# Copy .env file (will be overridden during deployment)
COPY --from=builder /app/.env.example .env 2>/dev/null || touch .env

# Expose port
EXPOSE 9000

# Run the application
CMD ["./stock-management", "start"]

