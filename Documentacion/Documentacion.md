# UNIVERSIDAD DE SAN CARLOS DE GUATEMALA
## FACULTAD DE INGENIERÍA
## ESCUELA DE INGENIERÍA EN CIENCIAS Y SISTEMAS
## LABORATORIO DE SISTEMAS OPERATIVOS 1

---

**Nombre:** Daniel Alejandro Portillo Garcia
**Carnet:** 202307534
**Proyecto:** API REST Distribuidas y Contenedores

---

## Índice
1. Diagrama de Arquitectura
2. Configuración de Infraestructura
3. Configuración y Desarrollo de las APIs
4. Guía de Instalación y Despliegue
5. Reporte de Resultados y Pruebas Funcionales

---

## 1. Diagrama de Arquitectura

![alt text](image-20.png)

---

## 2. Configuración de Infraestructura

El proyecto se despliega sobre un entorno virtualizado utilizando **qemu-kvm** gestionado a través de `virt-manager` en un sistema operativo host Ubuntu. Se configuraron tres máquinas virtuales VMs con las siguientes especificaciones de red y entornos de ejecución de contenedores:

*   **VM1 (Containerd):** Dirección IP `192.168.122.9`. Aloja los contenedores de la API 1 y la API 2, gestionados mediante la herramienta `nerdctl` que proporciona compatibilidad de comandos estilo Docker sobre el runtime Containerd.
*   **VM2 (Podman):** Dirección IP `192.168.122.17`. Aloja el contenedor de la API 3 gestionado de forma nativa por Podman, operando sin un demonio en segundo plano (daemonless) para mayor seguridad.
*   **VM3 (Docker):** Dirección IP `192.168.122.55`. Actúa como el servidor de infraestructura, ejecutando el registro privado de imágenes **Zot** a través de Docker Engine.

---

## 3. Configuración y Desarrollo de las APIs

El desarrollo de los servicios web se realizó utilizando el lenguaje **Go**, empleando sus librerías estándar `net/http` y `encoding/json`.

### Endpoints y Lógica
Cada API expone un endpoint principal de estado y endpoints específicos de intercomunicación:
*   `GET /health`: Retorna un payload JSON validando el estado del servicio. Las variables incluyen `Status`, `Message`, `Timestamp`, el número de la `VM` donde se aloja y el `Carnet` (202307534).
*   `GET /api#/202307534/call-api#`: Realiza una petición GET hacia el endpoint `/health` de una API alojada en una máquina virtual externa y retorna el resultado de la conexión (`ConnectionResponse`). Las direcciones IP destino están en la lógica de inicialización del servidor `192.168.122.17:8080` y `192.168.122.55:8080`.

### Contenerización (Multi-stage Build)
Para optimizar el tamaño de las imágenes distribuidas, se implementó un Dockerfile de múltiples etapas (Multi-stage build):

1.  **Etapa de Compilación:** Se utilizó la imagen base `golang:1.26-alpine` como entorno de construcción temporal (`builder`). En esta etapa se copian los archivos del código fuente y dependencias, ejecutando `go build -o api_app main.go` para generar el binario compilado.
2.  **Etapa de Ejecución:** Se emplea la imagen ultra ligera `alpine:latest`. El binario generado se copia desde la etapa `builder` hacia esta nueva capa, exponiendo el puerto 8080 y definiendo el comando de ejecución (`CMD ["./api_app"]`).

---

## 4. Guía de Instalación y Despliegue

A continuación, se detalla el procedimiento para replicar la infraestructura desde la compilación de imágenes hasta la ejecución de los contenedores en los diferentes runtimes.

### Paso 1: Configuración del Registro Zot en VM3
Conexión por SSH a la VM3 (`ssh vm3@192.168.122.55`). Ejecutar el contenedor del registro en el puerto 5000:
```bash
docker run -d -p 5000:5000 --name zot-registry ghcr.io/project-zot/zot-linux-amd64:latest
```

### Paso 2: Subida de Imágenes desde el Host
Dado que Zot opera localmente mediante HTTP, es necesario configurar el host para confiar en dicho registro.
Editar o crear el archivo /etc/docker/daemon.json e incluir:

```bash
{
  "insecure-registries": ["192.168.122.55:5000"]
}
```
Reiniciar el demonio con sudo systemctl restart docker. Posteriormente, etiquetar y subir las imágenes previamente construidas
```bash
docker tag api1-202307534 192.168.122.55:5000/api1-202307534
docker tag api2-202307534 192.168.122.55:5000/api2-202307534
docker tag api3-202307534 192.168.122.55:5000/api3-202307534

docker push 192.168.122.55:5000/api1-202307534
docker push 192.168.122.55:5000/api2-202307534
docker push 192.168.122.55:5000/api3-202307534
```
![alt text](image.png)

### Paso 3: Despliegue de API 1 y API 2 en VM1
Conexión por SSH a la VM1 (ssh vm1@192.168.122.9). Tras instalar y habilitar nerdctl y sus plugins de red CNI, se procede a descargar las imágenes saltando la validación estricta de registro:

```bash
sudo nerdctl --insecure-registry pull 192.168.122.55:5000/api1-202307534
sudo nerdctl --insecure-registry pull 192.168.122.55:5000/api2-202307534
```
![alt text](image-1.png)
![alt text](image-2.png)

Ejecución de los contenedores mapeando los puertos correspondientes para evitar colisiones

```bash
sudo nerdctl run -d -p 8081:8080 --name api1 192.168.122.55:5000/api1-202307534
sudo nerdctl run -d -p 8082:8080 --name api2 192.168.122.55:5000/api2-202307534
```
![alt text](image-4.png)
![alt text](image-5.png)
![alt text](image-6.png)

### Paso 4: Despliegue de API 3 en VM2 (Podman)
Conexión por SSH a la VM2 (ssh vm2@192.168.122.17). Se procede a descargar la imagen desactivando la verificación TLS obligatoria de Podman
```bash
podman pull --tls-verify=false 192.168.122.55:5000/api3-202307534
```
Ejecución directa en el puerto 8080 ya que esta VM es exclusiva para la API 3

```bash
podman run -d -p 8080:8080 --tls-verify=false --name api3 192.168.122.55:5000/api3-202307534
```

![alt text](image-8.png)

## Reporte de Resultados y Pruebas Funcionales

Para validar que la arquitectura distribuida funciona y los contenedores son capaces de comunicarse a través de los Runtimes y la red virtual de KVM, se ejecutan las siguientes pruebas desde la terminal del Host hacia las IP asignadas.

![alt text](image-9.png)
![alt text](image-10.png)

### Comunicación de la API 1 (VM1) hacia la API 2 (VM1) y API 3 (VM2)
```bash
curl http://192.168.122.9:8081/api1/202307534/call-api2
curl http://192.168.122.9:8081/api1/202307534/call-api3
```
![alt text](image-13.png)

### Comunicación de la API 2 (VM1) hacia la API 1 (VM1) y API 3 (VM2)
```bash
curl http://192.168.122.9:8082/api2/202307534/call-api1
curl http://192.168.122.9:8082/api2/202307534/call-api3
```
![alt text](image-14.png)

### Comunicación de la API 3 (VM2) hacia la API 1 (VM1) y API 2 (VM1)
```bash
curl http://192.168.122.17:8080/api3/202307534/call-api1
curl http://192.168.122.17:8080/api3/202307534/call-api2
```
![alt text](image-15.png)

## Capturas ejecucion maquians virtuales

![alt text](image-16.png)
![alt text](image-17.png)
![alt text](image-19.png)
![alt text](image-18.png)