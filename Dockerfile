# Stage 1: Build Go server
FROM golang:1.24 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the server
RUN CGO_ENABLED=0 GOOS=linux go build -o gobound-server ./cmd/gobound-server

# Build WASM parser
RUN GOOS=js GOARCH=wasm go build -o playground/web/parser.wasm ./playground/wasm

# Stage 2: Runtime (needs Go for go/packages analysis)
FROM golang:1.24-alpine

WORKDIR /app

# Copy server binary
COPY --from=builder /app/gobound-server .

# Copy web assets
COPY --from=builder /app/playground/web ./playground/web

# Copy examples
COPY --from=builder /app/playground/examples ./playground/examples

# Copy Go WASM exec runtime
COPY --from=builder /usr/local/go/lib/wasm/wasm_exec.js ./playground/web/

EXPOSE 8080

CMD ["./gobound-server"]
