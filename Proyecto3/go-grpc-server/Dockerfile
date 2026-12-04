# Etapa 1: Compilación
FROM golang:alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o go-grpc-server main.go

# Etapa 2: Imagen final ligera
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/go-grpc-server .
EXPOSE 50051
CMD ["./go-grpc-server"]

