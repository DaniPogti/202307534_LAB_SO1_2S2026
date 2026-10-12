package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// Estructura idéntica al JSON generado por Locust
type WarReport struct {
	Country          string `json:"country"`
	WarplanesInAir   int    `json:"warplanes_in_air"`
	WarshipsInWater  int    `json:"warships_in_water"`
	Timestamp        string `json:"timestamp"`
}

func receiveReportHandler(w http.ResponseWriter, r *http.Request) {
	var report WarReport
	err := json.NewDecoder(r.Body).Decode(&report)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	fmt.Printf("Reporte recibido en Go (Cliente gRPC) de: %s\n", report.Country)
	
	// aquí se va agregar la llamada gRPC hacia RabbitMQ
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "Recibido en Go (Deployment 1)"})
}

func main() {
	http.HandleFunc("/insert", receiveReportHandler)
	fmt.Println("Servidor Go iniciando en el puerto 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}