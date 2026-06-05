# Build Stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy dependency manifests
COPY go.mod go.sum ./
RUN go mod download

# Copy application source
COPY . .

# Compile optimized static binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /producer cmd/producer/main.go

# Execution Stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /

# Copy built binary from builder
COPY --from=builder /producer /producer

EXPOSE 8080

ENTRYPOINT ["/producer"]
