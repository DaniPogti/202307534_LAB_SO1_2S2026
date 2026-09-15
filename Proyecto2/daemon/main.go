package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/cilium/ebpf/rlimit"
)

func main() {
	// eBPF requiere remover el límite de memoria RAM bloqueable del SO
	if err := rlimit.RemoveMemlock(); err != nil {
		log.Printf("Advertencia rlimit: %v", err)
	}

	fmt.Println("=== Iniciando Daemon de Gestión de Contenedores ===")

	// Levantar Docker Compose (Grafana y Valkey)
	iniciarInfraestructura()

	// Cargar Módulo de Kernel
	cargarModulo()

	// Crear el Cronjob en el Sistema Operativo
	crearCronjob()

	fmt.Println("=== Inicialización Completada ===")

	// Conectar a Valkey
	conectarValkey()

	// Iniciar eBPF (Espia del Kernel)
	IniciarEBPF()

	// Iniciar el Cerebro Asesino en un hilo (Background)
	go LoopMonitor()

	// Apagado Seguro (Graceful Shutdown)
	// esperando hasta que se presione Ctrl+C
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n\n=== APAGANDO DAEMON DE FORMA SEGURA ===")
	fmt.Println("-> Limpiando Cronjob...")
	exec.Command("sudo", "rm", "-f", "/etc/cron.d/proyecto2_cron").Run()
	
	fmt.Println("-> Descargando Módulo de Kernel...")
	exec.Command("sudo", "rmmod", "modulo_telemetria").Run()
	
	fmt.Println("¡Sistema limpio y apagado!")
	os.Exit(0)
}

// Función para levantar la infraestructura usando docker-compose
func iniciarInfraestructura() {
	fmt.Println("-> Levantando Valkey y Grafana...")
	// La carpeta superior a daemon es donde está el docker-compose.yml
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
	
	// rutas absolutas para evitar problemas con sudo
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
	// Escribor el Cronjob real en el SO
	cronContent := fmt.Sprintf("PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin\n*/2 * * * * root %s\n", scriptPath)
	cmd := exec.Command("sudo", "sh", "-c", fmt.Sprintf("echo '%s' > /etc/cron.d/proyecto2_cron", cronContent))
	err = cmd.Run()
	if err != nil {
		log.Printf("Advertencia: No se pudo configurar el cronjob: %v", err)
	} else {
		fmt.Println("   - Archivo oficial de Cronjob inyectado en Linux (/etc/cron.d/).")
	}

	// Cron Interno de Respaldo (Fallback)
	go func() {
		fmt.Println("\n[CRONJOB DAEMON] -> ¡Inyección Inicial! Creando contenedores de prueba...")
		out, err := exec.Command("bash", scriptPath).CombinedOutput()
		if err != nil {
			fmt.Printf("[CRONJOB ERROR] Falló la inyección inicial: %v\nOutput: %s\n", err, string(out))
		} else {
			fmt.Println("[CRONJOB EXITO] Contenedores iniciales inyectados.")
		}

		ticker := time.NewTicker(2 * time.Minute)
		for range ticker.C {
			fmt.Println("\n[CRONJOB DAEMON] -> ¡Despertando! Ejecutando creación masiva de contenedores...")
			out, err := exec.Command("bash", scriptPath).CombinedOutput()
			if err != nil {
				fmt.Printf("[CRONJOB ERROR] Falló la inyección periódica: %v\nOutput: %s\n", err, string(out))
			} else {
				fmt.Println("[CRONJOB EXITO] Contenedores periódicos inyectados.")
			}
		}
	}()
}
