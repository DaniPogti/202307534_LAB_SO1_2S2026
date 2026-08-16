# Conexion SSH maquina Virtuales

## Conectar ssh vm1
### ssh vm1@192.168.122.9 

## Conectar ssh vm2
### ssh vm2@192.168.122.17 

## Conectar ssh vm3
### ssh vm3@192.168.122.55

## Terminar conexion ssh
### sudo poweroff

# Costruir imagenes Docker
### docker build -t api#-carnet .
```
docker build -t api1-202307534 .
docker build -t api2-202307534 .
docker build -t api3-202307534 .
```

# Levantar zot en VM3

### docker run -d -p 5000:5000 --name zot-registry ghcr.io/project-zot/zot-linux-amd64:latest

por defecto Docker pide que los registros de las iamgenes usen https. pero zot esta corriendo local en la vm3
usando el mismo de http plano, entonces le tengo que decir ubuntu que confie en el.

### sudo nano /etc/docker/daemon.json

### en ese archivo agrego lo siguiente 
```
{
  "insecure-registries": ["192.168.122.55:5000"]
}
```
### despues reiniciar docker sudo systemctl restart docker

### subir imagen a registro privado vm3
```
docker tag api1-202307534 192.168.122.55:5000/api1-202307534
docker tag api2-202307534 192.168.122.55:5000/api2-202307534
docker tag api3-202307534 192.168.122.55:5000/api3-202307534

```

### Push de imagenes para zot vm3
```
docker push 192.168.122.55:5000/api1-202307534
docker push 192.168.122.55:5000/api2-202307534
docker push 192.168.122.55:5000/api3-202307534
```

![alt text](image.png)

# Ejecutar API en VM1

ctr no soporta mapeo de puestos nativos o mejor dicho el -p, entonces mejor usar "nerdctl"
tiene la misma sintaxis que DOcker y funciona sobre Containered

## Instalar nerdctl y plugins CNI

Ejecutar en VM1

```

#Descargar la herramienta y los plugins

wget https://github.com/containerd/nerdctl/releases/download/v1.7.6/nerdctl-full-1.7.6-linux-amd64.tar.gz

#Descomprimir en las carpetas del sistema

sudo tar -C /usr/local -xzf nerdctl-full-1.7.6-linux-amd64.tar.gz

#Habilitar el servicio de containerd si no está iniciado

sudo systemctl enable --now containerd
```

## Descargando imagenes desde Zot con ip VM3
```
sudo nerdctl --insecure-registry pull 192.168.122.55:5000/api1-202307534
sudo nerdctl --insecure-registry pull 192.168.122.55:5000/api2-202307534
```

![alt text](image-1.png)
![alt text](image-2.png)

## Ejecutar el contenedor de la API 1

Para evitar que hago mucho conflicto con otras apis la api 1 la mapeo en 8081 en la VM1
```
sudo nerdctl run -d -p 8081:8080 --name api1 192.168.122.55:5000/api1-202307534
```

Para evitar que hago mucho conflicto con otras apis la api 2 la mapeo en 8082 en la VM1
```
sudo nerdctl run -d -p 8082:8080 --name api2 192.168.122.55:5000/api2-202307534
```
![alt text](image-4.png)

## Verificar que las APIS se ejecutan bien en lal VM1
```
sudo nerdctl ps
```

![alt text](image-5.png)

## Probar endpoints
```
curl http://localhost:8081/health
curl http://localhost:8082/health
```

![alt text](image-6.png)

# Ejecutar API 3 en VM2 Podman

## Descargar imagen desde Zot

Para que confie en la conexion http del registro local de zot, se usa flag para desactivar la version TLS

```
podman pull --tls-verify=false 192.168.122.55:5000/api3-202307534
```

## Ejecutar contenedor de la API3

La vm2 esta dedicada exclusivamente a la api 3, no hay conflicto de puertos entonces se puede usar el 8080.
Entonces levantamos el contenedor en segundo plano con -d

```
podman run -d -p 8080:8080 --tls-verify=false --name api3 192.168.122.55:5000/api3-202307534
```

## Verificar si el contenedor se ejecuta de forma correcta
```
podman ps
curl http://localhost:8080/health
```

![alt text](image-8.png)

# Probar comunicacion Cruzada

Desde la maquina principal o Host en terminar verificar que funcionen las conexiones
Recordar que API 1 en VM1 usa puerto 8081 y API 2 usa puerto 8082
Recordar que API 3 en VM2 usa puerto 8080

## Prueba VM1, api 1 y api 2
```
curl http://localhost:8081/health
curl http://localhost:8082/health
```
![alt text](image-9.png)


## Prueba VM2, api 3
```
curl http://localhost:8080/health
```
![alt text](image-10.png)

## Prueba API 1 Comunicacion con api 2 y api 3
```
curl http://192.168.122.9:8081/api1/202307534/call-api2
curl http://192.168.122.9:8081/api1/202307534/call-api3
```

## Prueba API 2 Comunicacion con api 1 y api 3
```
curl http://192.168.122.9:8082/api2/202307534/call-api1
curl http://192.168.122.9:8082/api2/202307534/call-api3
```

## Prueba API 3 Comunicacion con api 1 y api 2

curl http://192.168.122.17:8080/api3/202307534/call-api1
curl http://192.168.122.17:8080/api3/202307534/call-api2
