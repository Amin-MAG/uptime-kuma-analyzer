FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o uptime-analyzer .

FROM alpine:3.21

WORKDIR /app
COPY --from=builder /app/uptime-analyzer /usr/local/bin/uptime-analyzer

ENTRYPOINT ["uptime-analyzer"]
CMD ["summary"]
