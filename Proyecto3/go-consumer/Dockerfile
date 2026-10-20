FROM golang:1.22-bookworm AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN go build -o go-consumer

FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /app/go-consumer .
CMD ["./go-consumer"]