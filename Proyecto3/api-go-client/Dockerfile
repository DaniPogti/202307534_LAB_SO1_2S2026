# Etapa 1: Compilación
FROM golang:alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o go-client main.go

# Etapa 2: Imagen final ligera
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/go-client .
EXPOSE 8080
CMD ["./go-client"]