package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
)

type WarReport struct {
	Country         string `json:"country"`
	WarplanesInAir  int32  `json:"warplanes_in_air"`
	WarshipsInWater int32  `json:"warships_in_water"`
	Timestamp       string `json:"timestamp"`
}

const AssignedCountry = "CHN" // Carnet 202307534 -> termina en 4 (4,5 = CHN)

func updateStatsInValkey(ctx context.Context, rdb *redis.Client, report WarReport, rawBody []byte) {
	country := strings.ToUpper(strings.TrimSpace(report.Country))
	if country == "" {
		country = AssignedCountry
	}
	planes := int64(report.WarplanesInAir)
	ships := int64(report.WarshipsInWater)

	// 1. Mantener lista cruda original para compatibilidad total
	_ = rdb.RPush(ctx, "war_reports_data", rawBody).Err()

	// 2. Identificadores fijos del carnet y país asignado
	_ = rdb.Set(ctx, "assigned_country", AssignedCountry, 0).Err()
	_ = rdb.Set(ctx, "carnet", "202307534", 0).Err()

	// 3. Valor máximo y mínimo general de aviones en aire
	maxPlanesStr, err := rdb.Get(ctx, "max_warplanes").Result()
	if err == redis.Nil {
		_ = rdb.Set(ctx, "max_warplanes", planes, 0).Err()
	} else if maxPlanes, errConv := strconv.ParseInt(maxPlanesStr, 10, 64); errConv == nil && planes > maxPlanes {
		_ = rdb.Set(ctx, "max_warplanes", planes, 0).Err()
	}

	minPlanesStr, err := rdb.Get(ctx, "min_warplanes").Result()
	if err == redis.Nil {
		_ = rdb.Set(ctx, "min_warplanes", planes, 0).Err()
	} else if minPlanes, errConv := strconv.ParseInt(minPlanesStr, 10, 64); errConv == nil && planes < minPlanes {
		_ = rdb.Set(ctx, "min_warplanes", planes, 0).Err()
	}

	// 4. Valor máximo y mínimo general de barcos en mar
	maxShipsStr, err := rdb.Get(ctx, "max_warships").Result()
	if err == redis.Nil {
		_ = rdb.Set(ctx, "max_warships", ships, 0).Err()
	} else if maxShips, errConv := strconv.ParseInt(maxShipsStr, 10, 64); errConv == nil && ships > maxShips {
		_ = rdb.Set(ctx, "max_warships", ships, 0).Err()
	}

	minShipsStr, err := rdb.Get(ctx, "min_warships").Result()
	if err == redis.Nil {
		_ = rdb.Set(ctx, "min_warships", ships, 0).Err()
	} else if minShips, errConv := strconv.ParseInt(minShipsStr, 10, 64); errConv == nil && ships < minShips {
		_ = rdb.Set(ctx, "min_warships", ships, 0).Err()
	}

	// 5. Top 5 de países con más aviones en aire y más barcos en mar (Sorted Sets)
	_ = rdb.ZIncrBy(ctx, "top_warplanes", float64(planes), country).Err()
	_ = rdb.ZIncrBy(ctx, "top_warships", float64(ships), country).Err()

	// 6. Moda de aviones en aire y Moda de barcos en mar
	planeKey := strconv.FormatInt(planes, 10)
	shipKey := strconv.FormatInt(ships, 10)
	_ = rdb.ZIncrBy(ctx, "freq_warplanes", 1, planeKey).Err()
	_ = rdb.ZIncrBy(ctx, "freq_warships", 1, shipKey).Err()

	if topPlaneMode, err := rdb.ZRevRange(ctx, "freq_warplanes", 0, 0).Result(); err == nil && len(topPlaneMode) > 0 {
		_ = rdb.Set(ctx, "mode_warplanes", topPlaneMode[0], 0).Err()
	}
	if topShipMode, err := rdb.ZRevRange(ctx, "freq_warships", 0, 0).Result(); err == nil && len(topShipMode) > 0 {
		_ = rdb.Set(ctx, "mode_warships", topShipMode[0], 0).Err()
	}

	// 7. Contador de reportes por país y específico para el país asignado (CHN)
	_ = rdb.Incr(ctx, "reports_count:"+country).Err()
	if country == AssignedCountry {
		_ = rdb.Incr(ctx, "total_reports_chn").Err()
		_ = rdb.Set(ctx, "chn_warplanes", planes, 0).Err()
		_ = rdb.Set(ctx, "chn_warships", ships, 0).Err()

		// 8. Serie temporal del país asignado (CHN) mediante Redis Stream (nativo en Grafana Redis Datasource)
		_ = rdb.XAdd(ctx, &redis.XAddArgs{
			Stream: "stream:CHN",
			MaxLen: 200,
			Approx: true,
			Values: map[string]interface{}{
				"aviones": planes,
				"barcos":  ships,
			},
		}).Err()
	}
}

func main() {
	fmt.Println("Iniciando Consumidor en Go (RabbitMQ -> Valkey)...")
	ctx := context.Background()

	valkeyAddr := os.Getenv("VALKEY_ADDR")
	if valkeyAddr == "" {
		valkeyAddr = "valkey-service:6379"
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     valkeyAddr,
		Password: "",
		DB:       0,
	})

	for {
		if err := rdb.Ping(ctx).Err(); err != nil {
			log.Printf("Esperando a Valkey en %s: %v", valkeyAddr, err)
			time.Sleep(2 * time.Second)
			continue
		}
		break
	}
	fmt.Println("Conectado a Valkey exitosamente")

	// Inicializar llaves base para que el Dashboard en Grafana nunca muestre N/A al arrancar
	_ = rdb.SetNX(ctx, "assigned_country", AssignedCountry, 0).Err()
	_ = rdb.SetNX(ctx, "carnet", "202307534", 0).Err()
	_ = rdb.SetNX(ctx, "total_reports_chn", 0, 0).Err()

	amqpURL := os.Getenv("RABBITMQ_URL")
	if amqpURL == "" {
		amqpURL = "amqp://admin:admin123@rabbitmq-service:5672/"
	}

	var conn *amqp.Connection
	var err error
	for {
		conn, err = amqp.Dial(amqpURL)
		if err != nil {
			log.Printf("Esperando a RabbitMQ en %s: %v", amqpURL, err)
			time.Sleep(2 * time.Second)
			continue
		}
		break
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Error abriendo canal RabbitMQ: %v", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare("war_reports", false, false, false, false, nil)
	if err != nil {
		log.Fatalf("Error declarando la cola war_reports: %v", err)
	}

	msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Error registrando consumidor: %v", err)
	}

	forever := make(chan os.Signal, 1)
	signal.Notify(forever, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for d := range msgs {
			var report WarReport
			if err := json.Unmarshal(d.Body, &report); err != nil {
				log.Printf("Error decodificando JSON: %v", err)
				continue
			}

			updateStatsInValkey(ctx, rdb, report, d.Body)
			fmt.Printf("Procesado y guardado en Valkey -> País: %s | Aviones: %d | Barcos: %d\n",
				strings.ToUpper(report.Country), report.WarplanesInAir, report.WarshipsInWater)
		}
	}()

	fmt.Println(" [*] Esperando reportes bélicos desde RabbitMQ y actualizando métricas en Valkey...")
	<-forever
}
