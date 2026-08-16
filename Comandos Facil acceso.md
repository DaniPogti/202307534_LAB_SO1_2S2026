## Conectar ssh vm1
### ssh vm1@192.168.122.9 

## Conectar ssh vm2
### ssh vm2@192.168.122.17 

## Conectar ssh vm3
### ssh vm3@192.168.122.55

## Terminar conexion ssh
### sudo poweroff

## Costruir imagenes Docker
### docker build -t api#-carnet .
### docker build -t api1-2023077534

## Levantar zot en VM3

### docker run -d -p 5000:5000 --name zot-registry ghcr.io/project-zot/zot-linux-amd64:latest

### por defecto Docker pide que los registros de las iamgenes usen https. pero zot esta corriendo local en la vm3
### usando el mismo de http plano, entonces le tengo que decir ubuntu que confie en el.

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