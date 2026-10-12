# Etapa 1: Compilación
FROM rust:latest as builder
WORKDIR /app
COPY . .
RUN cargo build --release

# Etapa 2: Imagen final ligera
FROM debian:bookworm-slim
WORKDIR /app
COPY --from=builder /app/target/release/api-rust .
EXPOSE 8000
CMD ["./api-rust"]