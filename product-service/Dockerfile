# ===========================
# 1. BUILD STAGE
# ===========================
FROM golang:1.24-bullseye AS builder



# Set workdir
WORKDIR /app

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy seluruh kode
COPY . .

#retry
COPY wait-for-it.sh /wait-for-it.sh
RUN chmod +x /wait-for-it.sh

# Build dengan flags production
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o app ./cmd/...

# ===========================
# 2. RUNTIME STAGE
# ===========================
FROM alpine:3.19 AS runner

# Buat non-root user
RUN adduser -D -g '' appuser

WORKDIR /app

# Copy binary dari stage builder
COPY --from=builder /app/app .

# Local run
COPY config.docker.yaml /app/config.docker.yaml

# Ganti permission
RUN chown -R appuser:appuser /app

# Pindah ke non-root user
USER appuser

EXPOSE 7002

# Gunakan entrypoint
ENTRYPOINT ["./app"]
