package main

import (
    "encoding/json"
    "fmt"
    "log"
    "os"
    "os/signal"
    "syscall"

    amqp "github.com/rabbitmq/amqp091-go"
)

// Estructura idéntica a la que envía Rust
type WarReport struct {
    Country         string `json:"country"`
    WarplanesInAir  int32  `json:"warplanes_in_air"`
    WarshipsInWater int32  `json:"warships_in_water"`
    Timestamp       string `json:"timestamp"`
}

func main() {
    fmt.Println("Iniciando Consumidor en Go...")

    // Conectar al servicio interno de RabbitMQ en Kubernetes
    conn, err := amqp.Dial("amqp://admin:admin123@rabbitmq-service:5672/")
    if err != nil {
        log.Fatalf("Error conectando a RabbitMQ: %v", err)
    }
    defer conn.Close()

    ch, err := conn.Channel()
    if err != nil {
        log.Fatalf("Error abriendo canal: %v", err)
    }
    defer ch.Close()

    // Asegurar que la cola 'war_reports' existe
    q, err := ch.QueueDeclare(
        "war_reports", // nombre
        false,         // durable
        false,         // eliminar al desusar
        false,         // exclusiva
        false,         // no-wait
        nil,           // argumentos
    )
    if err != nil {
        log.Fatalf("Error declarando la cola: %v", err)
    }

    // Suscribirse a la cola para consumir mensajes
    msgs, err := ch.Consume(
        q.Name, // cola
        "",     // consumidor
        true,   // auto-ack (marca como leído automáticamente)
        false,  // exclusiva
        false,  // no-local
        false,  // no-wait
        nil,    // argumentos
    )
    if err != nil {
        log.Fatalf("Error registrando el consumidor: %v", err)
    }

    // Canal para mantener el contenedor corriendo infinitamente
    forever := make(chan os.Signal, 1)
    signal.Notify(forever, syscall.SIGINT, syscall.SIGTERM)

    // Goroutine que procesa los mensajes en segundo plano
    go func() {
        for d := range msgs {
            var report WarReport
            err := json.Unmarshal(d.Body, &report)
            if err != nil {
                log.Printf("Error decodificando JSON: %s", err)
                continue
            }
            fmt.Printf("Desencolado - País: %s | Aviones: %d | Barcos: %d\n", report.Country, report.WarplanesInAir, report.WarshipsInWater)

            // Aquí se va inyectar el código de Valkey 
        }
    }()

    fmt.Println(" [*] Esperando reportes bélicos. Para salir presiona CTRL+C")
    <-forever
    fmt.Println("Apagando consumidor...")
}