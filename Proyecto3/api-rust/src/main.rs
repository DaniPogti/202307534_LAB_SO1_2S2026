use actix_web::{get, post, web, App, HttpResponse, HttpServer, Responder};
use serde::{Deserialize, Serialize};

#[derive(Deserialize, Serialize, Debug)]
struct WarReport {
    country: String,
    warplanes_in_air: u32,
    warships_in_water: u32,
    timestamp: String,
}

// Health Check: Le dice al balanceador de Google Cloud que el pod está vivo
#[get("/")]
async fn health_check() -> impl Responder {
    HttpResponse::Ok().body("OK - API Viva")
}

// Ruta exacta que envía Locust a través del Gateway API
#[post("/grpc-202307534/insert")]
async fn receive_report(report: web::Json<WarReport>) -> impl Responder {
    println!("Reporte recibido de: {}", report.country);
    HttpResponse::Ok().json(serde_json::json!({"status": "Recibido correctamente"}))
}

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    println!("Servidor Rust iniciando en el puerto 8000...");
    HttpServer::new(|| {
        App::new()
            .service(health_check)
            .service(receive_report)
    })
    .bind(("0.0.0.0", 8000))?
    .run()
    .await
}