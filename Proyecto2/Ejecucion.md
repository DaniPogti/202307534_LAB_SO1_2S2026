## Levantar infraestructura

Descarga imagenes de grafana y valkey
'''
cd /home/portillo/Escritorio/SOPES1/proyecto2
docker-compose up -d
'''

### Limpiar entorno
'''
docker stop $(docker ps -a -q)
'''

Ir a navegador y poner http://localhost:3000 usuario y contraseña para ver grafana

## Probar el script
'''
./crear_contenedores.sh
docker ps
'''