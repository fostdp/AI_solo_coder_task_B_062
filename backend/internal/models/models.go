package models

import (
	"encoding/json"
	"time"
)

type PumpStation struct {
	ID                     int     `json:"id"`
	Name                   string  `json:"name"`
	Lng                    float64 `json:"lng"`
	Lat                    float64 `json:"lat"`
	NegativePressure       float64 `json:"negative_pressure"`
	TargetNegativePressure float64 `json:"target_negative_pressure"`
	Status                 string  `json:"status"`
}

type Borehole struct {
	ID                 int     `json:"id"`
	Name               string  `json:"name"`
	PumpStationID      int     `json:"pump_station_id"`
	Lng                float64 `json:"lng"`
	Lat                float64 `json:"lat"`
	ValveOpening       float64 `json:"valve_opening"`
	TargetValveOpening float64 `json:"target_valve_opening"`
	Status             string  `json:"status"`
	Score              float64 `json:"score"`
	GasFlow            float64 `json:"gas_flow"`
	GasConcentration   float64 `json:"gas_concentration"`
	NegativePressure   float64 `json:"negative_pressure"`
	Temperature        float64 `json:"temperature"`
}

type BoreholeData struct {
	ID               int       `json:"id"`
	BoreholeID       int       `json:"borehole_id"`
	GasFlow          float64   `json:"gas_flow"`
	GasConcentration float64   `json:"gas_concentration"`
	NegativePressure float64   `json:"negative_pressure"`
	Temperature      float64   `json:"temperature"`
	RecordedAt       time.Time `json:"recorded_at"`
}

type PumpStationData struct {
	ID               int       `json:"id"`
	PumpStationID    int       `json:"pump_station_id"`
	NegativePressure float64   `json:"negative_pressure"`
	FlowRate         float64   `json:"flow_rate"`
	Efficiency       float64   `json:"efficiency"`
	RecordedAt       time.Time `json:"recorded_at"`
}

type Pipeline struct {
	ID            int         `json:"id"`
	Name          string      `json:"name"`
	PumpStationID int         `json:"pump_station_id"`
	Points        [][]float64 `json:"points"`
	Diameter      float64     `json:"diameter"`
}

type Alert struct {
	ID         int        `json:"id"`
	AlertType  string     `json:"alert_type"`
	Level      string     `json:"level"`
	SourceID   int        `json:"source_id"`
	SourceType string     `json:"source_type"`
	Message    string     `json:"message"`
	IsResolved bool       `json:"is_resolved"`
	CreatedAt  time.Time  `json:"created_at"`
	ResolvedAt *time.Time `json:"resolved_at"`
}

type OptimizationResult struct {
	ID                 int             `json:"id"`
	Result             json.RawMessage `json:"result"`
	TotalConcentration float64         `json:"total_concentration"`
	CreatedAt          time.Time       `json:"created_at"`
}

type PLCCommand struct {
	ID           int        `json:"id"`
	TargetType   string     `json:"target_type"`
	TargetID     int        `json:"target_id"`
	CommandType  string     `json:"command_type"`
	CommandValue float64    `json:"command_value"`
	Status       string     `json:"status"`
	MQTTTopic    string     `json:"mqtt_topic"`
	CreatedAt    time.Time  `json:"created_at"`
	ExecutedAt   *time.Time `json:"executed_at"`
	Result       string     `json:"result"`
}

type KPIData struct {
	TotalFlow        float64 `json:"total_flow"`
	AvgConcentration float64 `json:"avg_concentration"`
	PumpEfficiency   float64 `json:"pump_efficiency"`
}

type TrendData struct {
	Flow         []float64 `json:"flow"`
	Concentration []float64 `json:"concentration"`
}

type BoreholeDetail struct {
	Borehole
	TrendData TrendData `json:"trend_data"`
}

type BoreholePrediction struct {
	ID                      int       `json:"id"`
	BoreholeID              int       `json:"borehole_id"`
	BoreholeName            string    `json:"borehole_name"`
	DecayRate               float64   `json:"decay_rate"`
	PredictedDaysToLow      float64   `json:"predicted_days_to_low"`
	CurrentConcentration    float64   `json:"current_concentration"`
	PredictedConcentration7d float64  `json:"predicted_concentration_7d"`
	PressureReallocated     float64   `json:"pressure_reallocated"`
	Recommendation          string    `json:"recommendation"`
	CreatedAt               time.Time `json:"created_at"`
}

type PumpHealthData struct {
	ID                     int       `json:"id"`
	PumpStationID          int       `json:"pump_station_id"`
	VibrationX             float64   `json:"vibration_x"`
	VibrationY             float64   `json:"vibration_y"`
	VibrationZ             float64   `json:"vibration_z"`
	BearingTemperature     float64   `json:"bearing_temperature"`
	MotorTemperature       float64   `json:"motor_temperature"`
	CoolingWaterTemperature float64  `json:"cooling_water_temperature"`
	OilPressure            float64   `json:"oil_pressure"`
	RecordedAt             time.Time `json:"recorded_at"`
}

type PumpRULPrediction struct {
	ID                     int             `json:"id"`
	PumpStationID          int             `json:"pump_station_id"`
	PumpStationName        string          `json:"pump_station_name"`
	ComponentName          string          `json:"component_name"`
	HealthScore            float64         `json:"health_score"`
	RemainingUsefulLifeHours float64       `json:"remaining_useful_life_hours"`
	RiskLevel              string          `json:"risk_level"`
	MaintenanceUrgency     int             `json:"maintenance_urgency"`
	Features               json.RawMessage `json:"features"`
	Recommendation         string          `json:"recommendation"`
	CreatedAt              time.Time       `json:"created_at"`
}

type GasPowerStation struct {
	ID               int     `json:"id"`
	Name             string  `json:"name"`
	PumpStationID    int     `json:"pump_station_id"`
	Lng              float64 `json:"lng"`
	Lat              float64 `json:"lat"`
	RatedPowerKW     float64 `json:"rated_power_kw"`
	MinConcentration float64 `json:"min_concentration"`
	Efficiency       float64 `json:"efficiency"`
	Status           string  `json:"status"`
}

type GasPowerData struct {
	ID                       int       `json:"id"`
	PowerStationID           int       `json:"power_station_id"`
	AvailableGasFlow         float64   `json:"available_gas_flow"`
	AvailableGasConcentration float64  `json:"available_gas_concentration"`
	CurrentPowerKW           float64   `json:"current_power_kw"`
	DailyEnergyKWh           float64   `json:"daily_energy_kwh"`
	GeneratorEfficiency      float64   `json:"generator_efficiency"`
	RecordedAt               time.Time `json:"recorded_at"`
}

type GasPowerSummary struct {
	TotalCurrentPowerKW float64             `json:"total_current_power_kw"`
	TotalDailyEnergyKWh float64             `json:"total_daily_energy_kwh"`
	TotalAvailableFlow  float64             `json:"total_available_flow"`
	AvgConcentration    float64             `json:"avg_concentration"`
	Stations            []PowerStationStatus `json:"stations"`
}

type PowerStationStatus struct {
	ID               int     `json:"id"`
	Name             string  `json:"name"`
	RatedPowerKW     float64 `json:"rated_power_kw"`
	CurrentPowerKW   float64 `json:"current_power_kw"`
	DailyEnergyKWh   float64 `json:"daily_energy_kwh"`
	UtilizationRatio float64 `json:"utilization_ratio"`
	Status           string  `json:"status"`
}

type EmergencyScenario struct {
	ID            int       `json:"id"`
	Name          string    `json:"name"`
	ScenarioType  string    `json:"scenario_type"`
	Description   string    `json:"description"`
	EpicenterType string    `json:"epicenter_type"`
	EpicenterID   int       `json:"epicenter_id"`
	Severity      string    `json:"severity"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

type EmergencyShutdownStep struct {
	ID             int        `json:"id"`
	ScenarioID     int        `json:"scenario_id"`
	StepOrder      int        `json:"step_order"`
	TargetType     string     `json:"target_type"`
	TargetID       int        `json:"target_id"`
	Action         string     `json:"action"`
	ActionValue    float64    `json:"action_value"`
	DelaySeconds   float64    `json:"delay_seconds"`
	Description    string     `json:"description"`
	Status         string     `json:"status"`
	ExecutedAt     *time.Time `json:"executed_at"`
	ResponseTimeMs float64    `json:"response_time_ms"`
}

type DrillRecord struct {
	ID                   int        `json:"id"`
	ScenarioID           int        `json:"scenario_id"`
	DrillName            string     `json:"drill_name"`
	StartedAt            time.Time  `json:"started_at"`
	CompletedAt          *time.Time `json:"completed_at"`
	TotalResponseTimeMs  float64    `json:"total_response_time_ms"`
	StepsCompleted       int        `json:"steps_completed"`
	StepsTotal           int        `json:"steps_total"`
	Score                float64    `json:"score"`
	Notes                string     `json:"notes"`
	CreatedAt            time.Time  `json:"created_at"`
}
