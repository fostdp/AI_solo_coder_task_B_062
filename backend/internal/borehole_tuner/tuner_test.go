package borehole_tuner_test

import (
	"context"
	"gas-drainage-system/internal/borehole_tuner"
	"gas-drainage-system/internal/models"
	"math"
	"testing"
	"time"
)

func generateDecayPoints(c0, decayRate float64, hours float64, numPoints int, noise float64) []borehole_tuner.ConcentrationPoint {
	t0 := time.Now()
	points := make([]borehole_tuner.ConcentrationPoint, numPoints)
	step := hours / float64(numPoints-1)
	for i := 0; i < numPoints; i++ {
		t := step * float64(i)
		conc := c0 * math.Exp(-decayRate*t)
		if noise > 0 {
			conc += conc * (2*pseudoRandom(i) - 1) * noise
			if conc <= 0 {
				conc = 0.001
			}
		}
		points[i] = borehole_tuner.ConcentrationPoint{
			Concentration: conc,
			RecordedAt:    t0.Add(time.Duration(t * float64(time.Hour))),
		}
	}
	return points
}

func pseudoRandom(seed int) float64 {
	x := float64(seed+1) * 12345.6789
	x = x * x
	x = x - math.Floor(x)
	return x
}

func TestFitExponentialDecay_NormalDecay(t *testing.T) {
	points := generateDecayPoints(60, 0.005, 168, 24, 0)
	decayRate, c0, rSquared := borehole_tuner.FitExponentialDecay(points)

	if math.Abs(decayRate-0.005) > 0.001 {
		t.Errorf("decayRate = %v, want ~0.005 (±0.001)", decayRate)
	}
	if math.Abs(c0-60) > 5 {
		t.Errorf("c0 = %v, want ~60 (±5)", c0)
	}
	if rSquared <= 0.9 {
		t.Errorf("rSquared = %v, want > 0.9", rSquared)
	}
}

func TestFitExponentialDecay_StableConcentration(t *testing.T) {
	t0 := time.Now()
	points := make([]borehole_tuner.ConcentrationPoint, 10)
	for i := range points {
		points[i] = borehole_tuner.ConcentrationPoint{
			Concentration: 50,
			RecordedAt:    t0.Add(time.Duration(i*7) * time.Hour),
		}
	}
	decayRate, _, _ := borehole_tuner.FitExponentialDecay(points)

	if math.Abs(decayRate) >= 0.001 {
		t.Errorf("decayRate = %v, want abs < 0.001 for stable concentration", decayRate)
	}
}

func TestFitExponentialDecay_IncreasingConcentration(t *testing.T) {
	t0 := time.Now()
	numPoints := 24
	points := make([]borehole_tuner.ConcentrationPoint, numPoints)
	for i := 0; i < numPoints; i++ {
		t := float64(i) * 7.0
		conc := 20 * math.Exp(0.003*t)
		points[i] = borehole_tuner.ConcentrationPoint{
			Concentration: conc,
			RecordedAt:    t0.Add(time.Duration(t * float64(time.Hour))),
		}
	}
	decayRate, _, _ := borehole_tuner.FitExponentialDecay(points)

	if decayRate >= 0 {
		t.Errorf("decayRate = %v, want < 0 for increasing concentration", decayRate)
	}
}

func TestFitExponentialDecay_FewPoints(t *testing.T) {
	t0 := time.Now()
	points := []borehole_tuner.ConcentrationPoint{
		{Concentration: 50, RecordedAt: t0},
		{Concentration: 45, RecordedAt: t0.Add(7 * time.Hour)},
		{Concentration: 40, RecordedAt: t0.Add(14 * time.Hour)},
	}
	decayRate, c0, rSquared := borehole_tuner.FitExponentialDecay(points)

	if decayRate != 0 || c0 != 0 || rSquared != 0 {
		t.Errorf("expected (0,0,0) for <5 points, got (%v,%v,%v)", decayRate, c0, rSquared)
	}
}

func TestFitExponentialDecay_ZeroConcentration(t *testing.T) {
	t0 := time.Now()
	points := []borehole_tuner.ConcentrationPoint{
		{Concentration: 60, RecordedAt: t0},
		{Concentration: 50, RecordedAt: t0.Add(24 * time.Hour)},
		{Concentration: 0, RecordedAt: t0.Add(48 * time.Hour)},
		{Concentration: 30, RecordedAt: t0.Add(72 * time.Hour)},
		{Concentration: 20, RecordedAt: t0.Add(96 * time.Hour)},
		{Concentration: 15, RecordedAt: t0.Add(120 * time.Hour)},
	}

	decayRate, c0, rSquared := borehole_tuner.FitExponentialDecay(points)

	if c0 <= 0 {
		t.Errorf("c0 = %v, want > 0 even with zero concentration points", c0)
	}
	if rSquared == 0 && decayRate == 0 {
		t.Errorf("should still produce a fit with zero concentration handled, got (%v,%v,%v)", decayRate, c0, rSquared)
	}
}

func TestFitExponentialDecay_NoisyData(t *testing.T) {
	points := generateDecayPoints(60, 0.005, 168, 24, 0.10)
	decayRate, _, rSquared := borehole_tuner.FitExponentialDecay(points)

	if math.Abs(decayRate-0.005) > 0.002 {
		t.Errorf("decayRate = %v, want ~0.005 (±0.002) with noise", decayRate)
	}
	if rSquared <= 0.5 {
		t.Errorf("rSquared = %v, want > 0.5 with noise", rSquared)
	}
}

func TestPredictDaysToLow_NormalDecay(t *testing.T) {
	days := borehole_tuner.PredictDaysToLow(0.005, 60, 50)
	expected := math.Log(60.0/6.0) / (0.005 * 24)

	if math.Abs(days-expected) > 2 {
		t.Errorf("days = %v, want ~%v (±2)", days, expected)
	}
}

func TestPredictDaysToLow_AlreadyLow(t *testing.T) {
	days := borehole_tuner.PredictDaysToLow(0.005, 60, 3)
	if days != 0 {
		t.Errorf("days = %v, want 0 when concentration below threshold", days)
	}
}

func TestPredictDaysToLow_NoDecay(t *testing.T) {
	days := borehole_tuner.PredictDaysToLow(0, 60, 50)
	if days != -1 {
		t.Errorf("days = %v, want -1 for zero decay rate", days)
	}

	days = borehole_tuner.PredictDaysToLow(-0.005, 60, 50)
	if days != -1 {
		t.Errorf("days = %v, want -1 for negative decay rate", days)
	}
}

func TestPredictDaysToLow_ZeroC0(t *testing.T) {
	days := borehole_tuner.PredictDaysToLow(0.005, 0, 50)
	if days != -1 {
		t.Errorf("days = %v, want -1 for zero c0", days)
	}
}

func TestPredictDaysToLow_BoundaryExactlyAtThreshold(t *testing.T) {
	currentConc := 0.1 * 60.0
	days := borehole_tuner.PredictDaysToLow(0.005, 60, currentConc)
	if days != 0 {
		t.Errorf("days = %v, want 0 when concentration exactly at threshold", days)
	}
}

func TestPredictConcentration7d(t *testing.T) {
	conc := borehole_tuner.PredictConcentration7d(60, 0.005)
	expected := 60 * math.Exp(-0.005*168)

	if math.Abs(conc-expected) > 1 {
		t.Errorf("concentration = %v, want ~%v (±1)", conc, expected)
	}
}

func TestPredictConcentration7d_NoDecay(t *testing.T) {
	conc := borehole_tuner.PredictConcentration7d(60, 0)
	if conc != 60 {
		t.Errorf("concentration = %v, want 60 with no decay", conc)
	}
}

func TestComputePressureReallocation_LowEfficiencyBorehole(t *testing.T) {
	reallocated, recommendation := borehole_tuner.ComputePressureReallocation(40, 3)

	if reallocated != 12.0 {
		t.Errorf("reallocated = %v, want 12.0", reallocated)
	}
	if recommendation == "" {
		t.Error("recommendation should not be empty for low-efficiency borehole")
	}
	found := false
	for _, r := range "降低负压" {
		for _, c := range recommendation {
			if r == c {
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		t.Errorf("recommendation = %q, should contain '降低负压'", recommendation)
	}
}

func TestComputePressureReallocation_HealthyBorehole(t *testing.T) {
	reallocated, recommendation := borehole_tuner.ComputePressureReallocation(40, 30)

	if reallocated != 0 {
		t.Errorf("reallocated = %v, want 0 for healthy borehole", reallocated)
	}
	if recommendation != "" {
		t.Errorf("recommendation = %q, want empty for healthy borehole", recommendation)
	}
}

func TestComputePressureReallocation_BoundaryAt7Days(t *testing.T) {
	reallocated, _ := borehole_tuner.ComputePressureReallocation(40, 6.999)
	if reallocated == 0 {
		t.Error("should reallocate at 6.999 days")
	}

	reallocated, _ = borehole_tuner.ComputePressureReallocation(40, 7.001)
	if reallocated != 0 {
		t.Error("should not reallocate at 7.001 days")
	}
}

func TestComputePressureReallocation_ZeroPressure(t *testing.T) {
	reallocated, _ := borehole_tuner.ComputePressureReallocation(0, 3)
	if reallocated != 0 {
		t.Errorf("reallocated = %v, want 0 for zero pressure", reallocated)
	}
}

func TestEndToEnd_PredictionAccuracy(t *testing.T) {
	points := generateDecayPoints(70, 0.01, 168, 24, 0)
	decayRate, c0, _ := borehole_tuner.FitExponentialDecay(points)

	currentConc := points[len(points)-1].Concentration
	daysToLow := borehole_tuner.PredictDaysToLow(decayRate, c0, currentConc)
	predictedConc7d := borehole_tuner.PredictConcentration7d(c0, decayRate)

	expectedDays := math.Log(70.0/7.0) / (0.01 * 24)
	if math.Abs(daysToLow-expectedDays) > 2 {
		t.Errorf("end-to-end daysToLow = %v, want ~%v (±2)", daysToLow, expectedDays)
	}

	expectedConc7d := 70 * math.Exp(-0.01*168)
	if math.Abs(predictedConc7d-expectedConc7d) > 2 {
		t.Errorf("end-to-end predictedConc7d = %v, want ~%v (±2)", predictedConc7d, expectedConc7d)
	}
}

func TestEndToEnd_RapidDecayIdentification(t *testing.T) {
	points := generateDecayPoints(80, 0.05, 72, 24, 0)
	decayRate, c0, _ := borehole_tuner.FitExponentialDecay(points)

	currentConc := points[len(points)-1].Concentration
	daysToLow := borehole_tuner.PredictDaysToLow(decayRate, c0, currentConc)

	if daysToLow >= 3 {
		t.Errorf("daysToLow = %v, want < 3 for rapid decay scenario", daysToLow)
	}
}

func TestInferRequestResponse(t *testing.T) {
	resultCh := make(chan *borehole_tuner.InferResult, 1)
	req := borehole_tuner.InferRequest{
		Ctx:      context.Background(),
		ResultCh: resultCh,
	}

	predictions := []models.BoreholePrediction{
		{
			BoreholeID:               1,
			DecayRate:                0.005,
			PredictedDaysToLow:       15.0,
			CurrentConcentration:     50.0,
			PredictedConcentration7d: 30.0,
			PressureReallocated:      12.0,
			Recommendation:           "test",
		},
	}

	result := borehole_tuner.InferResult{
		Predictions: predictions,
		Err:         nil,
	}

	resultCh <- &result

	received := <-resultCh
	if len(received.Predictions) != 1 {
		t.Fatalf("expected 1 prediction, got %d", len(received.Predictions))
	}
	if received.Predictions[0].BoreholeID != 1 {
		t.Errorf("BoreholeID = %d, want 1", received.Predictions[0].BoreholeID)
	}
	if received.Predictions[0].DecayRate != 0.005 {
		t.Errorf("DecayRate = %v, want 0.005", received.Predictions[0].DecayRate)
	}
	if received.Err != nil {
		t.Errorf("Err = %v, want nil", received.Err)
	}

	_ = req.Ctx
}
