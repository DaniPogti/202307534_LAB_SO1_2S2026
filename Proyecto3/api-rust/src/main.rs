use tonic::{transport::Server, Request, Response, Status};
use lapin::{options::*, types::FieldTable, BasicProperties, Connection, ConnectionProperties};
use reportpb::report_service_server::{ReportService, ReportServiceServer};
use reportpb::{WarReport, Reply};
use std::sync::Arc;

pub mod reportpb {
    tonic::include_proto!("reportpb");
}

pub struct MyReportService {
    amqp_conn: Arc<Connection>,
}

#[tonic::async_trait]
impl ReportService for MyReportService {
    async fn send_report(
        &self,
        request: Request<WarReport>,
    ) -> Result<Response<Reply>, Status> {
        let report = request.into_inner();
        println!("Reporte recibido en Rust (gRPC) de: {}", report.country);

        // Crear canal de RabbitMQ
        let channel = self.amqp_conn.create_channel().await.map_err(|e| Status::internal(e.to_string()))?;

        // Asegurar que la cola exista
        channel.queue_declare(
            "war_reports",
            QueueDeclareOptions::default(),
            FieldTable::default(),
        ).await.map_err(|e| Status::internal(e.to_string()))?;

        // Crear el JSON a encolar
        let payload = serde_json::json!({
            "country": report.country,
            "warplanes_in_air": report.warplanes_in_air,
            "warships_in_water": report.warships_in_water,
            "timestamp": report.timestamp,
        }).to_string();

        // Publicar en RabbitMQ
        channel.basic_publish(
            "",
            "war_reports",
            BasicPublishOptions::default(),
            payload.as_bytes(),
            BasicProperties::default(),
        ).await.map_err(|e| Status::internal(e.to_string()))?;

        Ok(Response::new(Reply {
            message: "Encolado en RabbitMQ exitosamente por Rust".into(),
        }))
    }
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    println!("Conectando a RabbitMQ interno...");
    let rabbitmq_url = "amqp://admin:admin123@rabbitmq-service:5672/%2f";
    
    let amqp_conn = Connection::connect(
        rabbitmq_url,
        ConnectionProperties::default(),
    ).await?;

    println!("Conectado a RabbitMQ. Servidor Rust gRPC iniciando en el puerto 8000...");

    let addr = "0.0.0.0:8000".parse()?;
    let service = MyReportService {
        amqp_conn: Arc::new(amqp_conn),
    };

    Server::builder()
        .add_service(ReportServiceServer::new(service))
        .serve(addr)
        .await?;

    Ok(())
}