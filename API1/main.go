package main

import ( // Importación de paquetes
	"encoding/json" // Codificar y decodificar JSON
	"fmt" // Imprimir en consola
	"net/http" // Manejar solicitudes HTTP
	"time" // Solo para obtener la fecha y hora actual 
)

// health
type HealthResponse struct {
	Status    string `json:"status"`
	Message   string `json:"message"`
	Timestamp string `json:"timestamp"`
	VM        int    `json:"vm"`
	Carnet    string `json:"carnet"`
}

// llamadas entre las apis
type ConnectionResponse struct {
	Connection bool   `json:"connection"`
	Message    string `json:"message"`
}

// Manejador del endpoint /health
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(HealthResponse{
		Status:    "UP",
		Message:   "API 1 lista, dispuesta y operativa :P",
		Timestamp: time.Now().Format(time.RFC3339),
		VM:        1,
		Carnet:    "202307534",
	})
}

//consultar el /health de otras APIs
func callAPI(targetURL, apiName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		
		// Petición HTTP al endpoint destino
		resp, err := http.Get(targetURL + "/health")
		
		if err != nil || resp.StatusCode != http.StatusOK {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(ConnectionResponse{
				Connection: false,
				Message:    fmt.Sprintf("ERROR: No se pudo establecer comunicación con %s", apiName),
			})
			return
		}
		defer resp.Body.Close()

		json.NewEncoder(w).Encode(ConnectionResponse{
			Connection: true,
			Message:    fmt.Sprintf("Comunicación cruzada exitosa con %s", apiName),
		})
	}
}

func main() {
	http.HandleFunc("GET /health", healthHandler)
	http.HandleFunc("GET /api1/202307534/call-api2", callAPI("http://192.168.122.17:8080", "API2"))
	http.HandleFunc("GET /api1/202307534/call-api3", callAPI("http://192.168.122.55:8080", "API3"))

	fmt.Println("=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-= API 1 ejecutandose en puerto 8080 =-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=-=")
	http.ListenAndServe(":8080", nil)
}