# ---- Build stage ----
FROM golang:1.22-alpine AS builder

# git/gcc not needed; CGO disabled for a static binary
WORKDIR /app

COPY go.mod go.sum* ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd

# ---- Runtime stage ----
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 1000 appuser
WORKDIR /app

COPY --from=builder /app/server /app/server
COPY migrations ./migrations

USER appuser
EXPOSE 8080

ENTRYPOINT ["/app/server"]
