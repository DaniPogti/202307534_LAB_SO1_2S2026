from locust import HttpUser, task, between
import random
from datetime import datetime, timezone

class MilitaryTrafficUser(HttpUser):
    wait_time = between(0.5, 2.0)
    countries = ["usa", "rus", "chn", "esp", "gtm"]

    @task
    def send_report(self):
        payload = {
            "country": random.choice(self.countries),
            "warplanes_in_air": random.randint(0, 50),
            "warships_in_water": random.randint(0, 30),
            "timestamp": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
        }
        
        # Se envía a la ruta que configuramos en el Gateway API
        self.client.post("/grpc-202307534/insert", json=payload)