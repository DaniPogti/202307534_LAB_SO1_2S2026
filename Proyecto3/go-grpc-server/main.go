package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	pb "go-grpc-server/pb"

	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
)

type reportServer struct {
	pb.UnimplementedReportServiceServer
	amqpURL string
	mu      sync.Mutex
	conn    *amqp.Connection
	ch      *amqp.Channel
}

type WarReportPayload struct {
	Country         string `json:"country"`
	WarplanesInAir  int32  `json:"warplanes_in_air"`
	WarshipsInWater int32  `json:"warships_in_water"`
	Timestamp       string `json:"timestamp"`
}

func (s *reportServer) ensureChannel() (*amqp.Channel, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.conn == nil || s.conn.IsClosed() {
		conn, err := amqp.Dial(s.amqpURL)
		if err != nil {
			return nil, fmt.Errorf("error conectando a RabbitMQ: %v", err)
		}
		s.conn = conn
		s.ch = nil
	}

	if s.ch == nil || s.ch.IsClosed() {
		ch, err := s.conn.Channel()
		if err != nil {
			return nil, fmt.Errorf("error creando canal RabbitMQ: %v", err)
		}
		_, err = ch.QueueDeclare(
			"war_reports",
			false, // durable
			false, // delete when unused
			false, // exclusive
			false, // no-wait
			nil,   // arguments
		)
		if err != nil {
			ch.Close()
			return nil, fmt.Errorf("error declarando cola war_reports: %v", err)
		}
		s.ch = ch
	}

	return s.ch, nil
}

func (s *reportServer) publishToRabbitMQ(payload []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.conn == nil || s.conn.IsClosed() || s.ch == nil || s.ch.IsClosed() {
		s.mu.Unlock()
		_, err := s.ensureChannel()
		s.mu.Lock()
		if err != nil {
			return err
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.ch.PublishWithContext(
		ctx,
		"",            // exchange
		"war_reports", // routing key
		false,         // mandatory
		false,         // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        payload,
		},
	)
}

func (s *reportServer) SendReport(ctx context.Context, req *pb.WarReport) (*pb.Reply, error) {
	country := strings.ToUpper(strings.TrimSpace(req.GetCountry()))
	if country == "" {
		country = "CHN"
	}

	fmt.Printf("[Go Deployment 2 - gRPC Server & Writer] Recibido por gRPC -> País: %s, Aviones: %d, Barcos: %d\n",
		country, req.GetWarplanesInAir(), req.GetWarshipsInWater())

	payloadStruct := WarReportPayload{
		Country:         country,
		WarplanesInAir:  req.GetWarplanesInAir(),
		WarshipsInWater: req.GetWarshipsInWater(),
		Timestamp:       req.GetTimestamp(),
	}

	body, err := json.Marshal(payloadStruct)
	if err != nil {
		return nil, fmt.Errorf("error serializando JSON para RabbitMQ: %v", err)
	}

	if err := s.publishToRabbitMQ(body); err != nil {
		log.Printf("Error publicando en RabbitMQ: %v", err)
		return nil, err
	}

	return &pb.Reply{
		Message: fmt.Sprintf("Encolado exitosamente en RabbitMQ (war_reports) por Go Writer [%s]", country),
	}, nil
}

func main() {
	amqpURL := os.Getenv("RABBITMQ_URL")
	if amqpURL == "" {
		amqpURL = "amqp://admin:admin123@rabbitmq-service:5672/"
	}

	srv := &reportServer{amqpURL: amqpURL}
	if _, err := srv.ensureChannel(); err != nil {
		log.Printf("Advertencia inicial conectando a RabbitMQ (se reintentará al recibir tráfico): %v", err)
	} else {
		fmt.Println("Conectado exitosamente a RabbitMQ desde Go Writer (Deployment 2)")
	}

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Error escuchando en puerto 50051: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterReportServiceServer(grpcServer, srv)

	fmt.Println("Iniciando Go Deployment 2 (gRPC Server & RabbitMQ Writer) en puerto :50051...")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Error en servidor gRPC: %v", err)
	}
}

