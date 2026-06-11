package pump_predictor_test

import (
	"math"
	"testing"
	"time"

	"gas-drainage-system/internal/models"
	"gas-drainage-system/internal/pump_predictor"
)

func makeHealthRecords(n int, vibX, vibY, vibZ, bearingTemp, motorTemp, coolingTemp, oilPressure float64) []models.PumpHealthData {
	records := make([]models.PumpHealthData, n)
	baseTime := time.Now().Add(-time.Duration(n) * time.Hour)
	for i := 0; i < n; i++ {
		records[i] = models.PumpHealthData{
			VibrationX:              vibX,
			VibrationY:              vibY,
			VibrationZ:              vibZ,
			BearingTemperature:      bearingTemp,
			MotorTemperature:        motorTemp,
			CoolingWaterTemperature: coolingTemp,
			OilPressure:             oilPressure,
			RecordedAt:              baseTime.Add(time.Duration(i) * time.Hour),
		}
	}
	return records
}

func makeDegradedRecords(n int, startVib, endVib, startBearingTemp, endBearingTemp float64) []models.PumpHealthData {
	records := make([]models.PumpHealthData, n)
	baseTime := time.Now().Add(-time.Duration(n) * time.Hour)
	for i := 0; i < n; i++ {
		frac := 0.0
		if n > 1 {
			frac = float64(i) / float64(n-1)
		}
		vib := startVib + frac*(endVib-startVib)
		temp := startBearingTemp + frac*(endBearingTemp-startBearingTemp)
		records[i] = models.PumpHealthData{
			VibrationX:              vib,
			VibrationY:              0,
			VibrationZ:              0,
			BearingTemperature:      temp,
			MotorTemperature:        60,
			CoolingWaterTemperature: 25,
			OilPressure:             0.4,
			RecordedAt:              baseTime.Add(time.Duration(i) * time.Hour),
		}
	}
	return records
}

func TestVibrationScore_LowVibration(t *testing.T) {
	records := makeHealthRecords(50, 1.0, 0, 0, 50, 60, 25, 0.4)
	_, score := pump_predictor.VibrationScore(records)
	if math.Abs(score-1.0) > 0.01 {
		t.Errorf("expected score ~1.0 for low vibration with enough data, got %f", score)
	}
}

func TestVibrationScore_MediumVibration(t *testing.T) {
	records := makeHealthRecords(50, 3.0, 0, 0, 50, 60, 25, 0.4)
	_, score := pump_predictor.VibrationScore(records)
	if math.Abs(score-0.6) > 0.01 {
		t.Errorf("expected score ~0.6 for medium vibration with enough data, got %f", score)
	}
}

func TestVibrationScore_HighVibration(t *testing.T) {
	records := makeHealthRecords(50, 5.0, 0, 0, 50, 60, 25, 0.4)
	_, score := pump_predictor.VibrationScore(records)
	if math.Abs(score-0.2) > 0.01 {
		t.Errorf("expected score ~0.2 for high vibration with enough data, got %f", score)
	}
}

func TestVibrationScore_BoundaryAt2(t *testing.T) {
	records := makeHealthRecords(50, 2.0, 0, 0, 50, 60, 25, 0.4)
	_, score := pump_predictor.VibrationScore(records)
	if math.Abs(score-0.6) > 0.01 {
		t.Errorf("expected score ~0.6 at boundary 2.0 (>=2 falls into warning), got %f", score)
	}
}

func TestVibrationScore_BoundaryAt4(t *testing.T) {
	records := makeHealthRecords(50, 4.0, 0, 0, 50, 60, 25, 0.4)
	_, score := pump_predictor.VibrationScore(records)
	if math.Abs(score-0.2) > 0.01 {
		t.Errorf("expected score ~0.2 at boundary 4.0 (>=4 falls into critical), got %f", score)
	}
}

func TestVibrationScore_SmallDataPriorSmoothing(t *testing.T) {
	records := makeHealthRecords(5, 5.0, 0, 0, 50, 60, 25, 0.4)
	_, score := pump_predictor.VibrationScore(records)
	if score <= 0.2 || score >= 0.7 {
		t.Errorf("expected score between raw(0.2) and prior(0.7) for small data, got %f", score)
	}
}

func TestBearingTempScore_LowTemp(t *testing.T) {
	records := makeHealthRecords(50, 1.0, 0, 0, 45, 60, 25, 0.4)
	_, score := pump_predictor.BearingTempScore(records)
	if math.Abs(score-1.0) > 0.01 {
		t.Errorf("expected score ~1.0 for low bearing temp, got %f", score)
	}
}

func TestBearingTempScore_MediumTemp(t *testing.T) {
	records := makeHealthRecords(50, 1.0, 0, 0, 60, 60, 25, 0.4)
	_, score := pump_predictor.BearingTempScore(records)
	if math.Abs(score-0.5) > 0.01 {
		t.Errorf("expected score ~0.5 for medium bearing temp, got %f", score)
	}
}

func TestBearingTempScore_HighTemp(t *testing.T) {
	records := makeHealthRecords(50, 1.0, 0, 0, 75, 60, 25, 0.4)
	_, score := pump_predictor.BearingTempScore(records)
	if math.Abs(score-0.1) > 0.01 {
		t.Errorf("expected score ~0.1 for high bearing temp, got %f", score)
	}
}

func TestBearingTempScore_SmallDataPriorSmoothing(t *testing.T) {
	records := makeHealthRecords(5, 1.0, 0, 0, 75, 60, 25, 0.4)
	_, score := pump_predictor.BearingTempScore(records)
	if score <= 0.1 || score >= 0.7 {
		t.Errorf("expected score between raw(0.1) and prior(0.7) for small data, got %f", score)
	}
}

func TestMotorTempScore_Normal(t *testing.T) {
	records := makeHealthRecords(50, 1.0, 0, 0, 50, 60, 25, 0.4)
	_, score := pump_predictor.MotorTempScore(records)
	if math.Abs(score-1.0) > 0.01 {
		t.Errorf("expected score ~1.0 for normal motor temps, got %f", score)
	}
}

func TestMotorTempScore_Overheating(t *testing.T) {
	records := makeHealthRecords(50, 1.0, 0, 0, 50, 90, 25, 0.4)
	_, score := pump_predictor.MotorTempScore(records)
	if math.Abs(score-0.1) > 0.01 {
		t.Errorf("expected score ~0.1 for overheating motor temps, got %f", score)
	}
}

func TestMotorTempScore_Mixed(t *testing.T) {
	records := makeHealthRecords(25, 1.0, 0, 0, 50, 65, 25, 0.4)
	hotRecords := makeHealthRecords(25, 1.0, 0, 0, 50, 90, 25, 0.4)
	allRecords := append(records, hotRecords...)
	_, score := pump_predictor.MotorTempScore(allRecords)
	if math.Abs(score-0.55) > 0.02 {
		t.Errorf("expected score ~0.55 for mixed motor temps, got %f", score)
	}
}

func TestCoolingScore_Normal(t *testing.T) {
	records := makeHealthRecords(50, 1.0, 0, 0, 50, 60, 25, 0.4)
	score, _ := pump_predictor.CoolingScore(records)
	if math.Abs(score-1.0) > 0.01 {
		t.Errorf("expected score ~1.0 for normal cooling temps, got %f", score)
	}
}

func TestCoolingScore_Overheating(t *testing.T) {
	records := makeHealthRecords(50, 1.0, 0, 0, 50, 60, 40, 0.4)
	score, _ := pump_predictor.CoolingScore(records)
	if math.Abs(score-0.1) > 0.01 {
		t.Errorf("expected score ~0.1 for overheating cooling temps, got %f", score)
	}
}

func TestOilScore_NormalRange(t *testing.T) {
	records := makeHealthRecords(50, 1.0, 0, 0, 50, 60, 25, 0.4)
	score, _ := pump_predictor.OilScore(records)
	if math.Abs(score-1.0) > 0.01 {
		t.Errorf("expected score ~1.0 for normal oil pressure, got %f", score)
	}
}

func TestOilScore_LowPressure(t *testing.T) {
	records := makeHealthRecords(50, 1.0, 0, 0, 50, 60, 25, 0.15)
	score, _ := pump_predictor.OilScore(records)
	if math.Abs(score-0.1) > 0.01 {
		t.Errorf("expected score ~0.1 for low oil pressure, got %f", score)
	}
}

func TestOilScore_WarningLowRange(t *testing.T) {
	records := makeHealthRecords(50, 1.0, 0, 0, 50, 60, 25, 0.25)
	score, _ := pump_predictor.OilScore(records)
	if math.Abs(score-0.5) > 0.01 {
		t.Errorf("expected score ~0.5 for warning low oil pressure, got %f", score)
	}
}

func TestLinearRegression_IncreasingTrend(t *testing.T) {
	n := 10
	records := make([]models.PumpHealthData, n)
	baseTime := time.Now().Add(-time.Duration(n) * time.Hour)
	for i := 0; i < n; i++ {
		records[i] = models.PumpHealthData{
			BearingTemperature: float64(i) * 1.0,
			RecordedAt:         baseTime.Add(time.Duration(i) * time.Hour),
		}
	}
	slope := pump_predictor.LinearRegressionSlope(records, func(r models.PumpHealthData) float64 {
		return r.BearingTemperature
	})
	if slope <= 0 {
		t.Errorf("expected positive slope for increasing trend, got %f", slope)
	}
	if slope > 2.0 {
		t.Errorf("regularized slope should be dampened, got %f", slope)
	}
}

func TestLinearRegression_LargeSampleLessRegularization(t *testing.T) {
	n := 100
	records := make([]models.PumpHealthData, n)
	baseTime := time.Now().Add(-time.Duration(n) * time.Hour)
	for i := 0; i < n; i++ {
		records[i] = models.PumpHealthData{
			BearingTemperature: float64(i) * 1.0,
			RecordedAt:         baseTime.Add(time.Duration(i) * time.Hour),
		}
	}
	slope := pump_predictor.LinearRegressionSlope(records, func(r models.PumpHealthData) float64 {
		return r.BearingTemperature
	})
	if slope <= 0 {
		t.Errorf("expected positive slope for large sample, got %f", slope)
	}
}

func TestLinearRegression_StableTrend(t *testing.T) {
	records := makeHealthRecords(10, 1.0, 0, 0, 50, 60, 25, 0.4)
	slope := pump_predictor.LinearRegressionSlope(records, func(r models.PumpHealthData) float64 {
		return r.BearingTemperature
	})
	if math.Abs(slope) > 0.001 {
		t.Errorf("expected slope ~0 for stable trend, got %f", slope)
	}
}

func TestLinearRegression_SinglePoint(t *testing.T) {
	records := makeHealthRecords(1, 1.0, 0, 0, 50, 60, 25, 0.4)
	slope := pump_predictor.LinearRegressionSlope(records, func(r models.PumpHealthData) float64 {
		return r.BearingTemperature
	})
	if slope != 0 {
		t.Errorf("expected slope 0 for single point, got %f", slope)
	}
}

func TestComputeRUL_Healthy(t *testing.T) {
	rul := pump_predictor.ComputeRUL(0.9, 0)
	expected := 0.9 * 8760.0
	if math.Abs(rul-expected) > 1e-9 {
		t.Errorf("expected RUL %f, got %f", expected, rul)
	}
}

func TestComputeRUL_WithDegradationSlope(t *testing.T) {
	rul := pump_predictor.ComputeRUL(0.8, 0.5)
	penalty := math.Min(0.5*100.0, 0.8*8760.0*0.5)
	expected := 0.8*8760.0 - penalty
	if math.Abs(rul-expected) > 1e-9 {
		t.Errorf("expected RUL %f, got %f", expected, rul)
	}
}

func TestComputeRUL_ZeroHealth(t *testing.T) {
	rul := pump_predictor.ComputeRUL(0, 0)
	if rul != 0 {
		t.Errorf("expected RUL 0 for zero health, got %f", rul)
	}
}

func TestComputeRUL_LargeSlopeClamp(t *testing.T) {
	rul := pump_predictor.ComputeRUL(0.5, 100)
	penalty := math.Min(100*100.0, 0.5*8760.0*0.5)
	expected := 0.5*8760.0 - penalty
	if math.Abs(rul-expected) > 1e-9 {
		t.Errorf("expected RUL %f, got %f", expected, rul)
	}
}

func TestClassifyRisk_Levels(t *testing.T) {
	cases := []struct {
		score    float64
		expected string
	}{
		{0.2, "high"},
		{0.5, "medium"},
		{0.8, "low"},
	}
	for _, tc := range cases {
		result := pump_predictor.ClassifyRisk(tc.score)
		if result != tc.expected {
			t.Errorf("ClassifyRisk(%f) = %q, want %q", tc.score, result, tc.expected)
		}
	}
}

func TestClassifyRisk_Boundary(t *testing.T) {
	if pump_predictor.ClassifyRisk(0.4) != "medium" {
		t.Errorf("ClassifyRisk(0.4) should be medium")
	}
	if pump_predictor.ClassifyRisk(0.7) != "low" {
		t.Errorf("ClassifyRisk(0.7) should be low")
	}
}

func TestComputeUrgency_Range(t *testing.T) {
	if pump_predictor.ComputeUrgency(1.0) != 1 {
		t.Errorf("ComputeUrgency(1.0) should be 1, got %d", pump_predictor.ComputeUrgency(1.0))
	}
	if pump_predictor.ComputeUrgency(0.0) != 10 {
		t.Errorf("ComputeUrgency(0.0) should be 10, got %d", pump_predictor.ComputeUrgency(0.0))
	}
	if pump_predictor.ComputeUrgency(0.5) != 5 {
		t.Errorf("ComputeUrgency(0.5) should be 5, got %d", pump_predictor.ComputeUrgency(0.5))
	}
}

func TestBuildRecommendation_Levels(t *testing.T) {
	high := pump_predictor.BuildRecommendation("high", "bearing", "Station-A")
	if !contains(high, "URGENT") || !contains(high, "bearing") || !contains(high, "Station-A") {
		t.Errorf("high recommendation missing expected keywords, got: %s", high)
	}
	medium := pump_predictor.BuildRecommendation("medium", "motor", "Station-B")
	if !contains(medium, "WARNING") || !contains(medium, "motor") || !contains(medium, "Station-B") {
		t.Errorf("medium recommendation missing expected keywords, got: %s", medium)
	}
	low := pump_predictor.BuildRecommendation("low", "cooling_system", "Station-C")
	if !contains(low, "OK") || !contains(low, "cooling_system") || !contains(low, "Station-C") {
		t.Errorf("low recommendation missing expected keywords, got: %s", low)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestEndToEnd_BearingDegradation(t *testing.T) {
	records := makeDegradedRecords(24*7, 1.0, 5.0, 40, 80)
	_, vibScore := pump_predictor.VibrationScore(records)
	_, bearingScore := pump_predictor.BearingTempScore(records)
	healthScore := (vibScore + bearingScore) / 2.0
	slope := pump_predictor.LinearRegressionSlope(records, func(r models.PumpHealthData) float64 {
		return r.BearingTemperature
	})
	rul := pump_predictor.ComputeRUL(healthScore, slope)
	if healthScore >= 0.7 {
		t.Errorf("degraded data should have low health score, got %f", healthScore)
	}
	if rul <= 0 {
		t.Errorf("RUL should be positive, got %f", rul)
	}
	healthyRUL := pump_predictor.ComputeRUL(0.9, 0)
	if rul >= healthyRUL {
		t.Errorf("degraded RUL (%f) should be less than healthy RUL (%f)", rul, healthyRUL)
	}
}

func TestEndToEnd_MaintenanceOrdering(t *testing.T) {
	healthyRecords := makeHealthRecords(50, 1.0, 0, 0, 45, 60, 25, 0.4)
	degradedRecords := makeHealthRecords(50, 5.0, 0, 0, 80, 90, 40, 0.15)
	_, vibH := pump_predictor.VibrationScore(healthyRecords)
	_, bearH := pump_predictor.BearingTempScore(healthyRecords)
	healthScoreH := (vibH + bearH) / 2.0
	urgencyH := pump_predictor.ComputeUrgency(healthScoreH)
	_, vibD := pump_predictor.VibrationScore(degradedRecords)
	_, bearD := pump_predictor.BearingTempScore(degradedRecords)
	healthScoreD := (vibD + bearD) / 2.0
	urgencyD := pump_predictor.ComputeUrgency(healthScoreD)
	if urgencyD <= urgencyH {
		t.Errorf("degraded urgency (%d) should be higher than healthy urgency (%d)", urgencyD, urgencyH)
	}
}

func TestEndToEnd_PredictionStability(t *testing.T) {
	records := makeHealthRecords(50, 1.5, 0.5, 0.3, 50, 65, 27, 0.4)
	var scores []float64
	for i := 0; i < 5; i++ {
		_, vibScore := pump_predictor.VibrationScore(records)
		_, bearScore := pump_predictor.BearingTempScore(records)
		healthScore := (vibScore + bearScore) / 2.0
		scores = append(scores, healthScore)
	}
	for i := 1; i < len(scores); i++ {
		if scores[i] != scores[0] {
			t.Errorf("prediction not deterministic: run 0 = %f, run %d = %f", scores[0], i, scores[i])
		}
	}
}

func TestDataAugmentation_SmallDataset(t *testing.T) {
	smallRecords := makeHealthRecords(3, 1.0, 0, 0, 50, 60, 25, 0.4)
	_, score := pump_predictor.VibrationScore(smallRecords)
	if score < 0.5 {
		t.Errorf("augmented small dataset should have smoothed score >= 0.5, got %f", score)
	}
}

func TestRegularization_DampensOverfitSlope(t *testing.T) {
	n := 5
	records := make([]models.PumpHealthData, n)
	baseTime := time.Now().Add(-time.Duration(n) * time.Hour)
	for i := 0; i < n; i++ {
		records[i] = models.PumpHealthData{
			BearingTemperature: float64(i) * 5.0,
			RecordedAt:         baseTime.Add(time.Duration(i) * time.Hour),
		}
	}
	slope := pump_predictor.LinearRegressionSlope(records, func(r models.PumpHealthData) float64 {
		return r.BearingTemperature
	})
	if slope > 5.0 {
		t.Errorf("L2 regularization should dampen slope for small sample, got %f", slope)
	}
}
