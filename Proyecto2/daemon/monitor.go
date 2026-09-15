package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ContenedorStats guarda la información cruzada entre Docker y el Kernel
type ContenedorStats struct {
	Nombre string
	PID    string
	RAM    float64
}

// LoopMonitor es el cerebro del Daemon. Se ejecuta cada 20 segundos.
func LoopMonitor() {
	fmt.Println("-> Iniciando Cerebro Asesino con Ordenamiento (Loop de 20s)")
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		fmt.Println("\n--- [INICIO DE ANÁLISIS DE CONTENEDORES] ---")
		
		// Primero lee el archivo /proc para obtener las métricas actuales del Kernel
		mapaProcesos := make(map[string]float64) // Llave: PID, Valor: RAM en KB
		
		procData, err := os.ReadFile("/proc/continfo_pr2_so1_202307534")
		if err == nil {
			lineas := strings.Split(string(procData), "\n")
			var total, libre, uso string

			// Limpiar basura vieja en Valkey
			if valkeyClient != nil {
				valkeyClient.Del(ctx, "ranking:ram", "ranking:cpu")
			}

			for _, linea := range lineas {
				linea = strings.TrimSpace(linea)
				if strings.HasPrefix(linea, "Total_RAM_MB:") {
					total = strings.TrimSpace(strings.Split(linea, ":")[1])
				} else if strings.HasPrefix(linea, "Free_RAM_MB:") {
					libre = strings.TrimSpace(strings.Split(linea, ":")[1])
				} else if strings.HasPrefix(linea, "Used_RAM_MB:") {
					uso = strings.TrimSpace(strings.Split(linea, ":")[1])
				} else if strings.Contains(linea, ",") {
					partes := strings.Split(linea, ",")
					if len(partes) >= 6 && partes[0] != "PID" {
						pid := partes[0]
						nombre := partes[1]
						ram_kb, _ := strconv.ParseFloat(partes[3], 64)
						cpu_diff, _ := strconv.ParseFloat(partes[5], 64)

						mapaProcesos[pid] = ram_kb // guarda la RAM en el mapa para buscarla rápido despues
						GuardarTopProceso(pid, nombre, ram_kb, cpu_diff)
					}
				}
			}
			GuardarMetricasRAM(total, libre, uso)
		} else {
			log.Printf("Fallo al leer /proc: %v", err)
			continue // Si no se puede leer /proc, no se opera a ciegas
		}

		// Segundo se obtinen los contenedores activos desde Docker
		out, err := exec.Command("docker", "ps", "--format", "{{.Names}}").Output()
		if err != nil {
			continue
		}
		nombresContenedores := strings.Split(strings.TrimSpace(string(out)), "\n")
		
		var altoConsumo []ContenedorStats
		var bajoConsumo []ContenedorStats

		// Tercero cruce de datos de Docker con los PIDs del Kernel
		for _, nombre := range nombresContenedores {
			if nombre == "" || nombre == "valkey_db" || nombre == "grafana_dashboard" {
				continue
			}

			if strings.Contains(nombre, "intruso") {
				fmt.Printf("[¡ALERTA!] Contenedor intruso detectado (%s). Asesinando...\n", nombre)
				matarContenedor(nombre)
				continue
			}

			// Se obtiene el PID real del contenedor en el sistema operativo Host
			pidBytes, _ := exec.Command("docker", "inspect", "-f", "{{.State.Pid}}", nombre).Output()
			pidReal := strings.TrimSpace(string(pidBytes))
			
			// BUsca cuánta RAM consume usando el mapa que lleno con /proc
			ramUsada := mapaProcesos[pidReal]
			
			stats := ContenedorStats{Nombre: nombre, PID: pidReal, RAM: ramUsada}

			if strings.Contains(nombre, "alto") {
				altoConsumo = append(altoConsumo, stats)
			} else if strings.Contains(nombre, "bajo") {
				bajoConsumo = append(bajoConsumo, stats)
			}
		}

		// como cuarto paso se hace el algoritmo de Ordenamiento y Eliminación
		
		// ALTO CONSUMO: ordenar de mayor a menor consumo de RAM.
		sort.Slice(altoConsumo, func(i, j int) bool {
			return altoConsumo[i].RAM > altoConsumo[j].RAM
		})

		if len(altoConsumo) > 2 {
			fmt.Printf("Exceso de Alto Consumo. Hay %d, conservando los 2 más pesados...\n", len(altoConsumo))
			for i := 2; i < len(altoConsumo); i++ {
				fmt.Printf("   -> Eliminando %s (RAM: %.2f KB)\n", altoConsumo[i].Nombre, altoConsumo[i].RAM)
				matarContenedor(altoConsumo[i].Nombre)
			}
		} else {
			fmt.Printf("Contenedores de Alto Consumo estables: %d/2\n", len(altoConsumo))
		}

		// Bajo consumo: ordena de menor a mamyor consumo de RAM.
		sort.Slice(bajoConsumo, func(i, j int) bool {
			return bajoConsumo[i].RAM < bajoConsumo[j].RAM
		})

		if len(bajoConsumo) > 3 {
			fmt.Printf("Exceso de Bajo Consumo. Hay %d, conservando los 3 más ligeros...\n", len(bajoConsumo))
			for i := 3; i < len(bajoConsumo); i++ {
				fmt.Printf("   -> Eliminando %s (RAM: %.2f KB)\n", bajoConsumo[i].Nombre, bajoConsumo[i].RAM)
				matarContenedor(bajoConsumo[i].Nombre)
			}
		} else {
			fmt.Printf("Contenedores de Bajo Consumo estables: %d/3\n", len(bajoConsumo))
		}
		
		fmt.Println("--- [FIN DEL ANÁLISIS] ---")
	}
}

func matarContenedor(nombre string) {
	err := exec.Command("docker", "kill", nombre).Run()
	if err != nil {
		log.Printf("Fallo al asesinar contenedor %s: %v\n", nombre, err)
	}
}
