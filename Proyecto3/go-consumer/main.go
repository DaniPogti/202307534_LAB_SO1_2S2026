package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "os"
    "os/signal"
    "syscall"

    amqp "github.com/rabbitmq/amqp091-go"
    "github.com/redis/go-redis/v9"
)

type WarReport struct {
    Country         string `json:"country"`
    WarplanesInAir  int32  `json:"warplanes_in_air"`
    WarshipsInWater int32  `json:"warships_in_water"`
    Timestamp       string `json:"timestamp"`
}

func main() {
    fmt.Println("Iniciando Consumidor en Go...")
    ctx := context.Background()

    // 1. Conectar a Valkey
    rdb := redis.NewClient(&redis.Options{
        Addr:     "valkey-service:6379",
        Password: "", 
        DB:       0,  
    })

    if err := rdb.Ping(ctx).Err(); err != nil {
        log.Fatalf("Error conectando a Valkey: %v", err)
    }
    fmt.Println("Conectado a Valkey exitosamente")

    // 2. Conectar a RabbitMQ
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

    q, err := ch.QueueDeclare("war_reports", false, false, false, false, nil)
    if err != nil {
        log.Fatalf("Error declarando la cola: %v", err)
    }

    msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
    if err != nil {
        log.Fatalf("Error registrando consumidor: %v", err)
    }

    forever := make(chan os.Signal, 1)
    signal.Notify(forever, syscall.SIGINT, syscall.SIGTERM)

    // 3. Procesar y guardar en Valkey
    go func() {
        for d := range msgs {
            var report WarReport
            if err := json.Unmarshal(d.Body, &report); err != nil {
                continue
            }
            
            // Guardamos el JSON crudo en la lista 'war_reports_data'
            err := rdb.RPush(ctx, "war_reports_data", d.Body).Err()
            if err != nil {
                log.Printf("Error guardando en Valkey: %v", err)
            } else {
                fmt.Printf("Guardado en BD - País: %s\n", report.Country)
            }
        }
    }()

    fmt.Println(" [*] Esperando reportes bélicos y guardando en BD...")
    <-forever
}