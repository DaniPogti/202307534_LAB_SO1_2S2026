package main
// Se encarga de conectarse al puerto 6379 y tiene una función GuardarLog() 
// que inserta un mensaje en la base de datos cuando muere un contenedor
import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()
var valkeyClient *redis.Client

func conectarValkey() {
	valkeyClient = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Puerto donde corre Valkey
		Password: "",               // Sin contraseña
		DB:       0,                // Base de datos por defecto
	})

	_, err := valkeyClient.Ping(ctx).Result()
	if err != nil {
		log.Printf("Advertencia: No se pudo conectar a Valkey: %v\n", err)
	} else {
		fmt.Println("-> Conectado exitosamente a la base de datos Valkey.")
	}
}

// GuardarLog almacena un evento de eBPF en la base de datos
func GuardarLog(mensaje string) {
	if valkeyClient != nil {
		// Se usa el reloj del sistema como Score para que Grafana pueda ordenarlos por fecha
		score := float64(time.Now().UnixNano())
		err := valkeyClient.ZAdd(ctx, "historial_asesinatos", redis.Z{Score: score, Member: mensaje}).Err()
		
		if err != nil {
			log.Printf("Error guardando log en Valkey: %v", err)
		}
		// Aumentamos un contador global para Grafana
		valkeyClient.Incr(ctx, "total_asesinatos_ebpf")
	}
}

// GuardarMetricasRAM guarda el estado de la RAM Global
func GuardarMetricasRAM(total, libre, uso string) {
	if valkeyClient != nil {
		valkeyClient.HSet(ctx, "metricas:ram_global", "total", total, "libre", libre, "uso", uso)
	}
}

// GuardarTopProceso guarda procesos en Listas Ordenadas (Sorted Sets) para sacar el Top 5 en Grafana
func GuardarTopProceso(pid string, nombre string, ram float64, cpu float64) {
	if valkeyClient != nil {
		identificador := fmt.Sprintf("%s (%s)", nombre, pid)
		// Guardar en el ranking de RAM
		valkeyClient.ZAdd(ctx, "ranking:ram", redis.Z{Score: ram, Member: identificador})
		// Guardar en el ranking de CPU
		valkeyClient.ZAdd(ctx, "ranking:cpu", redis.Z{Score: cpu, Member: identificador})
	}
}

