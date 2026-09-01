#!/bin/bash

# Se ejecuta por cronjob cada 2 minutos

echo "[$(date)] Iniciando despliegue de contenedores de prueba..."

# Despliaga contenedores aleatorios con diferentes perfiles de consumo de recursos en este caso 5 contenedores en 3 categorias
for i in {1..5}; do
    # Seleccionar un índice aleatorio 0 1 2
    INDEX=$(($RANDOM % 3))
    
    echo "Lanzando contenedor $i/5..."
    
    if [ $INDEX -eq 0 ]; then
        # Alto Consumo RAM (roldyoran/go-client consume mucha ram)
        docker run -d --rm --name alto_ram_$RANDOM roldyoran/go-client
    elif [ $INDEX -eq 1 ]; then
        # Alto Consumo CPU (alpine calculando 2^20 | bc en un ciclo infinito consume mucho CPU)
        docker run -d --rm --name alto_cpu_$RANDOM alpine sh -c 'while true; do echo "2^20" | bc > /dev/null; sleep 2; done'
    else
        # Bajo Consumo RAM y CPU (alpine sleep 240 consume muy poco)
        docker run -d --rm --name bajo_consumo_$RANDOM alpine sleep 240
    fi
done

# Contenedor intruso, imagen personalizada que hace de ataque y lectura a archivos sensibles
echo " Lanzando contenedor intruso >:) "
docker run -d --rm --name contenedor_intruso_$RANDOM alpine sh -c 'cat /etc/passwd > /dev/null; sleep 240'

echo "[$(date)] Despliegue finalizado"
