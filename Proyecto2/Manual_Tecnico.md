# Manual Técnico - Proyecto 2

## 1. Arquitectura del Sistema
El proyecto implementa un sistema automatizado de gestión y telemetría de contenedores Docker mediante una arquitectura dividida en tres capas:
1. **Capa de Kernel (C y eBPF):** Encargada de la extracción de métricas crudas (`task_struct`) y la intercepción de llamadas al sistema (`sys_kill`).
2. **Capa de Lógica (Go):** Un demonio que procesa los datos, cruza la información con el demonio de Docker y toma decisiones de administración.
3. **Capa de Visualización (Grafana y Valkey):** Almacenamiento en memoria ultrarrápida y renderizado de telemetría en tiempo real.

![alt text](image-1.png)
![alt text](image-2.png)
![alt text](image-4.png)

---

## 2. Componentes Principales

### 2.1 Módulo del Kernel (C)
El módulo de telemetría fue escrito en C. Utiliza el iterador `for_each_process` para recorrer la lista doblemente enlazada de `task_struct` del sistema operativo.
- Expone los datos en la interfaz `/proc/continfo_pr2_so1_202307534`.
- Calcula la memoria global mediante `si_meminfo()`.
- Captura métricas vitales por proceso: `PID`, `Nombre`, `Memoria RSS/VmData` y un diferencial de `CPU`.

![alt text](image-3.png)

### 2.2 Sonda eBPF (C)
Se implementó un programa en eBPF (`kill_tracker.c`) anclado al tracepoint `sys_enter_kill`.
- Filtra las llamadas al sistema verificando que la señal enviada sea `SIGKILL (9)` o `SIGTERM (15)`.
- Utiliza la función `bpf_get_current_pid_tgid()` para identificar qué proceso (ej. `containerd`) está disparando la eliminación.
- Envía los datos hacia el espacio de usuario (User-Space) mediante un **Ring Buffer** de alto rendimiento de 256 KB.

### 2.3 Daemon de Gestión (Go)
El cerebro del sistema. Ejecuta un "Cerebro Asesino" cada 20 segundos mediante una goroutine paralela (`time.Ticker`). 
- Ejecuta `docker inspect` para cruzar los IDs de los contenedores con los PIDs reales alojados en `/proc`.
- Inicializa un `Cronjob` automatizado en `/etc/cron.d/` para la inyección de contenedores de prueba (y cuenta con un Cronjob interno en Go como mecanismo de tolerancia a fallos).
- Implementa Graceful Shutdown atrapando señales `SIGTERM` para limpiar el Cronjob y descargar el módulo del kernel limpiamente (`rmmod`).

![alt text](image-5.png)

---

## 3. Algoritmo de Ordenamiento
Para cumplir con la restricción de purga exacta de contenedores (máximo 2 altos y 3 bajos), el Daemon recolecta el consumo de RAM (en KB) y aplica un ordenamiento.

Se utilizó la función nativa `sort.Slice` de Go. Go implementa internamente el algoritmo **Pattern-Defeating Quicksort (PDQSort)**.
- **Complejidad de Tiempo:** $O(n \log n)$ en casos promedio y $O(n)$ en el mejor de los casos.
- **Implementación:** El grupo de "Alto Consumo" se ordena descendentemente para conservar los más pesados en los índices `0` y `1`, purgando del índice `2` en adelante.

![alt text](image.png)

---

## 4. Estructuras de Datos (Base de Datos Valkey)
Valkey (Redis) se utiliza como base de datos en memoria para alimentar a Grafana. Se manejan tres tipos de estructuras clave:
1. **Hashes (`HSET`):** Para almacenar métricas estáticas de reemplazo constante (Ej. RAM Libre y Total).
2. **Sets Ordenados (`ZADD`):** Utilizados intensivamente para:
   - Rankings (Top 5 RAM y CPU) usando la memoria como "Score".
   - Historial de eBPF, usando el timestamp del sistema en nanosegundos como "Score" para preservar la cronología exacta de los asesinatos.
3. **Strings (`INCR`):** Para mantener un conteo global y persistente de los eventos detectados por eBPF (`total_asesinatos_ebpf`).

