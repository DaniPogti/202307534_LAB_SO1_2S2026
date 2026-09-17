# Manual de Usuario - Proyecto 2

## 1. Prerrequisitos
Para poder ejecutar el sistema, el servidor o máquina virtual Ubuntu debe contar con las siguientes herramientas instaladas:
- Docker y Docker Compose
- Compilador de Go (Versión 1.21 o superior)
- Compiladores de C y eBPF (`clang`, `llvm`, `libbpf-dev`)
- Cabeceras del kernel (`linux-headers-$(uname -r)`)

---

## 2. Instrucciones de Compilación y Ejecución

### Paso 1: Levantar la Infraestructura
El Daemon automatizará el levantamiento de las bases de datos (Valkey) y Grafana. Sin embargo, si deseas asegurar que las imágenes estén descargadas, puedes ejecutar en la raíz del proyecto:
```bash
docker-compose pull
```

### Paso 2: Compilación del Módulo de Kernel
Ingresa a la carpeta `modulo` y compila el archivo en C usando el gestor automatizado:
```bash
cd modulo
make
```
*Esto generará el archivo `modulo_telemetria.ko` que el Daemon cargará posteriormente.*

### Paso 3: Despliegue del Cerebro (Daemon en Go)
Para iniciar la magia de telemetría y eliminación de contenedores, navega a la carpeta `daemon`, compila el código moderno y otórgale permisos de superusuario:
```bash
cd ../daemon
go build -o daemon_app
sudo ./daemon_app
```
![alt text](image-11.png)
![alt text](image-6.png)![alt text](image-7.png)

Una vez ejecutado, **NO CIERRES LA TERMINAL**. El Daemon se mantendrá vivo en primer plano vigilando tu sistema y cargará todos los Cronjobs. Para apagar el sistema de forma segura, presiona `Ctrl+C`.

![alt text](image-12.png)

---

## 3. Monitoreo en Grafana (Dashboard)

El sistema recolecta telemetría que puede ser visualizada en tiempo real mediante un navegador web.

1. Abre tu navegador web favorito (Chrome, Firefox, etc.).
2. Dirígete a la dirección: `http://localhost:3000`
3. Ingresa con las credenciales por defecto (si es tu primera vez).
4. Dirígete al apartado de **Dashboards** y selecciona el tablero creado para el Proyecto 2.

![alt text](image-8.png)

### ¿Qué podrás observar?
- **RAM Libre vs Total:** Monitoreo global de la memoria de la máquina.
- **Gráfica de Área (Streaming):** Fluctuación del consumo de RAM a través del tiempo.
- **Top 5 (Pie Charts):** Los 5 contenedores que más RAM y CPU consumen (incluyendo procesos del sistema).
- **Contador de Asesinatos:** El número total de veces que eBPF ha capturado un disparo del sistema hacia un contenedor.
- **Tabla de Auditoría:** Registro forense exacto de qué proceso disparó la bala (containerd), a quién impactó (PID) y el tipo de Señal utilizada (15 o 9).

---

## 4. Simulación Manual (Troubleshooting)
El sistema está configurado para inyectar basura al servidor (6 contenedores de prueba) cada **2 minutos** de forma completamente automática.
Sin embargo, si te encuentras en una fase de pruebas o durante una revisión y no deseas esperar 2 minutos, puedes forzar un ataque manual:

Abre otra terminal (dejando el Daemon corriendo en la primera) y ejecuta:
```bash
./crear_contenedores.sh
```

![alt text](image-9.png)

En menos de 20 segundos verás cómo Grafana actualiza las gráficas y la tabla de asesinatos reflejando el exterminio de los excesos.

![alt text](image-10.png)

