# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build arguments for version info
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown

# Build the application with version info
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo \
    -ldflags "-X github.com/kimimarokaguya/lightkid-api/src/internal/version.Version=${VERSION} \
    -X github.com/kimimarokaguya/lightkid-api/src/internal/version.Commit=${COMMIT} \
    -X github.com/kimimarokaguya/lightkid-api/src/internal/version.BuildTime=${BUILD_TIME}" \
    -o main ./src/cmd/api/main.go

# Development stage
FROM builder AS dev
WORKDIR /app
RUN apk add --no-cache curl
RUN curl -sSfL https://raw.githubusercontent.com/air-verse/air/master/install.sh | sh -s -- -b $(go env GOPATH)/bin
CMD ["air"]

# Final stage
FROM alpine:latest

WORKDIR /app

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/main .
COPY --from=builder /app/migrations ./migrations

# Expose port
EXPOSE 8080

# Run the application
CMD ["./main"]
