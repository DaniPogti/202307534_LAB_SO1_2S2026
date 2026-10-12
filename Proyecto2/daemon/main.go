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
	
	user := os.Getenv("SUDO_USER")
	if user == "" {
		user = "root"
	}
	exec.Command("sh", "-c", fmt.Sprintf("crontab -u %s -l | grep -v 'crear_contenedores.sh' | crontab -u %s -", user, user)).Run()
	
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

	// Inyectamos el Cronjob en el crontab tradicional
	cronLine := fmt.Sprintf("*/2 * * * * %s", scriptPath)
	
	// obtener el usuario original (portillo) para no inyectarlo en el root
	user := os.Getenv("SUDO_USER")
	if user == "" {
		user = "root"
	}

	// Comando bash para agregar la línea al crontab del usuario
	cmdString := fmt.Sprintf("(crontab -u %s -l 2>/dev/null; echo \"%s\") | crontab -u %s -", user, cronLine, user)
	cmd := exec.Command("sh", "-c", cmdString)
	err = cmd.Run()
	
	if err != nil {
		log.Printf("Advertencia: No se pudo configurar el crontab: %v", err)
	} else {
		fmt.Printf("   - Cronjob oficial inyectado en el crontab del usuario %s.\n", user)
	}

	// Cron Interno de Respaldo (Fallback)
	go func() {
		fmt.Println("\n[CRONJOB DAEMON] -> ¡Inyección Inicial! Creando contenedores de prueba...")
		out, err := exec.Command("bash", scriptPath).CombinedOutput()
		if err != nil {
			fmt.Printf("[CRONJOB ERROR] Falló la inyección inicial: %v\nOutput: %s\n", err, string(out))
		} else {
			fmt.Printf("%s\n[CRONJOB EXITO] Contenedores iniciales inyectados.\n", string(out))
		}

		ticker := time.NewTicker(2 * time.Minute)
		for range ticker.C {
			fmt.Println("\n[CRONJOB DAEMON] -> ¡Despertando! Ejecutando creación masiva de contenedores...")
			out, err := exec.Command("bash", scriptPath).CombinedOutput()
			if err != nil {
				fmt.Printf("[CRONJOB ERROR] Falló la inyección periódica: %v\nOutput: %s\n", err, string(out))
			} else {
				fmt.Printf("%s\n[CRONJOB EXITO] Contenedores periódicos inyectados.\n", string(out))
			}
		}
	}()
}
