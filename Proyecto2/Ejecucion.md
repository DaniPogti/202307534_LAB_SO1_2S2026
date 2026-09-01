## Levantar infraestructura

Descarga imagenes de grafana y valkey
'''
cd /home/portillo/Escritorio/SOPES1/proyecto2
docker-compose up -d
'''

### Limpiar entorno
'''
docker stop $(docker ps -a -q)
docker rm -f $(docker ps -a -q) este mejor no
docker-compose down
'''

Ir a navegador y poner http://localhost:3000 usuario y contraseña para ver grafana

## Probar el script
'''
./crear_contenedores.sh
docker ps
'''

## cargar modulo kermel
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