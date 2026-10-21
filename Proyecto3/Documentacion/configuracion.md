## Nombre Cluster
* mumnk8s-cluster 

![alt text](image.png)
![alt text](image-1.png)
![alt text](image-2.png)
![alt text](image-3.png)
![alt text](image-4.png)
![alt text](image-5.png)
## ZOT

* zot-registry-vm
* ip externa: 35.223.59.95

![alt text](image-6.png)
![alt text](image-7.png)
![alt text](image-8.png)
![alt text](image-9.png)
![alt text](image-10.png)
![alt text](image-11.png)

* instalando zot:

```
wget https://github.com/project-zot/zot/releases/download/v2.1.2/zot-linux-amd64 -O zot
chmod +x zot

mkdir -p certs data
openssl req -newkey rsa:2048 -nodes -keyout certs/zot.key -x509 -days 365 -out certs/zot.crt -subj "/CN=zot-registry"


cat <<EOF > config.json
{
  "distSpecVersion": "1.1.0",
  "storage": {
    "rootDirectory": "data"
  },
  "http": {
    "address": "0.0.0.0",
    "port": "443",
    "tls": {
      "cert": "certs/zot.crt",
      "key": "certs/zot.key"
    }
  }
}
EOF

sudo nohup ./zot serve config.json > zot.log 2>&1 &
```
entrar a navegador 
https://IP_EXTERNA
https://35.223.59.95

# IMPORTANTEEEEEE

Lo que sí consume créditos rápidamente es tu clúster de GKE (los 3 nodos N1). Si vas a dejar de trabajar en el proyecto por varios días, lo ideal es ir a la consola de GKE, entrar a tu default-pool y cambiar el tamaño de nodos de 3 a 0. Cuando retomes el trabajo, lo vuelves a subir a 3.

apagar la máquina virtual y tu clúster de GKE desde la consola de GCP.
Si se deja los 3 nodos N1 del clúster encendidos toda la noche, consumirán tus $300 de saldo promocional rápidamente. cuando vuelva a encender la VM, solo abrir el SSH y ejecutar de nuevo "sudo nohup ./zot serve config.json > zot.log 2>&1 &" para levantar Zot.

## Desarrollo y Contenerización de la API REST (Rust)

crear un nuevo proyecto

```
cargo new api-rust
cd api-rust
cargo run
```

* Como el certificado HTTPS de tu Zot es "autofirmado", Docker local en Ubuntu lo rechazará por seguridad a menos que se le diga que confíe en él. Ejecutar esto en tu terminal para agregarlo como un registry inseguro (reemplaza IP_EXTERNA por la IP de tu VM en GCP):

```
sudo mkdir -p /etc/docker
sudo bash -c 'cat <<EOF > /etc/docker/daemon.json
{
  "insecure-registries": ["IP_EXTERNA:443"]
}
EOF'
sudo systemctl restart docker
```

Construye la imagen Docker localmente
```
sudo docker build -t api-rust:latest .
```

* Poner la etiqueta con la ruta del servidor Zot y subirla (push). cambiar IP_EXTERNA:
```
sudo docker tag api-rust:latest IP_EXTERNA:443/api-rust:v1

sudo docker push IP_EXTERNA:443/api-rust:v1

si este ultimo falla en shh de zot de google ejecutar 
sudo nohup ./zot serve config.json > zot.log 2>&1 &
ps aux | grep zot
```

## Desarrollo y Contenerización del Deployment 1 (Go - Cliente gRPC)

* en carpeta raiz proyecto 3 crear nuevo servicio go

```
cd ..
mkdir api-go-client
cd api-go-client
go mod init api-go-client
```

* Escribir el servidor HTTP en Go (main.go)

solo recibirá el JSON para validar que la comunicación entre Rust y Go funciona

* Crear el Dockerfile para Go

* Construir y subir la imagen a Zot
Como ya se agrego la IP como registry inseguro, Docker ya confía en el servidor. Ejecutar comandos para compilar la imagen localmente y empujarla hacia tu máquina virtual en GCP (reemplaza IP_EXTERNA por la IP que se esta usando):

```
sudo docker build -t api-go-client:latest .
sudo docker tag api-go-client:latest IP_EXTERNA:443/api-go-client:v1
sudo docker push IP_EXTERNA:443/api-go-client:v1
```

## Conexión al Clúster y Despliegue en GKE con Gateway API

instalasr: 
sudo snap install google-cloud-cli --classic
sudo snap install kubectl --classic
gcloud auth login

*pegar codigo de esta seccion: 
gcloud container clusters get-credentials mumnk8s-cluster --zone us-central1-a --project mumnk8s-proyecto3-511417
![alt text](image-12.png)

y despues verificar 

kubectl get nodes

* Crear manifiestos de las Aplicaciones (Deployments y Services) En la raíz de proyecto3, crear una nueva carpeta para los manifiestos:
```
mkdir k8s
cd k8s
```
```
kubectl apply -f apps.yaml
kubectl apply -f gateway.yaml
kubectl get pods
```

Va asignar una ip
```
kubectl get gateway external-gateway
```
![alt text](image-13.png)

* rea una carpeta para Locust:

```
mkdir locust
cd locust 
```

* ejecutar: 
```
sudo docker run -p 8089:8089 -v $PWD:/mnt/locust locustio/locust -f /mnt/locust/locustfile.py
```
* ir a http://localhost:8089
con la ip del  kubectl get gateway external-gateway

![alt text](image-14.png)

# Procesamiento y Encolamiento (Go y RabbitMQ)

* subir iamgen zot v2
```
sudo docker build -t api-go-client:latest .
sudo docker tag api-go-client:latest 35.223.59.95:443/api-go-client:v2
sudo docker push 35.223.59.95:443/api-go-client:v2
```

* entrar a http://localhost:15672
admin y admin123
```
kubectl port-forward svc/rabbitmq-service 15672:15672 
```
## Diseño de la estructura del Cliente Go (Receptor gRPC)

## Despliegue y configuración del Broker de Mensajes (RabbitMQ)

## Integración del Productor de Mensajes en Go

## Pruebas de Integración End-to-End de la Fase 2

## Crear el módulo del Consumidor en Go
```
mkdir go-consumer
cd go-consumer
go mod init go-consumer
```
## Creación del esqueleto del Operator para Valkey.

wget https://github.com/operator-framework/operator-sdk/releases/download/v1.34.1/operator-sdk_linux_amd64
chmod +x operator-sdk_linux_amd64
sudo mv operator-sdk_linux_amd64 /usr/local/bin/operator-sdk
operator-sdk version

## Crear el entorno del Operador

cd Proyecto3
mkdir valkey-operator
cd valkey-operator

## Inicializar el proyecto y crear el CRD

operator-sdk init --plugins=helm
operator-sdk create api --group=db --version=v1alpha1 --kind=ValkeyInstance
va crear helm-charts/valkeyinstance esto es importante

## Configuración del Helm Chart y Persistencia de Valkey

* Navegar a la carpeta de plantillas y limpiar los archivos por defecto: 
cd helm-charts/valkeyinstance/templates
rm -f *.yaml
* Crear el PersistentVolumeClaim (pvc.yaml)

## Despliegue del Operator y creación de la Instancia Valkey

ir a cd ~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto3/valkey-operator

* Compilar y subir el Operator a Zot 
sudo docker build -t 35.223.59.95:443/valkey-operator:v1 .
sudo docker push 35.223.59.95:443/valkey-operator:v1

* Instalar el Operator en el Clúster
make deploy IMG=35.223.59.95:443/valkey-operator:v1

* Desplegar la base de datos Valkey
kubectl apply -f config/samples/db_v1alpha1_valkeyinstance.yaml

* verificar 
```
portillo@portillo-Inspiron-15-7000-Gaming:~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto3/valkey-operator$ kubectl get pods
NAME                                     READY   STATUS    RESTARTS      AGE
go-client-deployment-58869868c7-9d5mw    1/1     Running   0             61m
go-consumer-deployment-586b89d4d-4sqwf   1/1     Running   0             57m
rabbitmq-deployment-7f98dd4fc5-gds7j     1/1     Running   0             61m
rust-api-deployment-76b8dbf765-rccz8     1/1     Running   2 (61m ago)   61m
valkey-deployment-59fdcf4545-bhshz       1/1     Running   0             114s
```

* Regresar a la carpeta del Consumidor
cd ~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto3/go-consumer

* Instalar el cliente de Valkey (Redis)
go get github.com/redis/go-redis/v9

* Actualizar la lógica (main.go) y actualizar
sudo docker build -t go-consumer:latest .
sudo docker tag go-consumer:latest 35.223.59.95:443/go-consumer:v2
sudo docker push 35.223.59.95:443/go-consumer:v2

# Visualización, Ruta Alternativa y Pruebas de Carga

## Extender el Operator para administrar Grafana

* dentro de valkey-operator crear api para grafana
operator-sdk create api --group=monitoring --version=v1alpha1 --kind=GrafanaInstance
ls -l helm-charts/
```
portillo@portillo-Inspiron-15-7000-Gaming:~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto3/valkey-operator$ ls -l helm-charts/
total 8
drwxr-xr-x 3 portillo portillo 4096 oct 20 15:54 grafanainstance
drwxrwxr-x 3 portillo portillo 4096 oct 20 15:39 valkeyinstance
```

## Configurar el Helm Chart de Grafana

* Sobrescribir los archivos de Grafana con archivos YAML

* Compilar y subir la versión 3 del Operator
cd valkey-operator
sudo docker build -t 35.223.59.95:443/valkey-operator:v3 .
sudo docker push 35.223.59.95:443/valkey-operator:v3

* Actualizar el Operator en el Clúster
make deploy IMG=35.223.59.95:443/valkey-operator:v3

* Enviar la orden para crear Grafana
kubectl apply -f config/samples/monitoring_v1alpha1_grafanainstance.yaml

* Verificar los Pods y obtener la IP
kubectl get pods
kubectl get svc grafana-service
```
portillo@portillo-Inspiron-15-7000-Gaming:~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto3/valkey-operator$ kubectl get svc grafana-service
NAME              TYPE           CLUSTER-IP     EXTERNAL-IP       PORT(S)        AGE
grafana-service   LoadBalancer   34.118.234.1   136.119.200.239   80:30589/TCP   91s
```

## Autoescalado (HPA) de la API en Rust

* Asignar CPU base a la API en Rust: inyectarle al Deployment actual una solicitud mínima de CPU (50 milicores). Esto le dará a Kubernetes una regla de medición
kubectl set resources deployment/rust-api-deployment --requests=cpu=50m

* Crear la regla de Autoescalado (HPA): Escalar entre 1 y 3 réplicas cuando el uso promedio de CPU pase del 30%
kubectl autoscale deployment rust-api-deployment --cpu-percent=30 --min=1 --max=3

* Verificar el HPA
kubectl get hpa

# Pruebas de Carga y Rendimiento

* Ir a Locust http://localhost:8089. lanzar nueva agresiva: Number of users: 1000, Spawn rate: 100

* Ver el Autoescalado en vivo: kubectl get hpa -w

* Verificar los clones de Rust: 
Cuando se mire que las réplicas aumentaron, Ctrl + C para salir de la vista en vivo del HPA y revisa tus pods
kubectl get pods
se deven ver varios pods llamados rust-api-deployment-... etc
![alt text](image-15.png)

# sidecar de Dapr y la seguridad de Falco

## Implementación de Seguridad con Falco

* Agregar el repositorio de Falco
helm repo add falcosecurity https://falcosecurity.github.io/charts
helm repo update

* Crear la regla de detección personalizada: crear un archivo que le indicará a Falco exactamente qué buscar. mensaje de salida (output) es mi carnet 202307534 falco-values.yaml

* Instalar Falco en el Clúster
helm install falco falcosecurity/falco -f falco-values.yaml --namespace falco --create-namespace

* Verificar el despliegue
kubectl get pods -n falco
```
portillo@portillo-Inspiron-15-7000-Gaming:~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto3$ kubectl get pods -n falco
NAME          READY   STATUS    RESTARTS   AGE
falco-2x2zt   2/2     Running   0          50s
falco-9bxwt   2/2     Running   0          50s
falco-h7jdz   2/2     Running   0          50s
portillo@portillo-Inspiron-15-7000-Gaming:~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto3$ 
```

## simulando ataques

* Provocar la alerta (El Ataque): se meterse a la fuerza al pod de Rust e intentar leer el archivo restringido /etc/shadow:
kubectl exec -it deployment/rust-api-deployment -- cat /etc/shadow

* Revisar los logs de seguridad: preguntar a todos los pods de Falco si vieron algo sospechoso buscando específicamente tu el num carnet. 
kubectl logs -n falco -l app.kubernetes.io/name=falco -c falco | grep "202307534"

![alt text](image-16.png)

## El Sidecar con Dapr (Distributed Application Runtime)

* Instalar la consola de Dapr e inicializar en GKE
wget -q https://raw.githubusercontent.com/dapr/cli/master/install/install.sh -O - | /bin/bash
dapr init -k

* Inyectar el Sidecar en la API de Rust
kubectl patch deployment rust-api-deployment -p '{"spec": {"template": {"metadata": {"annotations": {"dapr.io/app-protocol": "grpc"}}}}}'

![alt text](image-17.png)

* Revisar los logs del Sidecar
kubectl logs deployment/rust-api-deployment -c daprd

* Exponer el puerto de Dapr
kubectl port-forward deployment/rust-api-deployment 3500:3500

* Invocar API a través de Dapr

# Ejecucion total

## Demostración de Infraestructura y Operators
todo el ecosistema está vivo y que los Operators (Valkey y Grafana) están gestionando los recursos, así como la inyección del Sidecar de Dapr.
```
kubectl get pods
kubectl get svc
```

Resultado: 
```bash
portillo@portillo-Inspiron-15-7000-Gaming:~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto3$ kubectl get pods
NAME                                      READY   STATUS    RESTARTS   AGE
go-client-deployment-58869868c7-9d5mw     1/1     Running   0          6h13m
go-consumer-deployment-667798d8d9-fvpkx   1/1     Running   0          5h3m
grafana-deployment-c57b7574d-8hx27        1/1     Running   0          168m
rabbitmq-deployment-7f98dd4fc5-gds7j      1/1     Running   0          6h13m
rust-api-deployment-5cbd9fd98c-c4xk6      2/2     Running   0          28m
valkey-deployment-59fdcf4545-bhshz        1/1     Running   0          5h13m
portillo@portillo-Inspiron-15-7000-Gaming:~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto3$ kubectl get svc
NAME                TYPE           CLUSTER-IP       EXTERNAL-IP       PORT(S)                               AGE
go-client-service   ClusterIP      34.118.225.166   <none>            80/TCP                                8d
grafana-service     LoadBalancer   34.118.234.1     136.119.200.239   80:30589/TCP                          168m
kubernetes          ClusterIP      34.118.224.1     <none>            443/TCP                               8d
rabbitmq-service    ClusterIP      34.118.234.23    <none>            5672/TCP,15672/TCP                    7d3h
rust-api-dapr       ClusterIP      None             <none>            80/TCP,50001/TCP,50002/TCP,9090/TCP   43m
rust-api-service    ClusterIP      34.118.229.86    <none>            80/TCP                                8d
valkey-service      ClusterIP      34.118.238.114   <none>            6379/TCP                              5h13m
portillo@portillo-Inspiron-15-7000-Gaming:~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto3$ 
```

## Demostración de Flujo Asíncrono y Autoescalado (HPA)

1. Obtener la IP Pública de tu API en Rust
```
kubectl get svc
```

Muestra: 
```bash
portillo@portillo-Inspiron-15-7000-Gaming:~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto3$ kubectl get svc
NAME                TYPE           CLUSTER-IP       EXTERNAL-IP       PORT(S)                               AGE
go-client-service   ClusterIP      34.118.225.166   <none>            80/TCP                                8d
grafana-service     LoadBalancer   34.118.234.1     136.119.200.239   80:30589/TCP                          19h
kubernetes          ClusterIP      34.118.224.1     <none>            443/TCP                               8d
rabbitmq-service    ClusterIP      34.118.234.23    <none>            5672/TCP,15672/TCP                    7d20h
rust-api-dapr       ClusterIP      None             <none>            80/TCP,50001/TCP,50002/TCP,9090/TCP   17h
rust-api-service    ClusterIP      34.118.229.86    <none>            80/TCP                                8d
valkey-service      ClusterIP      34.118.238.114   <none>            6379/TCP                              22h
```

2. Preparar los Monitores (Terminales 1 y 2)

Terminal 1 (Monitor de Autoescalado HPA):Este comando se queda "escuchando" (-w) y registrará cada vez que Kubernetes decida crear un nuevo clon la API.

```
kubectl get hpa -w
```
```bash
portillo@portillo-Inspiron-15-7000-Gaming:~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto3$ kubectl get hpa -w
NAME                  REFERENCE                        TARGETS       MINPODS   MAXPODS   REPLICAS   AGE
rust-api-deployment   Deployment/rust-api-deployment   cpu: 3%/30%   1         3         1          18h
```

Terminal 2 (Monitor del Consumidor en Go): Este comando mostrará en tiempo real cómo el trabajador en Go extrae los datos de RabbitMQ asíncronamente y los guarda en Valkey.

```
kubectl logs -f deployment/go-consumer-deployment
```

```bash
Guardado en BD - País: chn
Guardado en BD - País: rus
Guardado en BD - País: gtm
Guardado en BD - País: esp
Guardado en BD - País: chn
```

3. Lanzar el Ataque de Estrés con Locust

Abrir una tercera terminal para iniciar la herramienta de pruebas de carga. 
En la carpeta Locust (locustfile.py) y levantar el servidor web de la herramienta ir a http://localhost:8089
```
sudo docker run -p 8089:8089 -v $PWD:/mnt/locust locustio/locust -f /mnt/locust/locustfile.py
kubectl port-forward deployment/rabbitmq-deployment 15672:15672
```
```bash
portillo@portillo-Inspiron-15-7000-Gaming:~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto3/locust$ sudo docker run -p 8089:8089 -v $PWD:/mnt/locust locustio/locust -f /mnt/locust/locustfile.py
[sudo] contraseña para portillo: 
[2026-10-21 18:05:55,263] 2e27d6c3b446/INFO/locust.main: Starting Locust 2.46.7
[2026-10-21 18:05:55,263] 2e27d6c3b446/INFO/locust.main: Starting web interface at http://0.0.0.0:8089, press enter to open your default browser.
[2026-10-21 18:07:13,149] 2e27d6c3b446/INFO/locust.runners: Ramping to 1 users at a rate of 1.00 per second
[2026-10-21 18:07:13,151] 2e27d6c3b446/INFO/locust.runners: All users spawned: {"MilitaryTrafficUser": 1} (1 total users)
[2026-10-21 18:07:26,335] 2e27d6c3b446/INFO/locust.runners: Ramping to 1 users at a rate of 10.00 per second
[2026-10-21 18:07:26,336] 2e27d6c3b446/INFO/locust.runners: All users spawned: {"MilitaryTrafficUser": 1} (1 total users)
[2026-10-21 18:07:34,789] 2e27d6c3b446/INFO/locust.runners: Ramping to 10 users at a rate of 10.00 per second
[2026-10-21 18:07:34,793] 2e27d6c3b446/INFO/locust.runners: All users spawned: {"MilitaryTrafficUser": 10} (10 total users)
[2026-10-21 18:07:53,864] 2e27d6c3b446/INFO/locust.runners: Ramping to 10 users at a rate of 10.00 per second
[2026-10-21 18:07:53,868] 2e27d6c3b446/INFO/locust.runners: All users spawned: {"MilitaryTrafficUser": 10} (10 total users)
```

