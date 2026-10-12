use actix_web::{post, web, App, HttpResponse, HttpServer, Responder};
use serde::{Deserialize, Serialize};

// Estructura del JSON que enviará Locust
#[derive(Deserialize, Serialize, Debug)]
struct WarReport {
    country: String,
    warplanes_in_air: u32,
    warships_in_water: u32,
    timestamp: String,
}

// Endpoint principal que recibe los reportes
#[post("/insert")]
async fn receive_report(report: web::Json<WarReport>) -> impl Responder {
    println!("Reporte recibido de: {}", report.country);
    
    // Aquí en la Fase 2 agregar la conexión gRPC hacia Go
    
    HttpResponse::Ok().json(serde_json::json!({"status": "Recibido correctamente"}))
}

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    println!("Servidor Rust iniciando en el puerto 8000...");
    HttpServer::new(|| {
        App::new()
            .service(receive_report)
    })
    .bind(("0.0.0.0", 8000))?
    .run()
    .await
}