# Stage 1: Build Go server
FROM golang:1.24 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the server with security flags
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o gobound-server ./cmd/gobound-server

# Build WASM parser
RUN GOOS=js GOARCH=wasm go build -o playground/web/parser.wasm ./playground/wasm

# Stage 2: Runtime (needs Go for go/packages analysis)
FROM golang:1.24-alpine

# Security: create non-root user
RUN addgroup -g 1001 -S gobound && \
    adduser -u 1001 -S gobound -G gobound

WORKDIR /app

# Copy server binary
COPY --from=builder /app/gobound-server .

# Copy web assets
COPY --from=builder /app/playground/web ./playground/web

# Copy examples
COPY --from=builder /app/playground/examples ./playground/examples

# Copy Go WASM exec runtime
COPY --from=builder /usr/local/go/lib/wasm/wasm_exec.js ./playground/web/

# Security: set ownership to non-root user
RUN chown -R gobound:gobound /app

# Security: run as non-root user
USER gobound

EXPOSE 8080

# Security: set environment variables
ENV GOPROXY=off \
    GOFLAGS=-mod=readonly \
    GOTMPDIR=/tmp

CMD ["./gobound-server"]
