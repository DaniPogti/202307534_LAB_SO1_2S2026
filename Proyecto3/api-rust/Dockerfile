# Etapa 1: Compilación
FROM rust:latest as builder
RUN apt-get update && apt-get install -y protobuf-compiler
WORKDIR /app
COPY . .
RUN cargo build --release

# Etapa 2: Imagen final ligera
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /app/target/release/api-rust .
EXPOSE 8000
CMD ["./api-rust"]