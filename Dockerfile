# Stage 1: Build binary
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod ./
# Jika nanti ada go.sum, uncomment baris di bawah:
# COPY go.sum ./
# RUN go mod download

COPY . .

# Build static binary tanpa CGO agar bisa jalan di scratch/alpine
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server .

# Stage 2: Minimal runtime image
FROM alpine:3.20

WORKDIR /app

# Ambil binary dari stage builder
COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]
