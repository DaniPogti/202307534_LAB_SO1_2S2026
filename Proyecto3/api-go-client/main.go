package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	pb "api-go-client/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type WarReport struct {
	Country         string `json:"country"`
	WarplanesInAir  int32  `json:"warplanes_in_air"`
	WarshipsInWater int32  `json:"warships_in_water"`
	Timestamp       string `json:"timestamp"`
}

type grpcResult struct {
	reply string
	err   error
}

var (
	grpcServerAddr string
	connOnce       sync.Once
	sharedConn     *grpc.ClientConn
	connMutex      sync.Mutex
	workerSem      = make(chan struct{}, 100) // Semáforo para control de concurrencia de goroutines
)

func getGRPCConnection() (*grpc.ClientConn, error) {
	connMutex.Lock()
	defer connMutex.Unlock()

	if sharedConn != nil {
		return sharedConn, nil
	}

	conn, err := grpc.NewClient(grpcServerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	sharedConn = conn
	return sharedConn, nil
}

func receiveReportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		fmt.Fprint(w, "OK - Go Deployment 1 (API REST & gRPC Client) Vivo")
		return
	}

	var report WarReport
	err := json.NewDecoder(r.Body).Decode(&report)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	fmt.Printf("[Go Deployment 1 - gRPC Client] Reporte recibido de Rust -> País: %s (Aviones: %d, Barcos: %d)\n",
		report.Country, report.WarplanesInAir, report.WarshipsInWater)

	// Manejo de concurrencia mediante Goroutine y Canal sincronizado (Rúbrica 1.3)
	resChan := make(chan grpcResult, 1)
	var wg sync.WaitGroup
	wg.Add(1)

	go func(rep WarReport) {
		defer wg.Done()
		workerSem <- struct{}{}
		defer func() { <-workerSem }()

		conn, err := getGRPCConnection()
		if err != nil {
			resChan <- grpcResult{err: fmt.Errorf("error conectando al servidor gRPC (%s): %v", grpcServerAddr, err)}
			return
		}

		client := pb.NewReportServiceClient(conn)
		grpcMsg := &pb.WarReport{
			Country:         rep.Country,
			WarplanesInAir:  rep.WarplanesInAir,
			WarshipsInWater: rep.WarshipsInWater,
			Timestamp:       rep.Timestamp,
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		res, err := client.SendReport(ctx, grpcMsg)
		if err != nil {
			resChan <- grpcResult{err: err}
			return
		}
		resChan <- grpcResult{reply: res.GetMessage(), err: nil}
	}(report)

	wg.Wait()
	result := <-resChan

	if result.err != nil {
		log.Printf("Fallo al enviar mensaje gRPC a Go Server Writer: %v", result.err)
		http.Error(w, "Fallo en la comunicación gRPC", http.StatusInternalServerError)
		return
	}

	fmt.Printf("[Go Deployment 1] Respuesta gRPC de Go Writer: %s\n", result.reply)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":        "Procesado en Go Deployment 1 (gRPC Client) y enviado a Go Deployment 2 (gRPC Server/Writer)",
		"grpc_response": result.reply,
	})
}

func main() {
	grpcServerAddr = os.Getenv("GRPC_SERVER_ADDR")
	if grpcServerAddr == "" {
		grpcServerAddr = "go-grpc-server-service:50051"
	}

	http.HandleFunc("/", receiveReportHandler)
	http.HandleFunc("/grpc-202307534", receiveReportHandler)
	http.HandleFunc("/grpc-202307534/insert", receiveReportHandler)

	fmt.Printf("Iniciando Go Deployment 1 (API REST & gRPC Client) en :8080 -> apuntando a %s...\n", grpcServerAddr)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
