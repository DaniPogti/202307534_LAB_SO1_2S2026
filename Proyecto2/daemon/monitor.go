package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// LoopMonitor es el cerebro del Daemon. Se ejecuta cada 20 60 segundos
func LoopMonitor() {
	fmt.Println("-> Iniciando Cerebro Asesino (Loop de 20s)...")
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		fmt.Println("\n--- [INICIO DE ANALISIS DE CONTENEDORES] ---")
		
		// Obtener la lista de contenedores actuales desde Docker
		// Devuelve algo como alto_cpu_1234\n bajo_consumo_5678
		out, err := exec.Command("docker", "ps", "--format", "{{.Names}}").Output()
		if err != nil {
			log.Printf("Error consultando docker ps: %v", err)
			continue
		}
		
		nombresContenedores := strings.Split(strings.TrimSpace(string(out)), "\n")
		
		var altoConsumo []string
		var bajoConsumo []string

		// Clasificar los contenedores (ignorando valkey y grafana)
		for _, nombre := range nombresContenedores {
			if nombre == "" || nombre == "valkey_db" || nombre == "grafana_dashboard" {
				continue
			}

			// Si es un intruso, lo matamos inmediatamente
			if strings.Contains(nombre, "intruso") {
				fmt.Printf("[¡ALERTA!] Contenedor intruso detectado (%s). Asesinando...\n", nombre)
				matarContenedor(nombre)
				continue
			}

			if strings.Contains(nombre, "alto") {
				altoConsumo = append(altoConsumo, nombre)
			} else if strings.Contains(nombre, "bajo") {
				bajoConsumo = append(bajoConsumo, nombre)
			}
		}

		// Aplicar reglas de negocio (Limpiar excesos)
		// Restricción: Máximo 2 de Alto Consumo
		if len(altoConsumo) > 2 {
			exceso := len(altoConsumo) - 2
			fmt.Printf("Exceso de Alto Consumo detectado. Hay %d, eliminando %d...\n", len(altoConsumo), exceso)
			for i := 0; i < exceso; i++ {
				matarContenedor(altoConsumo[i]) // aquí ordena por consumo desde /proc
			}
		} else {
			fmt.Printf("Contenedores de Alto Consumo estables: %d/2\n", len(altoConsumo))
		}

		// Restricción: Máximo 3 de Bajo Consumo
		if len(bajoConsumo) > 3 {
			exceso := len(bajoConsumo) - 3
			fmt.Printf("Exceso de Bajo Consumo detectado. Hay %d, eliminando %d...\n", len(bajoConsumo), exceso)
			for i := 0; i < exceso; i++ {
				matarContenedor(bajoConsumo[i])
			}
		} else {
			fmt.Printf("Contenedores de Bajo Consumo estables: %d/3\n", len(bajoConsumo))
		}

		// Leer el archivo /proc/continfo_pr2_so1_202307534 (El modulo Fase 2)
		procData, err := os.ReadFile("/proc/continfo_pr2_so1_202307534")
		if err == nil {
			lineas := strings.Split(string(procData), "\n")
			var total, libre, uso string

			// Limpiamos los ránkings viejos en Valkey para no acumular basura
			if valkeyClient != nil {
				valkeyClient.Del(ctx, "ranking:ram", "ranking:cpu")
			}

			// Parsear línea por línea
			for _, linea := range lineas {
				linea = strings.TrimSpace(linea) // LIMPIEZA MAGISTRAL: Quita los espacios invisibles

				if strings.HasPrefix(linea, "Total_RAM_MB:") {
					total = strings.Split(linea, ":")[1]
					total = strings.TrimSpace(total) // Aseguramos que el número venga limpio
				} else if strings.HasPrefix(linea, "Free_RAM_MB:") {
					libre = strings.Split(linea, ":")[1]
					libre = strings.TrimSpace(libre)
				} else if strings.HasPrefix(linea, "Used_RAM_MB:") {
					uso = strings.Split(linea, ":")[1]
					uso = strings.TrimSpace(uso)
				} else if strings.Contains(linea, ",") { // Es una línea de CSV (PID, Nombre...)
					partes := strings.Split(linea, ",")
					if len(partes) >= 6 && partes[0] != "PID" {
						pid := partes[0]
						nombre := partes[1]
						ram_kb, _ := strconv.ParseFloat(partes[3], 64)
						cpu_diff, _ := strconv.ParseFloat(partes[5], 64)

						// Guardar en el Top de Valkey (Fase 5)
						GuardarTopProceso(pid, nombre, ram_kb, cpu_diff)
					}
				}
			}
			// Enviar las métricas globales a Valkey
			GuardarMetricasRAM(total, libre, uso)
			fmt.Println("   - ¡Métricas de /proc extraídas y enviadas a Valkey para Grafana!")
		} else {
			log.Printf("Fallo al leer /proc: %v", err)
		}
		
		fmt.Println("--- [FIN DEL ANÁLISIS] ---")
	}
}

func matarContenedor(nombre string) {
	// eBPF interceptará este comando internamente a nivel de sistema operativo
	err := exec.Command("docker", "kill", nombre).Run()
	if err != nil {
		log.Printf("Fallo al asesinar contenedor %s: %v\n", nombre, err)
	}
}

