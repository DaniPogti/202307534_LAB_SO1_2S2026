from locust import HttpUser, task, between
import random
from datetime import datetime, timezone

class MilitaryTrafficUser(HttpUser):
    wait_time = between(1, 2)

    @task
    def send_report(self):
        countries = ["usa", "rus", "chn", "esp", "gtm"]
        payload = {
            "country": random.choice(countries),
            "warplanes_in_air": random.randint(0, 50),
            "warships_in_water": random.randint(0, 30),
            "timestamp": datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
        }
        self.client.post("/grpc-202307534", json=payload)