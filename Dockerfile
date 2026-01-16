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

# Stage 2: Minimal runtime with Go (needed for go/packages)
FROM golang:1.24-alpine AS runtime

# Security: create non-root user before removing tools
RUN addgroup -g 1001 -S gobound && \
    adduser -u 1001 -S gobound -G gobound && \
    # Create necessary directories
    mkdir -p /app /tmp && \
    chown -R gobound:gobound /app /tmp

# Security: remove unnecessary packages and tools
RUN apk --no-cache del apk-tools && \
    # Remove shells (keep sh minimally for Go internals if needed)
    rm -f /bin/ash /bin/bbsuid 2>/dev/null || true && \
    # Remove other unnecessary binaries
    rm -rf /usr/bin/wget /usr/bin/curl 2>/dev/null || true && \
    # Remove package manager completely
    rm -rf /var/cache/apk /etc/apk /lib/apk 2>/dev/null || true && \
    # Remove unnecessary docs and man pages
    rm -rf /usr/share/man /usr/share/doc 2>/dev/null || true

WORKDIR /app

# Copy only what we need
COPY --from=builder --chown=gobound:gobound /app/gobound-server .
COPY --from=builder --chown=gobound:gobound /app/playground/web ./playground/web
COPY --from=builder --chown=gobound:gobound /app/playground/examples ./playground/examples
COPY --from=builder /usr/local/go/lib/wasm/wasm_exec.js ./playground/web/

# Security: make binary read-only
RUN chmod 555 /app/gobound-server && \
    chown -R gobound:gobound /app

# Security: run as non-root user
USER gobound

EXPOSE 8080

# Security: set restrictive environment
ENV GOPROXY=off \
    GOFLAGS=-mod=readonly \
    GOTMPDIR=/tmp \
    GOCACHE=/tmp/go-cache \
    HOME=/tmp

CMD ["./gobound-server"]
