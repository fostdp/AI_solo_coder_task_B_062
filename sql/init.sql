CREATE EXTENSION IF NOT EXISTS postgis;

CREATE TABLE IF NOT EXISTS pump_stations (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    geom GEOMETRY(Point, 4326),
    negative_pressure FLOAT DEFAULT 0,
    target_negative_pressure FLOAT DEFAULT 0,
    status VARCHAR(20) DEFAULT 'normal',
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS boreholes (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    pump_station_id INT REFERENCES pump_stations(id),
    geom GEOMETRY(Point, 4326),
    valve_opening FLOAT DEFAULT 100.0,
    target_valve_opening FLOAT DEFAULT 100.0,
    status VARCHAR(20) DEFAULT 'normal',
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pipelines (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100),
    pump_station_id INT REFERENCES pump_stations(id),
    geom GEOMETRY(LineString, 4326),
    diameter FLOAT DEFAULT 200.0,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS borehole_data (
    id BIGSERIAL PRIMARY KEY,
    borehole_id INT REFERENCES boreholes(id),
    gas_flow FLOAT NOT NULL,
    gas_concentration FLOAT NOT NULL,
    negative_pressure FLOAT NOT NULL,
    temperature FLOAT NOT NULL,
    recorded_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pump_station_data (
    id BIGSERIAL PRIMARY KEY,
    pump_station_id INT REFERENCES pump_stations(id),
    negative_pressure FLOAT NOT NULL,
    flow_rate FLOAT DEFAULT 0,
    efficiency FLOAT DEFAULT 0,
    recorded_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS alerts (
    id BIGSERIAL PRIMARY KEY,
    alert_type VARCHAR(50) NOT NULL,
    level VARCHAR(20) NOT NULL,
    source_id INT NOT NULL,
    source_type VARCHAR(50) NOT NULL,
    message TEXT,
    is_resolved BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT NOW(),
    resolved_at TIMESTAMP
);

CREATE TABLE IF NOT EXISTS optimization_results (
    id BIGSERIAL PRIMARY KEY,
    result JSONB NOT NULL,
    total_concentration FLOAT DEFAULT 0,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS plc_commands (
    id BIGSERIAL PRIMARY KEY,
    target_type VARCHAR(50) NOT NULL,
    target_id INT NOT NULL,
    command_type VARCHAR(50) NOT NULL,
    command_value FLOAT NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    mqtt_topic VARCHAR(200),
    created_at TIMESTAMP DEFAULT NOW(),
    executed_at TIMESTAMP,
    result TEXT
);

CREATE TABLE IF NOT EXISTS borehole_predictions (
    id BIGSERIAL PRIMARY KEY,
    borehole_id INT REFERENCES boreholes(id),
    decay_rate FLOAT NOT NULL,
    predicted_days_to_low FLOAT NOT NULL,
    current_concentration FLOAT NOT NULL,
    predicted_concentration_7d FLOAT NOT NULL,
    pressure_reallocated FLOAT DEFAULT 0,
    recommendation TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pump_health_data (
    id BIGSERIAL PRIMARY KEY,
    pump_station_id INT REFERENCES pump_stations(id),
    vibration_x FLOAT NOT NULL,
    vibration_y FLOAT NOT NULL,
    vibration_z FLOAT NOT NULL,
    bearing_temperature FLOAT NOT NULL,
    motor_temperature FLOAT NOT NULL,
    cooling_water_temperature FLOAT NOT NULL,
    oil_pressure FLOAT DEFAULT 0,
    recorded_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS pump_rul_predictions (
    id BIGSERIAL PRIMARY KEY,
    pump_station_id INT REFERENCES pump_stations(id),
    component_name VARCHAR(100) NOT NULL,
    health_score FLOAT NOT NULL,
    remaining_useful_life_hours FLOAT NOT NULL,
    risk_level VARCHAR(20) NOT NULL,
    maintenance_urgency INT DEFAULT 0,
    features JSONB,
    recommendation TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS gas_power_stations (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    pump_station_id INT REFERENCES pump_stations(id),
    geom GEOMETRY(Point, 4326),
    rated_power_kw FLOAT DEFAULT 2000,
    min_concentration FLOAT DEFAULT 30.0,
    efficiency FLOAT DEFAULT 0.38,
    status VARCHAR(20) DEFAULT 'normal',
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS gas_power_data (
    id BIGSERIAL PRIMARY KEY,
    power_station_id INT REFERENCES gas_power_stations(id),
    available_gas_flow FLOAT DEFAULT 0,
    available_gas_concentration FLOAT DEFAULT 0,
    current_power_kw FLOAT DEFAULT 0,
    daily_energy_kwh FLOAT DEFAULT 0,
    generator_efficiency FLOAT DEFAULT 0,
    recorded_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS emergency_scenarios (
    id SERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    scenario_type VARCHAR(50) NOT NULL,
    description TEXT,
    epicenter_type VARCHAR(50) NOT NULL,
    epicenter_id INT NOT NULL,
    severity VARCHAR(20) DEFAULT 'high',
    status VARCHAR(20) DEFAULT 'draft',
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS emergency_shutdown_steps (
    id SERIAL PRIMARY KEY,
    scenario_id INT REFERENCES emergency_scenarios(id),
    step_order INT NOT NULL,
    target_type VARCHAR(50) NOT NULL,
    target_id INT NOT NULL,
    action VARCHAR(50) NOT NULL,
    action_value FLOAT DEFAULT 0,
    delay_seconds FLOAT DEFAULT 0,
    description TEXT,
    status VARCHAR(20) DEFAULT 'pending',
    executed_at TIMESTAMP,
    response_time_ms FLOAT
);

CREATE TABLE IF NOT EXISTS drill_records (
    id BIGSERIAL PRIMARY KEY,
    scenario_id INT REFERENCES emergency_scenarios(id),
    drill_name VARCHAR(200),
    started_at TIMESTAMP NOT NULL,
    completed_at TIMESTAMP,
    total_response_time_ms FLOAT,
    steps_completed INT DEFAULT 0,
    steps_total INT DEFAULT 0,
    score FLOAT DEFAULT 0,
    notes TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_borehole_data_borehole_id ON borehole_data(borehole_id);
CREATE INDEX IF NOT EXISTS idx_borehole_data_recorded_at ON borehole_data(recorded_at);
CREATE INDEX IF NOT EXISTS idx_borehole_data_composite ON borehole_data(borehole_id, recorded_at);
CREATE INDEX IF NOT EXISTS idx_pump_station_data_pump_id ON pump_station_data(pump_station_id);
CREATE INDEX IF NOT EXISTS idx_pump_station_data_composite ON pump_station_data(pump_station_id, recorded_at);
CREATE INDEX IF NOT EXISTS idx_alerts_unresolved ON alerts(is_resolved) WHERE is_resolved = FALSE;
CREATE INDEX IF NOT EXISTS idx_boreholes_pump_station ON boreholes(pump_station_id);
CREATE INDEX IF NOT EXISTS idx_plc_commands_created_at ON plc_commands(created_at);

CREATE INDEX IF NOT EXISTS idx_pump_stations_geom ON pump_stations USING GIST(geom);
CREATE INDEX IF NOT EXISTS idx_boreholes_geom ON boreholes USING GIST(geom);
CREATE INDEX IF NOT EXISTS idx_pipelines_geom ON pipelines USING GIST(geom);

CREATE INDEX IF NOT EXISTS idx_borehole_predictions_borehole ON borehole_predictions(borehole_id);
CREATE INDEX IF NOT EXISTS idx_borehole_predictions_created ON borehole_predictions(created_at);
CREATE INDEX IF NOT EXISTS idx_pump_health_data_pump ON pump_health_data(pump_station_id);
CREATE INDEX IF NOT EXISTS idx_pump_health_data_composite ON pump_health_data(pump_station_id, recorded_at);
CREATE INDEX IF NOT EXISTS idx_pump_rul_predictions_pump ON pump_rul_predictions(pump_station_id);
CREATE INDEX IF NOT EXISTS idx_pump_rul_predictions_urgency ON pump_rul_predictions(maintenance_urgency DESC);
CREATE INDEX IF NOT EXISTS idx_gas_power_data_station ON gas_power_data(power_station_id);
CREATE INDEX IF NOT EXISTS idx_emergency_shutdown_steps_scenario ON emergency_shutdown_steps(scenario_id);
CREATE INDEX IF NOT EXISTS idx_drill_records_scenario ON drill_records(scenario_id);

CREATE TABLE IF NOT EXISTS pipeline_graph_nodes (
    id SERIAL PRIMARY KEY,
    node_type VARCHAR(50) NOT NULL,
    node_id INT NOT NULL,
    metadata_json JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(node_type, node_id)
);

CREATE TABLE IF NOT EXISTS pipeline_graph_edges (
    id SERIAL PRIMARY KEY,
    from_node_type VARCHAR(50) NOT NULL,
    from_node_id INT NOT NULL,
    to_node_type VARCHAR(50) NOT NULL,
    to_node_id INT NOT NULL,
    edge_type VARCHAR(50) DEFAULT 'connected',
    weight FLOAT DEFAULT 1.0,
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_pipeline_graph_nodes_type_id ON pipeline_graph_nodes(node_type, node_id);
CREATE INDEX IF NOT EXISTS idx_pipeline_graph_edges_from ON pipeline_graph_edges(from_node_type, from_node_id);
CREATE INDEX IF NOT EXISTS idx_pipeline_graph_edges_to ON pipeline_graph_edges(to_node_type, to_node_id);

VACUUM ANALYZE;

INSERT INTO pump_stations (id, name, geom, negative_pressure, status) VALUES
(1, '1号泵站', ST_SetSRID(ST_MakePoint(106.550, 28.630), 4326), 40.0, 'normal'),
(2, '2号泵站', ST_SetSRID(ST_MakePoint(106.555, 28.635), 4326), 42.0, 'normal'),
(3, '3号泵站', ST_SetSRID(ST_MakePoint(106.560, 28.628), 4326), 38.0, 'normal');

DO $$
DECLARE
    i INT;
    station_id INT;
    bh_count INT;
    base_x FLOAT;
    base_y FLOAT;
BEGIN
    FOR station_id IN 1..3 LOOP
        SELECT ST_X(geom), ST_Y(geom) INTO base_x, base_y FROM pump_stations WHERE id = station_id;
        bh_count := 200;
        FOR i IN 1..bh_count LOOP
            INSERT INTO boreholes (name, pump_station_id, geom, valve_opening, status)
            VALUES (
                station_id::text || '号站-' || LPAD(i::text, 3, '0') || '号孔',
                station_id,
                ST_SetSRID(ST_MakePoint(
                    base_x + (random() - 0.5) * 0.008,
                    base_y + (random() - 0.5) * 0.006
                ), 4326),
                50.0 + random() * 50.0,
                'normal'
            );
        END LOOP;
    END LOOP;
END $$;

INSERT INTO pipelines (name, pump_station_id, geom, diameter)
SELECT
    '主管道-' || ps.name,
    ps.id,
    ST_SetSRID(ST_MakeLine(
        ps.geom,
        ST_SetSRID(ST_MakePoint(
            ST_X(ps.geom) + 0.002,
            ST_Y(ps.geom) + 0.001
        ), 4326)
    ), 4326),
    300.0
FROM pump_stations ps;

INSERT INTO borehole_data (borehole_id, gas_flow, gas_concentration, negative_pressure, temperature, recorded_at)
SELECT
    b.id,
    0.5 + random() * 4.5,
    10.0 + random() * 60.0,
    20.0 + random() * 25.0,
    18.0 + random() * 12.0,
    NOW() - (random() * INTERVAL '24 hours')
FROM boreholes b;

INSERT INTO pump_station_data (pump_station_id, negative_pressure, flow_rate, efficiency, recorded_at)
SELECT
    ps.id,
    ps.negative_pressure + (random() - 0.5) * 5,
    500 + random() * 500,
    60 + random() * 30,
    NOW() - (random() * INTERVAL '24 hours')
FROM pump_stations ps;

INSERT INTO borehole_data (borehole_id, gas_flow, gas_concentration, negative_pressure, temperature, recorded_at)
SELECT
    b.id,
    0.5 + random() * 4.5,
    10.0 + random() * 60.0,
    20.0 + random() * 25.0,
    18.0 + random() * 12.0,
    NOW() - (random() * INTERVAL '7 days')
FROM boreholes b
CROSS JOIN generate_series(1, 4);

INSERT INTO gas_power_stations (name, pump_station_id, geom, rated_power_kw, min_concentration, efficiency, status) VALUES
('1号发电站', 1, ST_SetSRID(ST_MakePoint(106.551, 28.631), 4326), 2000, 30.0, 0.38, 'normal'),
('2号发电站', 2, ST_SetSRID(ST_MakePoint(106.556, 28.636), 4326), 3000, 30.0, 0.40, 'normal'),
('3号发电站', 3, ST_SetSRID(ST_MakePoint(106.561, 28.629), 4326), 2500, 30.0, 0.39, 'normal');

INSERT INTO gas_power_data (power_station_id, available_gas_flow, available_gas_concentration, current_power_kw, daily_energy_kwh, generator_efficiency, recorded_at)
SELECT
    gps.id,
    200 + random() * 800,
    25 + random() * 45,
    CASE WHEN 25 + random() * 45 >= gps.min_concentration THEN gps.rated_power_kw * (0.3 + random() * 0.6) ELSE 0 END,
    gps.rated_power_kw * (4 + random() * 16),
    gps.efficiency * (0.85 + random() * 0.15),
    NOW() - (random() * INTERVAL '24 hours')
FROM gas_power_stations gps;

INSERT INTO pump_health_data (pump_station_id, vibration_x, vibration_y, vibration_z, bearing_temperature, motor_temperature, cooling_water_temperature, oil_pressure, recorded_at)
SELECT
    ps.id,
    0.5 + random() * 4.5,
    0.5 + random() * 4.5,
    0.5 + random() * 4.5,
    40 + random() * 30,
    50 + random() * 40,
    20 + random() * 15,
    0.2 + random() * 0.6,
    NOW() - (random() * INTERVAL '7 days')
FROM pump_stations ps
CROSS JOIN generate_series(1, 8);

INSERT INTO pipeline_graph_nodes (node_type, node_id, metadata_json)
SELECT 'pump_station', ps.id, jsonb_build_object('negative_pressure', ps.negative_pressure, 'name', ps.name)
FROM pump_stations ps;

INSERT INTO pipeline_graph_nodes (node_type, node_id, metadata_json)
SELECT 'borehole', b.id, jsonb_build_object('pump_station_id', b.pump_station_id, 'name', b.name)
FROM boreholes b;

INSERT INTO pipeline_graph_edges (from_node_type, from_node_id, to_node_type, to_node_id, edge_type, weight)
SELECT 'borehole', b.id, 'pump_station', b.pump_station_id, 'belongs_to', 1.0
FROM boreholes b;

INSERT INTO pipeline_graph_edges (from_node_type, from_node_id, to_node_type, to_node_id, edge_type, weight)
SELECT 'pump_station', ps1.id, 'pump_station', ps2.id, 'pipeline_connected', 1.0
FROM pump_stations ps1
CROSS JOIN pump_stations ps2
WHERE ps1.id < ps2.id;
