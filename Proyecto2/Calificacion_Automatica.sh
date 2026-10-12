#!/bin/bash

# Función para imprimir separadores bonitos
imprimir_titulo() {
    echo ""
    echo "=========================================================="
    echo " $1 "
    echo "=========================================================="
}

pausa() {
    echo ""
    read -p ">>> Presiona [ENTER] para continuar a la siguiente prueba..."
}

clear
echo "Iniciando Auditoría Automatizada - Proyecto 2"
pausa

imprimir_titulo "VUELTA 1 - Módulo de Kernel"
echo "\$ lsmod | grep modulo_telemetria"
lsmod | grep modulo_telemetria
pausa

echo "\$ cat /proc/continfo_pr2_so1_202307534"
cat /proc/continfo_pr2_so1_202307534
pausa

imprimir_titulo "VUELTA 2 - Cronjob y Restricciones"
echo "\$ docker ps --format 'table {{.ID}}\t{{.Names}}\t{{.Status}}'"
docker ps --format "table {{.ID}}\t{{.Names}}\t{{.Status}}"
pausa

echo "\$ crontab -l"
crontab -l
pausa

echo "--- DEMOSTRACIÓN DE CRUCE DE DATOS (DOCKER VS KERNEL) ---"
# Obtener un contenedor aleatorio (que no sea grafana ni valkey)
CONTENEDOR_AZAR=$(docker ps --format '{{.Names}}' | grep -v 'grafana_dashboard\|valkey_db' | shuf -n 1)

if [ -z "$CONTENEDOR_AZAR" ]; then
    echo "No se encontraron contenedores de prueba vivos. Espera a que el cronjob los cree."
else
    echo "Contenedor seleccionado automáticamente al azar: $CONTENEDOR_AZAR"
    
    echo "\$ docker inspect -f '{{.State.Pid}}' $CONTENEDOR_AZAR"
    PID_REAL=$(docker inspect -f '{{.State.Pid}}' $CONTENEDOR_AZAR)
    echo "PID devuelto por Docker: $PID_REAL"
    
    echo ""
    echo "\$ cat /proc/continfo_pr2_so1_202307534 | grep $PID_REAL"
    echo "Resultado extraído de las entrañas del Kernel:"
    cat /proc/continfo_pr2_so1_202307534 | grep $PID_REAL
fi
pausa

imprimir_titulo "VUELTA 3 - Daemon GO + Valkey"
echo "\$ ps aux | grep daemon_app"
ps aux | grep daemon_app | grep -v "grep"
pausa

echo "\$ docker exec -it valkey_db redis-cli KEYS '*'"
docker exec -it valkey_db redis-cli KEYS '*'
pausa

echo "\$ docker exec -it valkey_db redis-cli HGETALL metricas:ram_global"
docker exec -it valkey_db redis-cli HGETALL metricas:ram_global
pausa

echo "\$ docker exec -it valkey_db redis-cli --raw GET total_asesinatos_ebpf"
docker exec -it valkey_db redis-cli --raw GET total_asesinatos_ebpf
pausa

imprimir_titulo "VUELTA 4 - Prueba de eBPF (Asesinato Manual)"
CONTENEDOR_MATAR=$(docker ps --format '{{.Names}}' | grep -v 'grafana_dashboard\|valkey_db' | shuf -n 1)

if [ -z "$CONTENEDOR_MATAR" ]; then
    echo "No hay contenedores vivos para matar."
else
    echo "El script asesinará automáticamente a: $CONTENEDOR_MATAR"
    echo "\$ docker kill $CONTENEDOR_MATAR"
    docker kill $CONTENEDOR_MATAR
    
    echo ""
    echo ">>> REVISA LA CONSOLA DE TU DAEMON EN GO AHORA MISMO PARA VER LA CONFIRMACIÓN DE eBPF <<<"
    echo ""
    pausa
    
    echo "Comprobando que el asesinato llegó a la base de datos Valkey:"
    echo "\$ docker exec -it valkey_db redis-cli --raw ZRANGE historial_asesinatos -1 -1"
    docker exec -it valkey_db redis-cli --raw ZRANGE historial_asesinatos -1 -1
fi

imprimir_titulo "FIN DE LA AUDITORÍA POR CONSOLA"
echo "Abre tu navegador en http://localhost:3000 (Vuelta 5) y tus PDFs (Vuelta 6)."
echo "¡Felicidades por tu 100!"
echo ""
