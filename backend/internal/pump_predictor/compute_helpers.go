package pump_predictor

import (
	"math"

	"gas-drainage-system/internal/models"
)

func VibrationScore(records []models.PumpHealthData) (float64, float64) {
	return computeVibrationScore(records)
}

func BearingTempScore(records []models.PumpHealthData) (float64, float64) {
	return computeBearingTempScore(records)
}

func MotorTempScore(records []models.PumpHealthData) (float64, float64) {
	return computeMotorTempScore(records)
}

func CoolingScore(records []models.PumpHealthData) (float64, float64) {
	return computeCoolingScore(records)
}

func OilScore(records []models.PumpHealthData) (float64, float64) {
	return computeOilScore(records)
}

func LinearRegressionSlope(records []models.PumpHealthData, valueFn func(models.PumpHealthData) float64) float64 {
	return linearRegressionSlopeTime(records, valueFn)
}

func BuildRecommendation(riskLevel, component, stationName string) string {
	return buildRecommendation(riskLevel, component, stationName)
}

func ComputeRUL(healthScore, slope float64) float64 {
	rul := healthScore * 8760.0
	if slope > 0 {
		penalty := math.Min(slope*100.0, rul*0.5)
		rul -= penalty
	}
	if rul < 0 {
		rul = 0
	}
	return rul
}

func ClassifyRisk(healthScore float64) string {
	if healthScore < 0.4 {
		return "high"
	} else if healthScore < 0.7 {
		return "medium"
	}
	return "low"
}

func ComputeUrgency(healthScore float64) int {
	urgency := int(math.Round(10.0 * (1.0 - healthScore)))
	if urgency < 1 {
		urgency = 1
	}
	if urgency > 10 {
		urgency = 10
	}
	return urgency
}
