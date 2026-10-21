# Manual Técnico - Proyecto 3: M.U.M.N.K8s
**Nombre:** Daniel Alejandro Portillo Garcia  
**Carnet:** 202307534  
**País Asignado:** China (CHN)

---

## 1. Objetivos
* **Objetivo General:** Implementar una arquitectura de sistema distribuido y escalable en Google Cloud Platform (GCP) que procese reportes de datos militares en tiempo real utilizando GKE, Rust, Go, RabbitMQ, Valkey y Grafana.
* **Objetivos Específicos:**
  1. Configurar y desplegar un Operator basado en Helm para administrar el ciclo de vida de Valkey y Grafana mediante Custom Resources.
  2. Garantizar la comunicación asíncrona y la tolerancia a fallos utilizando RabbitMQ como broker de mensajería y consumidores en Go.
  3. Implementar Autoescalado Horizontal (HPA) en la API de Rust para soportar alta carga de peticiones, asegurando la escalabilidad del sistema.
  4. Aplicar políticas de seguridad a nivel de kernel utilizando Falco e implementar un flujo alternativo de comunicación gRPC mediante el sidecar de Dapr.

---

## 2. Arquitectura General y Flujo de Datos
El sistema M.U.M.N.K8s se basa en una arquitectura de microservicios contenerizados y orquestados en Google Kubernetes Engine (GKE). El flujo de datos sigue este ciclo de vida:

1. **Generación de Tráfico:** Locust simula envíos masivos de reportes militares en formato JSON hacia el clúster.
2. **Ingreso (Gateway API):** El tráfico ingresa a través de un Kubernetes Gateway API, enrutando las peticiones a la API principal.
3. **Recepción (Rust API):** Un Deployment en Rust procesa la petición HTTP REST. Mediante HPA, esta API escala dinámicamente de 1 a 3 réplicas en picos de tráfico.
4. **Traducción y Enrutamiento (Go gRPC Client & Server):** Rust envía la data por gRPC a un cliente en Go, el cual se comunica con el servidor gRPC encargado de interactuar con el broker. *(Alternativamente, Rust se comunica a través del proxy de Dapr).*
5. **Encolamiento (RabbitMQ):** El servidor en Go funge como productor (Writer) y deposita los mensajes en RabbitMQ de manera asíncrona.
6. **Consumo y Almacenamiento (Go Consumer & Valkey):** Un worker en Go (Consumer) lee la cola de RabbitMQ y almacena permanentemente la información en la base de datos Valkey, la cual es administrada por un Operator personalizado.
7. **Visualización (Grafana):** Grafana, también administrado por el Operator, extrae los datos de Valkey y los expone en un dashboard en tiempo real filtrado por el país asignado (CHN).

![alt text](image-18.png)

---

## 3. Zot Container Registry y Gestión de Imágenes
Para aislar el almacenamiento de imágenes del clúster, se implementó **Zot** en una máquina virtual externa (IP: `35.223.59.95`). 
Zot actúa como un registro OCI (Open Container Initiative). Las imágenes Docker de todos los microservicios (Rust, Go Client, Go Consumer, Operators) fueron construidas localmente y empujadas a Zot como OCI Artifacts. 

Para permitir la comunicación, se configuró Docker localmente para confiar en certificados autofirmados mediante `/etc/docker/daemon.json` y se gestionó la ejecución del registro con:
`sudo nohup ./zot serve config.json > zot.log 2>&1 &`

![alt text](image-19.png)
![alt text](image-20.png)
---

## 4. Configuración de Kubernetes Gateway API
Para reemplazar el uso de Ingress Controllers tradicionales, se implementó el estándar moderno **Kubernetes Gateway API**. Esto permitió definir un enrutamiento avanzado separando el aprovisionamiento de la infraestructura (`Gateway`) de la lógica de enrutamiento (`HTTPRoute`). 
Se expuso la ruta principal pública que mapea el tráfico entrante al puerto interno de la API en Rust.

`kubectl get gateway external-gateway`
![alt text](image-21.png)

---

## 5. Comunicación REST y gRPC
El sistema emplea un modelo híbrido para maximizar el rendimiento:
* **Externa (REST HTTP):** Rust expone un endpoint que recibe payloads JSON asimilando la interacción de clientes externos.
* **Interna (gRPC - Protobuf):** La comunicación entre Rust y Go (y el proxy Dapr) se realiza utilizando gRPC sobre HTTP/2. Se definió un archivo `.proto` estricto que serializa los reportes militares (`country`, `warplanes_in_air`, `warships_in_water`, `timestamp`), reduciendo drásticamente la latencia y el tamaño del payload dentro de la red del clúster.

---

## 6. Message Broker (RabbitMQ) y Asincronía
**RabbitMQ** funciona como el amortiguador principal (buffer) del sistema. Al recibir picos de hasta 1000 usuarios concurrentes, RabbitMQ asegura que ningún reporte se pierda.
* El **Productor en Go** abre un canal y declara la cola `war_reports`, insertando eventos en milisegundos.
* El **Consumidor en Go** se suscribe a esta cola procesando los eventos a un ritmo que la base de datos Valkey pueda soportar sin saturarse (desacoplamiento).

`kubectl logs -f deployment/go-consumer-deployment`
![alt text](image-22.png)

---

## 7. Diseño y Funcionamiento de los Operators (Operator SDK - Helm)
Para automatizar el ciclo de vida de la infraestructura de persistencia y monitoreo, se crearon Operators basados en Helm utilizando **Operator SDK**.

### 7.1 Valkey Operator
Se generó el CRD `ValkeyInstance` (`api --group=db --version=v1alpha1`). El Helm chart encapsulado (`helm-charts/valkeyinstance`) incluye el Deployment, el Service y un PersistentVolumeClaim (PVC) para garantizar la persistencia de datos ante reinicios de pods. El ciclo de reconciliación asegura que si un nodo de GKE muere, el Operator recupere la instancia de Valkey automáticamente.

### 7.2 Grafana Operator
De forma similar, se implementó el CRD `GrafanaInstance` (`api --group=monitoring --version=v1alpha1`). El Operator provisiona el Deployment y expone Grafana mediante un Service tipo LoadBalancer. Se integró directamente con Valkey para consultar las métricas.

`kubectl get pods`
![alt text](image-23.png)

---

## 8. Configuración de HPA (Autoescalado)
Para proteger el sistema durante los ataques de Locust, se asignó un `requests=cpu=50m` a la API en Rust y se definió un Horizontal Pod Autoscaler (HPA).
La métrica establecida fue escalar entre **1 y 3 réplicas** cuando el consumo superara el **30% de CPU**.

`http://localhost:8089`
![alt text](image-24.png)
![alt text](image-25.png)

`kubectl get hpa -w`
![alt text](image-26.png)

---

## 9. Seguridad y Observabilidad (Puntos Extra)

### 9.1 Seguridad a Nivel Kernel con Falco
Se implementó Falco con soporte para `auto/ebpf` en GKE. Se definió una Custom Rule para auditar intrusiones, alertando inmediatamente si algún contenedor intentaba vulnerar archivos críticos (ej. `/etc/shadow`).

**Regla definida (`falco-values.yaml`):**
```yaml
- rule: Detectar lectura de shadow
  desc: Alerta cuando un contenedor intenta leer el archivo /etc/shadow
  condition: (open_read and fd.name="/etc/shadow" and container) or (spawned_process and proc.cmdline contains "cat /etc/shadow" and container)
  output: "Alerta SOPES1 [202307534]: Intento de lectura de /etc/shadow detectado en el pod=%k8s.pod.name (comando=%proc.cmdline)"
  priority: WARNING
  tags: [security, usac]

```

Comandos a ejecutar:

kubectl exec -it deployment/rust-api-deployment -c rust-api -- cat /etc/shadow

kubectl logs -n falco -l app.kubernetes.io/name=falco -c falco | grep "202307534"

![alt text](image-27.png)


### 9.2 Flujo Alternativo de Mensajería: Dapr Sidecar
Se inyectó el proxy de Dapr en la API de Rust, demostrando el patrón Sidecar (2/2 contenedores en el pod). Se habilitó el protocolo gRPC (dapr.io/app-protocol: "grpc"). Dapr intercepta de manera abstracta las peticiones y las enruta automáticamente al método SendReport en Rust utilizando invocaciones de servicios desacoplados.

Comandos a ejecutar:

kubectl port-forward deployment/rust-api-deployment 50051:50001 (Terminal 1)

docker run --rm -v $(pwd):/workspace -w /workspace --network host fullstorydev/grpcurl -plaintext -d '{"country": "chn", "warplanes_in_air": 10, "warships_in_water": 5, "timestamp": "Prueba-Dapr"}' -H "dapr-app-id: rust-api" -proto dapr-report.proto localhost:50051 reportpb.ReportService/SendReport (Terminal 2)

![alt text](image-28.png)
![alt text](image-29.png)

### 10. Pruebas y Conclusiones (Rendimiento 1 vs 2 Réplicas)
Al evaluar el sistema bajo la carga masiva de Locust con el despliegue de 1 réplica en Go Writers frente a 2 réplicas en Go Writers, se extraen las siguientes conclusiones:

Rendimiento con 1 Réplica (Go Writer): El flujo presentó un ligero cuello de botella en el procesamiento gRPC antes de llegar a RabbitMQ. El CPU del contenedor único se saturó rápidamente y la latencia de respuesta hacia Rust aumentó, aunque RabbitMQ logró mantener la integridad de los datos sin caídas.

Rendimiento con 2 Réplicas (Go Writers): Al escalar a dos instancias el servicio intermedio, la carga de peticiones entrantes de Rust se balanceó eficientemente. El throughput (mensajes procesados por segundo) hacia RabbitMQ se duplicó, eliminando la latencia en la API y permitiendo que el Consumer mantuviera un ritmo de inserción en Valkey mucho más estable y predecible.

Dashboard Grafana: Los datos fueron representados exitosamente. El filtrado exclusivo de China (CHN) demostró que la separación lógica de la información en el ecosistema es robusta.
![alt text](image-32.png)
![alt text](image-31.png)