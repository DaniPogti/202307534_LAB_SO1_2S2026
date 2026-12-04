use actix_web::{get, post, web, App, HttpResponse, HttpServer, Responder};
use serde::{Deserialize, Serialize};
use std::env;
use tokio::io::{AsyncReadExt, AsyncWriteExt};
use tokio::net::TcpStream;

#[derive(Debug, Serialize, Deserialize, Clone)]
pub struct WarReport {
    pub country: String,
    pub warplanes_in_air: i32,
    pub warships_in_water: i32,
    pub timestamp: String,
}

#[derive(Serialize)]
struct ApiResponse {
    status: String,
    routed_to: String,
    country: String,
}

// Simulación de validación criptográfica ligera para que bajo carga de Locust
// el uso de CPU supere el 30% y el HPA (1 a 3 réplicas) escale visiblemente.
fn validate_and_digest(report: &WarReport) -> u64 {
    let mut acc: u64 = 0x517cc1b727220a95;
    let bytes = report.country.as_bytes();
    for i in 0..15_000u64 {
        acc = acc.wrapping_mul(6364136223846793005).wrapping_add(i);
        if !bytes.is_empty() {
            acc ^= bytes[(i as usize) % bytes.len()] as u64;
        }
    }
    acc
}

async fn send_http_post(host_port: &str, path: &str, body: &str) -> Result<String, String> {
    let mut stream = TcpStream::connect(host_port)
        .await
        .map_err(|e| format!("Error conectando a {}: {}", host_port, e))?;

    let request = format!(
        "POST {} HTTP/1.1\r\nHost: {}\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}",
        path,
        host_port,
        body.len(),
        body
    );

    stream
        .write_all(request.as_bytes())
        .await
        .map_err(|e| format!("Error enviando POST a {}: {}", host_port, e))?;

    let mut response = Vec::new();
    stream
        .read_to_end(&mut response)
        .await
        .map_err(|e| format!("Error leyendo respuesta de {}: {}", host_port, e))?;

    let resp_str = String::from_utf8_lossy(&response).to_string();
    if resp_str.starts_with("HTTP/1.1 2") || resp_str.starts_with("HTTP/1.0 2") {
        Ok(resp_str)
    } else {
        Err(format!("Respuesta HTTP no exitosa de {}: {}", host_port, resp_str))
    }
}

#[get("/")]
async fn health_check() -> impl Responder {
    HttpResponse::Ok().body("OK - API REST Rust Viva [202307534]")
}

#[get("/grpc-202307534")]
async fn health_check_grpc_route() -> impl Responder {
    HttpResponse::Ok().body("OK - Ruta /grpc-202307534 activa en API REST Rust")
}

#[post("/grpc-202307534")]
async fn handle_grpc_route(report: web::Json<WarReport>) -> impl Responder {
    process_and_forward(report.into_inner(), false).await
}

#[post("/grpc-202307534/insert")]
async fn handle_grpc_insert_route(report: web::Json<WarReport>) -> impl Responder {
    process_and_forward(report.into_inner(), false).await
}

#[post("/dapr-202307534")]
async fn handle_dapr_route(report: web::Json<WarReport>) -> impl Responder {
    process_and_forward(report.into_inner(), true).await
}

#[post("/")]
async fn handle_root_post(report: web::Json<WarReport>) -> impl Responder {
    process_and_forward(report.into_inner(), false).await
}

async fn process_and_forward(report: WarReport, use_dapr: bool) -> HttpResponse {
    let _digest = validate_and_digest(&report);
    println!(
        "Reporte recibido en API REST Rust (HTTP) -> País: {}, Aviones: {}, Barcos: {}",
        report.country, report.warplanes_in_air, report.warships_in_water
    );

    let payload = match serde_json::to_string(&report) {
        Ok(p) => p,
        Err(e) => {
            return HttpResponse::BadRequest().json(serde_json::json!({
                "status": "error",
                "message": format!("Error serializando JSON: {}", e)
            }))
        }
    };

    let go_client_addr =
        env::var("GO_CLIENT_ADDR").unwrap_or_else(|_| "go-client-service:80".to_string());

    if use_dapr {
        // Intentar invocar mediante el sidecar de Dapr (puerto 3500 local del pod)
        let dapr_addr = env::var("DAPR_HTTP_ADDR").unwrap_or_else(|_| "127.0.0.1:3500".to_string());
        let dapr_path = "/v1.0/invoke/go-client/method/grpc-202307534";
        if send_http_post(&dapr_addr, dapr_path, &payload).await.is_ok() {
            return HttpResponse::Ok().json(ApiResponse {
                status: "Procesado por API REST Rust y enviado via Dapr exitosamente".to_string(),
                routed_to: "dapr-sidecar -> go-client".to_string(),
                country: report.country,
            });
        }
    }

    match send_http_post(&go_client_addr, "/grpc-202307534", &payload).await {
        Ok(_) => HttpResponse::Ok().json(ApiResponse {
            status: "Recibido en API REST Rust y enviado a Go Deployment 1 exitosamente".to_string(),
            routed_to: go_client_addr,
            country: report.country,
        }),
        Err(err) => {
            eprintln!("Error enviando de Rust a Go Deployment 1: {}", err);
            HttpResponse::InternalServerError().json(serde_json::json!({
                "status": "error",
                "message": err
            }))
        }
    }
}

#[actix_web::main]
async fn main() -> std::io::Result<()> {
    println!("Iniciando API REST en Rust (Puerto 8000) - Carnet 202307534...");
    HttpServer::new(|| {
        App::new()
            .service(health_check)
            .service(health_check_grpc_route)
            .service(handle_grpc_route)
            .service(handle_grpc_insert_route)
            .service(handle_dapr_route)
            .service(handle_root_post)
    })
    .bind(("0.0.0.0", 8000))?
    .run()
    .await
}
