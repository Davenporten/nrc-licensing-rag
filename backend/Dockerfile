# ---- Build stage ----
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Cache dependencies
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/server ./cmd/server

# ---- Runtime stage ----
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/bin/server /app/server
COPY --from=builder /app/data/training /app/data/training

# Data directories (runtime writes — in prod these are unused with Postgres storage)
RUN mkdir -p /app/data/results /app/data/jobs /app/data/strength_results /app/data/holistic_results

EXPOSE 8080

ENTRYPOINT ["/app/server"]
