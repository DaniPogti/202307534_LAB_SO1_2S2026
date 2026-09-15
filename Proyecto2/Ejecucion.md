# Levantar infraestructura

## Descarga imagenes de grafana y valkey
'''
cd /home/portillo/Escritorio/SOPES1/proyecto2
docker-compose up -d
'''

### Limpiar entorno
'''
docker stop $(docker ps -a -q)
docker rm -f $(docker ps -aq)
docker rm -f $(docker ps -a -q) este mejor no
docker-compose down

sudo rm /etc/cron.d/proyecto2_cron
docker rm -f $(docker ps -aq)

cd ~/Escritorio/SOPES1/202307534_LAB_SO1_2S2026/Proyecto2
docker-compose up -d
'''

Ir a navegador y poner http://localhost:3000 usuario y contraseña para ver grafana

## Probar el script
'''
./crear_contenedores.sh
docker ps
'''

# cargar modulo kermel
'''
cd modulo
sudo insmod modulo_telemetria.ko
'''

## Lee la telemetría 

leer archivos de texto que están guardados en el disco duro
'''
cat /proc/continfo_pr2_so1_202307534
'''

## Descargar el modulo para limpiar la pc
'''
sudo rmmod modulo_telemetria
'''

# eBPF el espia de asesinatos :000

## Intalar compiladores eBBPF
clang y llvm los únicos compiladores que saben traducir C a eBPF, y libbpf-dev junto con las cabeceras de tu Linux, que contienen las definiciones de las estructuras del Kernel que el código en C va a necesitar leer.
'''
sudo apt update && sudo apt install -y clang llvm libbpf-dev linux-tools-$(uname -r) linux-headers-$(uname -r)
'''

## Crear carpetas daemon y inicializar proyecto de go
Aquí estara el código eBPF como el código final en Go

Inicializa un proyecto de Go en esa carpeta. Esto creará un archivo llamado go.mod que sirve para que Go lleve un registro de todas las librerías de terceros que se instalen como el package.json en Node.js.

Descargar la librería cilium/ebpf y bpf2go
El primero comando descarga la librería maestra de Go para controlar eBPF
'''
mkdir daemon
cd daemon
go mod init daemon
'''

## Descargar la librería cilium/ebpf y bpf2go
El primero descarga la librería maestra de Go para controlar eBPF

El segundo instala una herramienta bpf2go que lee futuros archivos .c, los compila automáticamente usando clang, y genera archivos de Go para que pueda usar las variables de C directamente en Go sin esfuerzo.

'''
go get github.com/cilium/ebpf
go install github.com/cilium/ebpf/cmd/bpf2go@latest
'''
'''
GOPACKAGE=main go run github.com/cilium/ebpf/cmd/bpf2go -type kill_event bpf kill_tracker.c -- -I/usr/include/x86_64-linux-gnu
'''

## Instalar librerias carpeta daemon
'''
go get github.com/redis/go-redis/v9
go get github.com/cilium/ebpf/ringbuf
go get github.com/cilium/ebpf/link
'''

## Ejecutar Daemon
''' 
go build -o daemon_app
sudo ./daemon_app
go run .
'''

## en carpeta proyecto2
'''
docker-compose down
./crear_contenedores.sh
docker-compose up -d
'''