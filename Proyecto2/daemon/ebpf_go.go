package main
// Carga los archivos .o se engancha a la función sys_kill del sistema operativo usando 
// un Tracepoint, y se queda escuchando el Ring Buffer y cuando recibe un evento avisa
import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"

	"github.com/cilium/ebpf/link"
	"github.com/cilium/ebpf/ringbuf"
)

// IniciarEBPF carga el archivo .o generado por bpf2go y empieza a escuchar eventos
func IniciarEBPF() {
	fmt.Println("-> Iniciando Sonda eBPF para escuchar asesinatos (sys_kill)...")

	// Cargar el código compilado del kernel a Go
	var objs bpfObjects
	if err := loadBpfObjects(&objs, nil); err != nil {
		log.Fatalf("Error cargando objetos eBPF (¿Corriste bpf2go?): %v", err)
	}
	// deja los objetos cargados, no hace defer Close para que siga corriendo

	// Enganchar la función al Tracepoint sys_enter_kill del SO
	tp, err := link.Tracepoint("syscalls", "sys_enter_kill", objs.TraceKill, nil)
	if err != nil {
		log.Fatalf("Error abriendo tracepoint: %v", err)
	}
	// No hacemos defer Close para que se quede escuchando en background

	// Abrir el Ring Buffer para recibir los eventos
	rd, err := ringbuf.NewReader(objs.KillEvents)
	if err != nil {
		log.Fatalf("Error abriendo ringbuf reader: %v", err)
	}

	fmt.Println("-> eBPF Escuchando eventos con éxito")

	// Goroutine hilo para leer eventos infinitamente
	go func() {
		for {
			record, err := rd.Read()
			if err != nil {
				log.Printf("Error leyendo del ring buffer: %v", err)
				continue
			}

			// Parsear la data cruda del kernel hacia nuestra estructura Go
			var event bpfKillEvent
			if err := binary.Read(bytes.NewBuffer(record.RawSample), binary.LittleEndian, &event); err != nil {
				log.Printf("Error parseando el evento eBPF: %v", err)
				continue
			}

			// Filtrar solo las señales SIGKILL (9) o SIGTERM (15)
			if event.Signal == 9 || event.Signal == 15 {
				logMsg := fmt.Sprintf("[eBPF CONFIRMACIÓN] Proceso emisor (PID: %d) asesinó al objetivo (PID: %d) con Señal %d", 
					event.SenderPid, event.TargetPid, event.Signal)
				
				fmt.Println(logMsg)
				
				// Guardamos en Base de Datos para que Grafana lo lea
				GuardarLog(logMsg)
			}
		}
	}()

	// deja que los objetos vivan en background (se limpiarán al cerrar el programa principal)
	_ = tp
}

