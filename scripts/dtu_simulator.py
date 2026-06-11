import json
import time
import random
import requests
import argparse
import sys
import os


API_BASE = os.environ.get("API_BASE", "http://localhost:8080")


class BoreholeSimulator:
    def __init__(self, api_base, num_boreholes=600, interval=120, use_batch=True,
                 conc_range=(8.0, 65.0), flow_range=(0.3, 5.0),
                 noise_conc=2.0, noise_flow=0.2):
        self.api_base = api_base
        self.num_boreholes = num_boreholes
        self.interval = interval
        self.use_batch = use_batch
        self.noise_conc = noise_conc
        self.noise_flow = noise_flow
        self.states = {}
        for i in range(1, num_boreholes + 1):
            base_conc = random.uniform(conc_range[0], conc_range[1])
            base_flow = random.uniform(flow_range[0], flow_range[1])
            base_pressure = random.uniform(18, 45)
            base_temp = random.uniform(16, 30)
            self.states[i] = {
                "base_conc": base_conc,
                "base_flow": base_flow,
                "base_pressure": base_pressure,
                "base_temp": base_temp,
                "conc_trend": random.choice([-0.5, -0.2, 0, 0.2, 0.5]),
                "flow_trend": random.choice([-0.1, 0, 0.1, 0.2]),
            }

    def generate_reading(self, borehole_id):
        s = self.states[borehole_id]
        conc = s["base_conc"] + s["conc_trend"] * random.uniform(0, 3) + random.gauss(0, self.noise_conc)
        conc = max(0.5, min(80, conc))
        flow = s["base_flow"] + s["flow_trend"] * random.uniform(0, 0.5) + random.gauss(0, self.noise_flow)
        flow = max(0.05, min(6, flow))
        pressure = s["base_pressure"] + random.gauss(0, 1.5)
        pressure = max(5, min(55, pressure))
        temp = s["base_temp"] + random.gauss(0, 0.5)
        temp = max(10, min(40, temp))
        s["base_conc"] = conc * 0.02 + s["base_conc"] * 0.98
        s["base_flow"] = flow * 0.02 + s["base_flow"] * 0.98
        reading = {
            "borehole_id": borehole_id,
            "gas_flow": round(flow, 3),
            "gas_concentration": round(conc, 2),
            "negative_pressure": round(pressure, 2),
            "temperature": round(temp, 1),
        }
        if not self.use_batch:
            from datetime import datetime, timezone
            reading["recorded_at"] = datetime.now(timezone.utc).isoformat()
        return reading

    def send_batch_api(self, readings):
        url = self.api_base + "/api/data/borehole/batch"
        try:
            resp = requests.post(url, json=readings, timeout=15)
            if resp.status_code not in (200, 201):
                print(f"  WARN: batch API status {resp.status_code}, falling back to individual")
                self.send_individual(readings)
            else:
                data = resp.json()
                print(f"  Batch sent: {data.get('count', len(readings))} readings")
        except requests.RequestException as e:
            print(f"  ERR: batch API failed: {e}, falling back to individual")
            self.send_individual(readings)

    def send_individual(self, readings):
        url = self.api_base + "/api/data/borehole"
        for r in readings:
            try:
                resp = requests.post(url, json=r, timeout=5)
                if resp.status_code not in (200, 201):
                    print(f"  WARN: borehole {r['borehole_id']} status {resp.status_code}")
            except requests.RequestException as e:
                print(f"  ERR: borehole {r['borehole_id']} - {e}")

    def run(self):
        mode = "batch" if self.use_batch else "individual"
        print(f"DTU Simulator started: {self.num_boreholes} boreholes, interval {self.interval}s, mode={mode}")
        chunk_size = 100
        while True:
            start = time.time()
            readings = [self.generate_reading(i) for i in range(1, self.num_boreholes + 1)]
            for i in range(0, len(readings), chunk_size):
                chunk = readings[i:i + chunk_size]
                if self.use_batch:
                    self.send_batch_api(chunk)
                else:
                    self.send_individual(chunk)
            elapsed = time.time() - start
            print(f"Sent {len(readings)} readings in {elapsed:.1f}s")
            wait = max(1, self.interval - elapsed)
            time.sleep(wait)


def env_float(key, default):
    v = os.environ.get(key)
    if v:
        try:
            return float(v)
        except ValueError:
            pass
    return default


def env_int(key, default):
    v = os.environ.get(key)
    if v:
        try:
            return int(v)
        except ValueError:
            pass
    return default


class PumpHealthSimulator:
    def __init__(self, api_base, num_pumps=3, interval=60):
        self.api_base = api_base
        self.num_pumps = num_pumps
        self.interval = interval
        self.states = {}
        for i in range(1, num_pumps + 1):
            self.states[i] = {
                "base_vib_x": random.uniform(1.0, 3.0),
                "base_vib_y": random.uniform(1.0, 3.0),
                "base_vib_z": random.uniform(1.0, 3.0),
                "base_bearing_temp": random.uniform(40, 60),
                "base_motor_temp": random.uniform(50, 70),
                "base_cooling_temp": random.uniform(18, 28),
                "base_oil_pressure": random.uniform(0.3, 0.5),
                "vib_trend": random.uniform(-0.02, 0.05),
                "temp_trend": random.uniform(0, 0.1),
            }

    def generate_reading(self, pump_id):
        s = self.states[pump_id]
        vib_x = s["base_vib_x"] + s["vib_trend"] * random.uniform(0, 5) + random.gauss(0, 0.3)
        vib_y = s["base_vib_y"] + s["vib_trend"] * random.uniform(0, 5) + random.gauss(0, 0.3)
        vib_z = s["base_vib_z"] + s["vib_trend"] * random.uniform(0, 5) + random.gauss(0, 0.3)
        bearing_temp = s["base_bearing_temp"] + s["temp_trend"] * random.uniform(0, 3) + random.gauss(0, 1.0)
        motor_temp = s["base_motor_temp"] + s["temp_trend"] * random.uniform(0, 4) + random.gauss(0, 1.5)
        cooling_temp = s["base_cooling_temp"] + random.gauss(0, 0.5)
        oil_pressure = s["base_oil_pressure"] + random.gauss(0, 0.02)
        vib_x = max(0.1, min(8.0, vib_x))
        vib_y = max(0.1, min(8.0, vib_y))
        vib_z = max(0.1, min(8.0, vib_z))
        bearing_temp = max(30, min(95, bearing_temp))
        motor_temp = max(35, min(110, motor_temp))
        cooling_temp = max(10, min(45, cooling_temp))
        oil_pressure = max(0.1, min(0.8, oil_pressure))
        s["base_vib_x"] = vib_x * 0.02 + s["base_vib_x"] * 0.98
        s["base_vib_y"] = vib_y * 0.02 + s["base_vib_y"] * 0.98
        s["base_vib_z"] = vib_z * 0.02 + s["base_vib_z"] * 0.98
        s["base_bearing_temp"] = bearing_temp * 0.02 + s["base_bearing_temp"] * 0.98
        s["base_motor_temp"] = motor_temp * 0.02 + s["base_motor_temp"] * 0.98
        return {
            "pump_station_id": pump_id,
            "vibration_x": round(vib_x, 3),
            "vibration_y": round(vib_y, 3),
            "vibration_z": round(vib_z, 3),
            "bearing_temperature": round(bearing_temp, 2),
            "motor_temperature": round(motor_temp, 2),
            "cooling_water_temperature": round(cooling_temp, 2),
            "oil_pressure": round(oil_pressure, 3),
        }

    def send_reading(self, reading):
        url = self.api_base + "/api/data/pump-health"
        try:
            resp = requests.post(url, json=reading, timeout=5)
            if resp.status_code not in (200, 201):
                print(f"  WARN: pump health API status {resp.status_code}")
        except requests.RequestException as e:
            print(f"  ERR: pump health - {e}")

    def run(self):
        print(f"Pump Health Simulator started: {self.num_pumps} pumps, interval {self.interval}s")
        while True:
            start = time.time()
            for i in range(1, self.num_pumps + 1):
                reading = self.generate_reading(i)
                self.send_reading(reading)
            elapsed = time.time() - start
            print(f"Sent {self.num_pumps} pump health readings in {elapsed:.1f}s")
            wait = max(1, self.interval - elapsed)
            time.sleep(wait)


def main():
    parser = argparse.ArgumentParser(description="4G DTU Borehole Data Simulator")
    parser.add_argument("--api", default=os.environ.get("API_BASE", "http://localhost:8080"),
                        help="Backend API URL")
    parser.add_argument("--boreholes", type=int, default=env_int("BOREHOLES", 600),
                        help="Number of boreholes")
    parser.add_argument("--interval", type=int, default=env_int("INTERVAL", 120),
                        help="Reporting interval in seconds")
    parser.add_argument("--pump-health-interval", type=int, default=env_int("PUMP_HEALTH_INTERVAL", 60),
                        help="Pump health reporting interval in seconds")
    parser.add_argument("--conc-min", type=float, default=env_float("CONC_MIN", 8.0),
                        help="Minimum base gas concentration (%)")
    parser.add_argument("--conc-max", type=float, default=env_float("CONC_MAX", 65.0),
                        help="Maximum base gas concentration (%)")
    parser.add_argument("--flow-min", type=float, default=env_float("FLOW_MIN", 0.3),
                        help="Minimum base gas flow (m³/min)")
    parser.add_argument("--flow-max", type=float, default=env_float("FLOW_MAX", 5.0),
                        help="Maximum base gas flow (m³/min)")
    parser.add_argument("--noise-conc", type=float, default=env_float("NOISE_CONC", 2.0),
                        help="Concentration Gaussian noise std dev")
    parser.add_argument("--noise-flow", type=float, default=env_float("NOISE_FLOW", 0.2),
                        help="Flow Gaussian noise std dev")
    parser.add_argument("--no-batch", action="store_true",
                        help="Disable batch API, use individual POST")
    args = parser.parse_args()

    sim = BoreholeSimulator(
        api_base=args.api,
        num_boreholes=args.boreholes,
        interval=args.interval,
        use_batch=not args.no_batch,
        conc_range=(args.conc_min, args.conc_max),
        flow_range=(args.flow_min, args.flow_max),
        noise_conc=args.noise_conc,
        noise_flow=args.noise_flow,
    )
    pump_sim = PumpHealthSimulator(
        api_base=args.api,
        num_pumps=3,
        interval=args.pump_health_interval,
    )
    import threading
    pump_thread = threading.Thread(target=pump_sim.run, daemon=True)
    pump_thread.start()
    try:
        sim.run()
    except KeyboardInterrupt:
        print("\nSimulator stopped")
        sys.exit(0)


if __name__ == "__main__":
    main()
