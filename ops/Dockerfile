#FROM golang:1.24.0-alpine

#WORKDIR /app

#COPY . .
#RUN go mod download
#RUN go install github.com/air-verse/air@latest
#RUN go install
#RUN go build

#CMD StockManagementServer start



# Build stage
# Using alpine tag (latest) with auto toolchain to download go1.25.4 if needed
FROM golang:alpine AS builder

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

# Copy source code (including docs folder)
COPY . .

# Install swag CLI and generate Swagger docs
# Always regenerate to ensure docs are up-to-date and static assets are included
RUN go install github.com/swaggo/swag/cmd/swag@latest && \
    export PATH="${PATH}:$(go env GOPATH)/bin" && \
    swag init -g main.go --output docs || \
    echo "Warning: Swagger docs generation failed"

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /app/stock-management ./main.go
RUN ls -l /app


# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/
# Copy the binary from builder
COPY --from=builder /app/stock-management .
RUN ls -l /root

# Create .env file (will be overridden during deployment with actual .env file)
# Using RUN instead of COPY to handle optional file


# Run the application
#CMD /bin/sh -c "StockManagementServer db migrate && StockManagementServer start"
CMD go run main.go db migrate
CMD go run main.go db seed
CMD ["./stock-management", "start"]
