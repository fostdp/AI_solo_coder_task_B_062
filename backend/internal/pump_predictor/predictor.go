package pump_predictor

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/jackc/pgx/v5"

	"gas-drainage-system/internal/database"
	"gas-drainage-system/internal/models"
)

type Broadcaster interface {
	Broadcast(msgType string, payload interface{})
}

type InferRequest struct {
	Ctx      context.Context
	ResultCh chan *InferResult
}

type InferResult struct {
	Predictions []models.PumpRULPrediction
	Err         error
}

type PumpPredictor struct {
	db        *database.DB
	hub       Broadcaster
	interval  time.Duration
	PredictCh chan struct{}
	InferCh   chan *InferRequest
}

func NewPumpPredictor(db *database.DB, hub Broadcaster, interval time.Duration) *PumpPredictor {
	return &PumpPredictor{
		db:        db,
		hub:       hub,
		interval:  interval,
		PredictCh: make(chan struct{}, 1),
		InferCh:   make(chan *InferRequest),
	}
}

func (p *PumpPredictor) startInferWorker() {
	for req := range p.InferCh {
		predictions, err := p.Predict(req.Ctx)
		req.ResultCh <- &InferResult{Predictions: predictions, Err: err}
	}
}

func (p *PumpPredictor) Start(ctx context.Context) {
	go p.startInferWorker()
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			predCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			resultCh := make(chan *InferResult, 1)
			p.InferCh <- &InferRequest{Ctx: predCtx, ResultCh: resultCh}
			go func() {
				defer cancel()
				result := <-resultCh
				if result.Err != nil {
					log.Printf("pump rul inference error: %v", result.Err)
				}
				select {
				case p.PredictCh <- struct{}{}:
				default:
				}
			}()
		}
	}
}

func (p *PumpPredictor) Predict(ctx context.Context) ([]models.PumpRULPrediction, error) {
	rows, err := p.db.Pool.Query(ctx, "SELECT id FROM pump_stations ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("query pump stations: %w", err)
	}
	var stationIDs []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan station id: %w", err)
		}
		stationIDs = append(stationIDs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var allPredictions []models.PumpRULPrediction

	for _, stationID := range stationIDs {
		var stationName string
		err := p.db.Pool.QueryRow(ctx, "SELECT name FROM pump_stations WHERE id = $1", stationID).Scan(&stationName)
		if err != nil {
			if err != pgx.ErrNoRows {
				log.Printf("query station name for id %d: %v", stationID, err)
			}
			continue
		}

		healthRows, err := p.db.Pool.Query(ctx,
			"SELECT vibration_x, vibration_y, vibration_z, bearing_temperature, motor_temperature, cooling_water_temperature, oil_pressure, recorded_at FROM pump_health_data WHERE pump_station_id = $1 AND recorded_at >= NOW() - INTERVAL '7 days' ORDER BY recorded_at",
			stationID,
		)
		if err != nil {
			log.Printf("query health data for station %d: %v", stationID, err)
			continue
		}

		var records []models.PumpHealthData
		for healthRows.Next() {
			var r models.PumpHealthData
			if err := healthRows.Scan(&r.VibrationX, &r.VibrationY, &r.VibrationZ,
				&r.BearingTemperature, &r.MotorTemperature,
				&r.CoolingWaterTemperature, &r.OilPressure, &r.RecordedAt); err != nil {
				healthRows.Close()
				log.Printf("scan health data for station %d: %v", stationID, err)
				continue
			}
			records = append(records, r)
		}
		healthRows.Close()
		if err := healthRows.Err(); err != nil {
			log.Printf("health rows error for station %d: %v", stationID, err)
			continue
		}

		if len(records) == 0 {
			continue
		}

		components := []string{"bearing", "motor", "cooling_system", "oil_system"}

		for _, comp := range components {
			var healthScore float64
			var features map[string]interface{}
			var slope float64

			switch comp {
			case "bearing":
				avgVib, vibScore := computeVibrationScore(records)
				avgBearingTemp, bearingTempScore := computeBearingTempScore(records)
				slope = linearRegressionSlopeTime(records, func(r models.PumpHealthData) float64 {
					return r.BearingTemperature
				})
				healthScore = (vibScore + bearingTempScore) / 2.0
				features = map[string]interface{}{
					"avg_vibration_magnitude": avgVib,
					"vibration_score":         vibScore,
					"avg_bearing_temp":        avgBearingTemp,
					"bearing_temp_score":      bearingTempScore,
					"bearing_temp_slope":      slope,
				}
			case "motor":
				motorTempSlope := linearRegressionSlopeTime(records, func(r models.PumpHealthData) float64 {
					return r.MotorTemperature
				})
				maxDev, motorTempScore := computeMotorTempScore(records)
				slope = motorTempSlope
				healthScore = motorTempScore
				features = map[string]interface{}{
					"motor_temp_slope":        motorTempSlope,
					"motor_temp_max_deviation": maxDev,
					"motor_temp_score":        motorTempScore,
				}
			case "cooling_system":
				coolingTempSlope := linearRegressionSlopeTime(records, func(r models.PumpHealthData) float64 {
					return r.CoolingWaterTemperature
				})
				coolScore, ratio := computeCoolingScore(records)
				slope = coolingTempSlope
				healthScore = coolScore
				features = map[string]interface{}{
					"cooling_temp_slope":      coolingTempSlope,
					"cooling_motor_temp_ratio": ratio,
					"cooling_score":           coolScore,
				}
			case "oil_system":
				oilSlope := linearRegressionSlopeTime(records, func(r models.PumpHealthData) float64 {
					return r.OilPressure
				})
				oilScore, deviation := computeOilScore(records)
				slope = oilSlope
				healthScore = oilScore
				features = map[string]interface{}{
					"oil_pressure_slope":      oilSlope,
					"oil_pressure_deviation":  deviation,
					"oil_pressure_score":      oilScore,
				}
			}

			rul := healthScore * 8760.0
			if slope > 0 {
				penalty := math.Min(slope*100.0, rul*0.5)
				rul -= penalty
			}
			if rul < 0 {
				rul = 0
			}

			riskLevel := "low"
			if healthScore < 0.4 {
				riskLevel = "high"
			} else if healthScore < 0.7 {
				riskLevel = "medium"
			}

			urgency := int(math.Round(10.0 * (1.0 - healthScore)))
			if urgency < 1 {
				urgency = 1
			}
			if urgency > 10 {
				urgency = 10
			}

			recommendation := buildRecommendation(riskLevel, comp, stationName)

			featuresJSON, err := json.Marshal(features)
			if err != nil {
				log.Printf("marshal features for station %d component %s: %v", stationID, comp, err)
				continue
			}

			_, err = p.db.Pool.Exec(ctx,
				"INSERT INTO pump_rul_predictions (pump_station_id, component_name, health_score, remaining_useful_life_hours, risk_level, maintenance_urgency, features, recommendation, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())",
				stationID, comp, healthScore, rul, riskLevel, urgency, featuresJSON, recommendation,
			)
			if err != nil {
				log.Printf("insert prediction for station %d component %s: %v", stationID, comp, err)
				continue
			}

			prediction := models.PumpRULPrediction{
				PumpStationID:            stationID,
				PumpStationName:          stationName,
				ComponentName:            comp,
				HealthScore:              healthScore,
				RemainingUsefulLifeHours: rul,
				RiskLevel:                riskLevel,
				MaintenanceUrgency:       urgency,
				Features:                 json.RawMessage(featuresJSON),
				Recommendation:           recommendation,
			}
			allPredictions = append(allPredictions, prediction)
		}
	}

	if len(allPredictions) > 0 {
		p.hub.Broadcast("pump_rul_prediction", allPredictions)
	}

	return allPredictions, nil
}

func computeVibrationScore(records []models.PumpHealthData) (float64, float64) {
	augmented := augmentRecords(records, 10)
	var totalMag float64
	for _, r := range augmented {
		mag := math.Sqrt(r.VibrationX*r.VibrationX + r.VibrationY*r.VibrationY + r.VibrationZ*r.VibrationZ)
		totalMag += mag
	}
	avgMag := totalMag / float64(len(augmented))
	priorScore := 0.7
	rawScore := 1.0
	if avgMag < 2.0 {
		rawScore = 1.0
	} else if avgMag < 4.0 {
		rawScore = 0.6
	} else {
		rawScore = 0.2
	}
	weight := math.Min(float64(len(records))/50.0, 1.0)
	score := weight*rawScore + (1-weight)*priorScore
	return avgMag, score
}

func computeBearingTempScore(records []models.PumpHealthData) (float64, float64) {
	augmented := augmentRecords(records, 10)
	var total float64
	for _, r := range augmented {
		total += r.BearingTemperature
	}
	avg := total / float64(len(augmented))
	priorScore := 0.7
	rawScore := 1.0
	if avg < 55 {
		rawScore = 1.0
	} else if avg < 70 {
		rawScore = 0.5
	} else {
		rawScore = 0.1
	}
	weight := math.Min(float64(len(records))/50.0, 1.0)
	score := weight*rawScore + (1-weight)*priorScore
	return avg, score
}

func computeMotorTempScore(records []models.PumpHealthData) (float64, float64) {
	augmented := augmentRecords(records, 10)
	var baseline float64
	n := len(augmented)
	half := n / 2
	if half == 0 {
		half = 1
	}
	for i := 0; i < half; i++ {
		baseline += augmented[i].MotorTemperature
	}
	baseline /= float64(half)

	var maxDev float64
	var totalScore float64
	for _, r := range augmented {
		dev := math.Abs(r.MotorTemperature - baseline)
		if dev > maxDev {
			maxDev = dev
		}
		if r.MotorTemperature < 70 {
			totalScore += 1.0
		} else if r.MotorTemperature < 85 {
			totalScore += 0.5
		} else {
			totalScore += 0.1
		}
	}
	score := totalScore / float64(n)
	priorScore := 0.7
	weight := math.Min(float64(len(records))/50.0, 1.0)
	score = weight*score + (1-weight)*priorScore
	return maxDev, score
}

func computeCoolingScore(records []models.PumpHealthData) (float64, float64) {
	augmented := augmentRecords(records, 10)
	var totalScore float64
	var totalRatio float64
	for _, r := range augmented {
		ratio := 0.0
		if r.MotorTemperature > 0 {
			ratio = r.CoolingWaterTemperature / r.MotorTemperature
		}
		totalRatio += ratio

		if r.CoolingWaterTemperature < 28 {
			totalScore += 1.0
		} else if r.CoolingWaterTemperature < 35 {
			totalScore += 0.5
		} else {
			totalScore += 0.1
		}
	}
	n := float64(len(augmented))
	score := totalScore / n
	priorScore := 0.7
	weight := math.Min(float64(len(records))/50.0, 1.0)
	score = weight*score + (1-weight)*priorScore
	avgRatio := totalRatio / n
	return score, avgRatio
}

func computeOilScore(records []models.PumpHealthData) (float64, float64) {
	augmented := augmentRecords(records, 10)
	var totalDev float64
	var totalScore float64
	nominal := 0.4
	for _, r := range augmented {
		dev := math.Abs(r.OilPressure - nominal)
		totalDev += dev

		if r.OilPressure >= 0.3 && r.OilPressure <= 0.5 {
			totalScore += 1.0
		} else if (r.OilPressure >= 0.2 && r.OilPressure < 0.3) || (r.OilPressure > 0.5 && r.OilPressure <= 0.6) {
			totalScore += 0.5
		} else {
			totalScore += 0.1
		}
	}
	n := float64(len(augmented))
	score := totalScore / n
	priorScore := 0.7
	weight := math.Min(float64(len(records))/50.0, 1.0)
	score = weight*score + (1-weight)*priorScore
	avgDev := totalDev / n
	return score, avgDev
}

func augmentRecords(records []models.PumpHealthData, minCount int) []models.PumpHealthData {
	if len(records) >= minCount {
		return records
	}
	augmented := make([]models.PumpHealthData, len(records))
	copy(augmented, records)
	needed := minCount - len(records)
	for i := 0; i < needed; i++ {
		src := records[i%len(records)]
		augmented = append(augmented, models.PumpHealthData{
			VibrationX:              src.VibrationX + (pseudoRandom(i+1)-0.5)*0.1*math.Abs(src.VibrationX+0.01),
			VibrationY:              src.VibrationY + (pseudoRandom(i+2)-0.5)*0.1*math.Abs(src.VibrationY+0.01),
			VibrationZ:              src.VibrationZ + (pseudoRandom(i+3)-0.5)*0.1*math.Abs(src.VibrationZ+0.01),
			BearingTemperature:      src.BearingTemperature + (pseudoRandom(i+4)-0.5)*2.0,
			MotorTemperature:        src.MotorTemperature + (pseudoRandom(i+5)-0.5)*2.0,
			CoolingWaterTemperature: src.CoolingWaterTemperature + (pseudoRandom(i+6)-0.5)*1.0,
			OilPressure:             src.OilPressure + (pseudoRandom(i+7)-0.5)*0.02,
			RecordedAt:              src.RecordedAt.Add(-time.Duration(i+1) * time.Hour),
		})
	}
	return augmented
}

func pseudoRandom(seed int) float64 {
	x := float64(seed+1) * 12345.6789
	x = x * x
	return x - math.Floor(x)
}

func linearRegressionSlopeTime(records []models.PumpHealthData, valueFn func(models.PumpHealthData) float64) float64 {
	n := len(records)
	if n < 2 {
		return 0
	}
	baseTime := records[0].RecordedAt
	var sumX, sumY, sumXY, sumX2 float64
	for _, r := range records {
		x := r.RecordedAt.Sub(baseTime).Hours()
		y := valueFn(r)
		sumX += x
		sumY += y
		sumXY += x * y
		sumX2 += x * x
	}
	denom := float64(n)*sumX2 - sumX*sumX
	if denom == 0 {
		return 0
	}
	slope := (float64(n)*sumXY - sumX*sumY) / denom
	lambda := 0.1 * float64(n)
	if lambda > 0 {
		regularizedSlope := slope / (1.0 + lambda/float64(n))
		absSlope := math.Abs(slope)
		if absSlope > 0 && math.Abs(regularizedSlope)/absSlope < 0.1 {
			return slope * 0.1
		}
		slope = regularizedSlope
	}
	return slope
}

func buildRecommendation(riskLevel, component, stationName string) string {
	switch riskLevel {
	case "high":
		return fmt.Sprintf("URGENT: %s %s at station %s requires immediate inspection and maintenance", component, riskLevel, stationName)
	case "medium":
		return fmt.Sprintf("WARNING: %s %s at station %s should be scheduled for maintenance soon", component, riskLevel, stationName)
	default:
		return fmt.Sprintf("OK: %s at station %s is operating within normal parameters", component, stationName)
	}
}
