virsh list --all

VM1
sudo ctr namespace ls
sudo systemctl status containerd
docker info

VM2
podman info
docker info

VM3
docker info

VM1
sudo ctr -n default containers ls
curl http://localhost:8081/health
curl http://localhost:8082/health
sudo ctr -n default images ls

VM2
podman ps
curl http://localhost:8080/health
podman images

VM3
docker ps
curl http://localhost:8080/health
docker images
curl http://192.168.122.55:5000/v2/_catalog

