#imagen ligera de Go para compilar el binario --- aqui es compilacion
FROM golang:1.26-alpine AS builder 

#Se hace el directorio de trabajo
WORKDIR /app

#se copia los archivos dependencias y el cod fuente
COPY . .

# compilar el binario
RUN go build -o api_app main.go

# --- aqui es ejecucion
#usa imagen alpine para el contenedor pero una imagen ligera para que no pese mucho
FROM alpine:latest
WORKDIR /root/

# se copia el binario compilado desde la compilacion
COPY --from=builder /app/api_app .

#exponer el puesto 8080 donde la api escucha
EXPOSE 8080

##comando ejecutar la aplicacion
CMD ["./api_app"]