package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "time"

    pb "api-go-client/pb" // Importa los archivos generados por protoc

    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

type WarReport struct {
    Country         string `json:"country"`
    WarplanesInAir  int32  `json:"warplanes_in_air"`
    WarshipsInWater int32  `json:"warships_in_water"`
    Timestamp       string `json:"timestamp"`
}

// Dirección interna de Kubernetes para el servidor gRPC (Rust)
const grpcServerAddr = "rust-api-service:80"

func receiveReportHandler(w http.ResponseWriter, r *http.Request) {
    var report WarReport
    err := json.NewDecoder(r.Body).Decode(&report)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    fmt.Printf("Reporte recibido en Go (HTTP) de: %s\n", report.Country)

    // Establecer conexión gRPC sin TLS (tráfico interno seguro en K8s)
    conn, err := grpc.NewClient(grpcServerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        log.Printf("Error conectando al servidor gRPC: %v", err)
        http.Error(w, "Error conectando al servidor interno", http.StatusInternalServerError)
        return
    }
    defer conn.Close()

    // Crear el cliente usando el código generado
    client := pb.NewReportServiceClient(conn)

    // Empaquetar los datos en el mensaje Protocol Buffers
    grpcMsg := &pb.WarReport{
        Country:         report.Country,
        WarplanesInAir:  report.WarplanesInAir,
        WarshipsInWater: report.WarshipsInWater,
        Timestamp:       report.Timestamp,
    }

    // Enviar la petición con un timeout
    ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
    defer cancel()

    res, err := client.SendReport(ctx, grpcMsg)
    if err != nil {
        log.Printf("Fallo al enviar mensaje gRPC: %v", err)
        http.Error(w, "Fallo en la comunicación gRPC", http.StatusInternalServerError)
        return
    }

    fmt.Printf("Respuesta gRPC: %s\n", res.GetMessage())

    // Responder a Locust
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "status": "Procesado por Go y enviado por gRPC exitosamente",
        "grpc_response": res.GetMessage(),
    })
}

// Health Check: Le dice a Google Cloud que el pod está vivo
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprint(w, "OK - Go Vivo")
}

func main() {
    // Rutas
    http.HandleFunc("/", healthCheckHandler)
    http.HandleFunc("/grpc-202307534/insert", receiveReportHandler)

    fmt.Println("Servidor Go (Cliente gRPC) iniciando en el puerto 8080...")
    log.Fatal(http.ListenAndServe(":8080", nil))
}