package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	fmt.Println("=== Iniciando Daemon de Gestión de Contenedores ===")

	// Levantar Docker Compose (Grafana y Valkey)
	iniciarInfraestructura()

	// Cargar Módulo de Kernel
	cargarModulo()

	// Crear el Cronjob en el Sistema Operativo
	crearCronjob()

	fmt.Println("=== Bloque Inicial Completado ===")
}

// Función para levantar la infraestructura usando docker-compose
func iniciarInfraestructura() {
	fmt.Println("-> Levantando Valkey y Grafana...")
	// La carpeta superior a 'daemon' es donde está el docker-compose.yml
	cmd := exec.Command("docker-compose", "up", "-d")
	cmd.Dir = "../"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err != nil {
		log.Printf("Advertencia al levantar Docker Compose: %v\n", err)
	}
}

// Función para cargar el archivo .ko en el kernel
func cargarModulo() {
	fmt.Println("-> Cargando Módulo de Kernel (Fase 2)...")
	
	// Usamos rutas absolutas para evitar problemas con sudo
	moduloPath, err := filepath.Abs("../modulo/modulo_telemetria.ko")
	if err != nil {
		log.Printf("Error calculando ruta: %v\n", err)
		return
	}
	
	// rmmod primero por si se había quedado trabado de pruebas anteriores
	exec.Command("sudo", "rmmod", "modulo_telemetria").Run()
	
	cmd := exec.Command("sudo", "insmod", moduloPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err != nil {
		log.Printf("Error al cargar el módulo (¿Falta firmar o hacer make?): %v\n", err)
	} else {
		fmt.Println("Módulo cargado exitosamente.")
	}
}

// Función para inyectar nuestro script de crear contenedores en el cron del sistema
func crearCronjob() {
	fmt.Println("-> Configurando Cronjob en el SO (Fase 1)...")
	
	// Obtenemos la ruta absoluta de tu script
	scriptPath, err := filepath.Abs("../crear_contenedores.sh")
	if err != nil {
		log.Fatal(err)
	}

	// El formato cron: "*/2 * * * *" significa cada 2 minutos
	// Ejecutado como root mandando a llamar a tu script
	cronContent := fmt.Sprintf("*/2 * * * * root %s\n", scriptPath)
	
	// Escribimos directamente en la carpeta /etc/cron.d/ de Linux
	cmd := exec.Command("sudo", "sh", "-c", fmt.Sprintf("echo '%s' > /etc/cron.d/proyecto2_cron", cronContent))
	err = cmd.Run()
	if err != nil {
		log.Printf("Error al crear el cronjob: %v\n", err)
	} else {
		fmt.Println("Cronjob configurado (se ejecutará cada 2 min).")
	}
}

