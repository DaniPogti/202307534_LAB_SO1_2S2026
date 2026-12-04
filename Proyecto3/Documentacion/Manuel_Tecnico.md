# Manual Técnico y Guía de Instalación - Proyecto 3: M.U.M.N.K8s
**Nombre:** Daniel Alejandro Portillo Garcia  
**Carnet:** 202307534  
**País Asignado (Terminación de carné 4):** China (`CHN`)

---

## 1. Objetivos
* **Objetivo General:** Implementar una arquitectura de sistema distribuido y escalable en Google Cloud Platform (GCP) que procese reportes de datos militares en tiempo real utilizando GKE, Rust, Go, RabbitMQ, Valkey y Grafana.
* **Objetivos Específicos:**
  1. Configurar y desplegar un Operator basado en Helm (Operator SDK) para administrar el ciclo de vida de Valkey y Grafana mediante Custom Resources (`ValkeyInstance` y `GrafanaInstance`).
  2. Garantizar la comunicación asíncrona y la tolerancia a fallos utilizando RabbitMQ como broker de mensajería y consumidores en Go.
  3. Implementar Autoescalado Horizontal (HPA) en la API REST de Rust (1 a 3 réplicas con CPU > 30%) para soportar alta carga de peticiones.
  4. Aplicar políticas de seguridad a nivel de kernel utilizando Falco e implementar un flujo alternativo de comunicación mediante el sidecar de Dapr.

---

## 2. Arquitectura General y Flujo Completo de Datos
El sistema **M.U.M.N.K8s** se basa en una arquitectura de microservicios contenerizados y orquestados en **Google Kubernetes Engine (GKE)** sobre instancias N1, consumiendo imágenes desde **Zot Container Registry** desplegado en una VM externa en GCP. El flujo de datos sigue estrictamente esta tubería:

1. **Generación de Tráfico (`Locust`):** Locust simula envíos masivos de reportes militares en formato JSON aleatorio (`country`, `warplanes_in_air` [0-50], `warships_in_water` [0-30], `timestamp`) hacia la ruta pública `/grpc-202307534`.
2. **Ingreso (`Kubernetes Gateway API`):** El tráfico ingresa a través de un recurso `Gateway` (`gke-l7-gxlb`) y un `HTTPRoute` que expone `/grpc-202307534` y `/dapr-202307534`, enrutando las peticiones HTTP hacia `rust-api-service:80`.
3. **Recepción y Autoescalado (`API REST en Rust` - `rust-api-deployment`):** Un microservicio en Rust (`Actix-Web`) recibe la petición HTTP REST JSON, valida la carga y mediante un `HorizontalPodAutoscaler` (HPA) escala dinámicamente de **1 a 3 réplicas** cuando el uso de CPU supera el **30%**. Luego reenvía la petición al primer Deployment de Go (`go-client-service:80`).
4. **Traducción y Concurrencia (`Go Deployment 1: API REST & gRPC Client` - `go-client-deployment`):** Recibe el reporte desde Rust y, utilizando goroutines concurrentes y canales sincronizados con semáforo, actúa como **Cliente gRPC** invocando el método `SendReport` hacia el servidor gRPC (`go-grpc-server-service:50051`).
5. **Publicación a Cola (`Go Deployment 2: gRPC Server & RabbitMQ Writer` - `go-grpc-server-deployment`):** Actúa como **Servidor gRPC**, recibe el mensaje `WarReport` en formato Protocol Buffers y publica el evento de forma asíncrona en la cola `war_reports` de **RabbitMQ**.
6. **Consumo y Procesamiento (`Go Consumer` - `go-consumer-deployment`):** Se suscribe a la cola `war_reports` de RabbitMQ, procesa cada reporte militar en tiempo real y actualiza en **Valkey** las métricas agregadas (máximos, mínimos, modas, top 5 países, contador de reportes de `CHN` y serie temporal `stream:CHN`).
7. **Almacenamiento y Visualización (`Operator SDK - Valkey & Grafana`):** Un Operator basado en Helm reconcilia declarativamente las instancias `ValkeyInstance` (con persistencia mediante `PersistentVolumeClaim`) y `GrafanaInstance` (con aprovisionamiento de datasource y dashboard de las 11 visualizaciones requeridas para `CHN`).

![alt text](image-18.png)

---

## 3. Zot Container Registry, Imágenes Docker y OCI Artifact
Para aislar el almacenamiento de imágenes del clúster de GKE, se desplegó **Zot** en una máquina virtual externa en GCP (IP: `35.223.59.95`) con soporte **HTTPS (TLS)** en el puerto `443`.

### 3.1 Configuración y Ejecución de Zot
```bash
sudo nohup ./zot serve config.json > zot.log 2>&1 &
```

![alt text](image-19.png)
![alt text](image-20.png)

### 3.2 Publicación y Descarga de Archivo de Entrada como OCI Artifact
De acuerdo con el requerimiento de **OCI Artifact**, se utiliza el archivo de configuración de entrada [`init-config.json`](../init-config.json):
```json
{"proyecto": 3, "carnet": 202307534, "curso": "SOPES1"}
```
Este archivo se publica hacia el registro Zot y se descarga utilizando la herramienta estándar **ORAS (OCI Registry As Storage)**:
```bash
# Publicación del archivo init-config.json como OCI Artifact en Zot
oras push --insecure 35.223.59.95:443/config-proyecto3:v1 \
  init-config.json:application/vnd.oci.image.layer.v1.tar

# Descarga y verificación del OCI Artifact desde Zot
oras pull --insecure 35.223.59.95:443/config-proyecto3:v1
cat init-config.json
```

---

## 4. Configuración de Kubernetes Gateway API
En sustitución de un Ingress Controller tradicional, se implementó **Kubernetes Gateway API** (`gateway.networking.k8s.io/v1beta1`) utilizando la clase `gke-l7-gxlb` de Google Cloud:
* **Recurso `Gateway` (`external-gateway`):** Aprovisiona el balanceador de carga HTTP en el puerto 80.
* **Recurso `HTTPRoute` (`traffic-route`):** Enruta los prefijos `/grpc-202307534` y `/dapr-202307534` directamente hacia `rust-api-service` en el puerto `80`.

```bash
kubectl get gateway external-gateway
```
![alt text](image-21.png)

---

## 5. Comunicación REST y gRPC
El sistema emplea un modelo híbrido de comunicación:
* **Comunicación Externa e Inicial (HTTP REST JSON):** Locust envía peticiones `POST /grpc-202307534` al Gateway API, el cual las entrega a la **API REST en Rust** (`api-rust`). Rust valida el JSON y lo transmite por HTTP interno a `go-client-service`.
* **Comunicación Interna de Alto Rendimiento (gRPC / Protocol Buffers):** Entre `go-client-deployment` (Deployment 1: gRPC Client) y `go-grpc-server-deployment` (Deployment 2: gRPC Server / RabbitMQ Writer) se utiliza **gRPC sobre HTTP/2** con el contrato `report.proto` (`service ReportService { rpc SendReport (WarReport) returns (Reply); }`).

---

## 6. Message Broker (RabbitMQ) y Consumidor en Go
**RabbitMQ** (`rabbitmq-service:5672`) actúa como el broker principal de mensajería para desacoplar la ingesta del almacenamiento:
* **Productor (Go Deployment 2 - `go-grpc-server`):** Recibe las llamadas gRPC y publica los mensajes JSON en la cola `war_reports`.
* **Consumidor (`go-consumer`):** Lee asíncronamente de `war_reports`, calcula en tiempo real los valores máximos, mínimos, modas (mediante tablas de frecuencia `ZINCRBY`), top 5 de países para aviones y barcos, total de reportes de `CHN` y alimenta el stream de serie temporal `stream:CHN` en Valkey.

```bash
kubectl logs -f deployment/go-consumer-deployment
```
![alt text](image-22.png)

---

## 7. Diseño y Funcionamiento del Operator (Operator SDK - Helm)
Se construyó un Operator de Kubernetes utilizando **Operator SDK (`--plugins=helm`)** que encapsula y reconcilia dos Custom Resource Definitions (CRDs) independientes dentro del clúster de GKE:

### 7.1 Operator para Valkey (`ValkeyInstance` - `db.my.domain/v1alpha1`)
* Encapsula el Helm chart en `helm-charts/valkeyinstance`.
* Administra declarativamente el `Deployment` (`valkey-deployment` con soporte de escalado mediante `.Values.replicaCount`), el `Service` (`valkey-service:6379`) y el `PersistentVolumeClaim` (`valkey-pvc` de `1Gi` montado en `/data`) para garantizar la persistencia de datos ante reinicios de pods.

### 7.2 Operator para Grafana (`GrafanaInstance` - `monitoring.my.domain/v1alpha1`)
* Encapsula el Helm chart en `helm-charts/grafanainstance`.
* Administra el `Deployment` (`grafana-deployment`), el `Service` tipo `LoadBalancer` (`grafana-service`) y el `ConfigMap` (`grafana-datasources`) que aprovisiona automáticamente la conexión a `redis://valkey-service:6379` y el dashboard con las 11 visualizaciones requeridas para el país asignado **China (`CHN`)**.

```bash
kubectl get pods
```
![alt text](image-23.png)

---

## 8. Configuración de HPA (Autoescalado en Rust)
El Deployment `rust-api-deployment` cuenta con `requests.cpu: 50m` y un recurso `HorizontalPodAutoscaler` (`autoscaling/v2`) configurado para escalar automáticamente entre **1 y 3 réplicas** cuando el uso promedio de CPU supera el **30%**.

`http://localhost:8089`
![alt text](image-24.png)
![alt text](image-25.png)

```bash
kubectl get hpa -w
```
![alt text](image-26.png)

---

## 9. Seguridad en Tiempo Real con Falco y Flujo Alternativo con Dapr

### 9.1 Seguridad a Nivel Kernel con Falco
Se instaló **Falco** mediante Helm en el namespace `falco` y se definió una regla personalizada en [`falco-values.yaml`](../falco-values.yaml) que intercepta llamadas al sistema (`open_read` / `spawned_process`) al intentar leer `/etc/shadow` dentro de cualquier contenedor del clúster:

```yaml
customRules:
  shadow-rule.yaml: |-
    - rule: Detectar lectura de shadow
      desc: Alerta cuando un contenedor intenta leer el archivo /etc/shadow
      condition: (open_read and fd.name="/etc/shadow" and container) or (spawned_process and proc.cmdline contains "cat /etc/shadow" and container)
      output: "Alerta SOPES1 [202307534]: Intento de lectura de /etc/shadow detectado en el pod=%k8s.pod.name (comando=%proc.cmdline)"
      priority: WARNING
      tags: [security, usac]
```

**Simulación de la amenaza y verificación de logs:**
```bash
kubectl exec -it deployment/rust-api-deployment -c rust-api -- cat /etc/shadow
kubectl logs -n falco -l app.kubernetes.io/name=falco -c falco | grep "202307534"
```
![alt text](image-27.png)

### 9.2 Flujo Alternativo con Dapr
Se habilitó la ruta `/dapr-202307534` en el Gateway API y en la API REST de Rust, integrando el sidecar de Dapr (`daprd`) para enrutar mensajes de forma desacoplada hacia los servicios internos y RabbitMQ.

![alt text](image-28.png)
![alt text](image-29.png)

---

## 10. Pruebas Comparativas de Rendimiento (1 vs 2 Réplicas en Go Writers y Valkey) y Conclusiones

| Escenario de Prueba | Componentes Escalados | Throughput Promedio (RPS) | Latencia Media (ms) | Comportamiento Observado |
| :--- | :--- | :---: | :---: | :--- |
| **Escenario 1 (Base)** | `go-grpc-server` (1 réplica)<br>`ValkeyInstance` (1 réplica)<br>`rust-api` (HPA 1 $\rightarrow$ 3) | ~140 RPS | ~85 ms | Al escalar Rust a 3 réplicas por HPA, el único pod de `go-grpc-server` concentra todas las llamadas gRPC y conexiones AMQP hacia RabbitMQ, generando un ligero cuello de botella en CPU. |
| **Escenario 2 (Escalado)** | `go-grpc-server` (2 réplicas)<br>`ValkeyInstance` (2 réplicas)<br>`rust-api` (HPA 1 $\rightarrow$ 3) | ~265 RPS | ~38 ms | El balanceo interno de Kubernetes distribuye las peticiones gRPC entre los 2 pods de `go-grpc-server` (Writers) y las lecturas/escrituras en Valkey, reduciendo la latencia a menos de la mitad y eliminando cuellos de botella. |

* **Dashboard en Grafana:** Se verificaron exitosamente las 11 visualizaciones requeridas en tiempo real (Máximo/Mínimo de aviones y barcos, Moda de aviones y barcos, Top 5 de países en aviones y barcos, País asignado `CHN`, Total de reportes de `CHN` y Serie temporal de `CHN`).

![alt text](image-32.png)
![alt text](image-31.png)

---

## 11. Guía de Instalación Paso a Paso

1. **Construir y publicar las imágenes en el registro Zot (`35.223.59.95:443`):**
   ```bash
   # 1. API REST en Rust
   cd api-rust
   sudo docker build -t 35.223.59.95:443/api-rust:v2 .
   sudo docker push 35.223.59.95:443/api-rust:v2

   # 2. Go Deployment 1 (API REST & gRPC Client)
   cd ../api-go-client
   sudo docker build -t 35.223.59.95:443/api-go-client:v3 .
   sudo docker push 35.223.59.95:443/api-go-client:v3

   # 3. Go Deployment 2 (gRPC Server & RabbitMQ Writer)
   cd ../go-grpc-server
   sudo docker build -t 35.223.59.95:443/go-grpc-server:v1 .
   sudo docker push 35.223.59.95:443/go-grpc-server:v1

   # 4. Go Consumer (RabbitMQ -> Valkey)
   cd ../go-consumer
   sudo docker build -t 35.223.59.95:443/go-consumer:v3 .
   sudo docker push 35.223.59.95:443/go-consumer:v3
   ```
2. **Desplegar Operator (Valkey y Grafana), RabbitMQ, Microservicios y Gateway API en GKE:**
   ```bash
   cd ../valkey-operator
   sudo docker build -t 35.223.59.95:443/valkey-operator:v4 .
   sudo docker push 35.223.59.95:443/valkey-operator:v4
   make deploy IMG=35.223.59.95:443/valkey-operator:v4
   kubectl apply -f config/samples/db_v1alpha1_valkeyinstance.yaml
   kubectl apply -f config/samples/monitoring_v1alpha1_grafanainstance.yaml

   cd ../k8s
   kubectl apply -f rabbitmq.yaml
   kubectl apply -f apps.yaml
   kubectl apply -f consumer.yaml
   kubectl apply -f gateway.yaml
   ```
3. **Ejecutar pruebas de carga con Locust:**
   ```bash
   cd ../locust
   sudo docker run -p 8089:8089 -v $PWD:/mnt/locust locustio/locust -f /mnt/locust/locustfile.py
   ```
