# Stage 1: Build the Go binary
FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o linepulse .

# Stage 2: Minimal runtime image
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/linepulse .

EXPOSE 2000

CMD ["./linepulse"]
