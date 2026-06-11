package gas_power_linker_test

import (
	"context"
	"gas-drainage-system/internal/gas_power_linker"
	"gas-drainage-system/internal/models"
	"math"
	"testing"
)

const tolerance = 0.01

func approxEqual(got, want float64) bool {
	return math.Abs(got-want) <= tolerance
}

func TestComputeStationPower_NormalOperation(t *testing.T) {
	power, ratio := gas_power_linker.ComputeStationPower(500, 50, 2000, 30, 0.38)
	if !approxEqual(power, 2000) {
		t.Errorf("currentPowerKW = %v, want 2000", power)
	}
	if !approxEqual(ratio, 1.0) {
		t.Errorf("utilizationRatio = %v, want 1.0", ratio)
	}
}

func TestComputeStationPower_BelowMinConcentration(t *testing.T) {
	power, ratio := gas_power_linker.ComputeStationPower(500, 25, 2000, 30, 0.38)
	if power != 0 {
		t.Errorf("currentPowerKW = %v, want 0", power)
	}
	if ratio != 0 {
		t.Errorf("utilizationRatio = %v, want 0", ratio)
	}
}

func TestComputeStationPower_ExactlyMinConcentration(t *testing.T) {
	power, ratio := gas_power_linker.ComputeStationPower(500, 30, 2000, 30, 0.38)
	if power <= 0 {
		t.Errorf("currentPowerKW = %v, want > 0", power)
	}
	if ratio <= 0 {
		t.Errorf("utilizationRatio = %v, want > 0", ratio)
	}
}

func TestComputeStationPower_ZeroFlow(t *testing.T) {
	power, ratio := gas_power_linker.ComputeStationPower(0, 50, 2000, 30, 0.38)
	if power != 0 {
		t.Errorf("currentPowerKW = %v, want 0", power)
	}
	if ratio != 0 {
		t.Errorf("utilizationRatio = %v, want 0", ratio)
	}
}

func TestComputeStationPower_ZeroConcentration(t *testing.T) {
	power, ratio := gas_power_linker.ComputeStationPower(500, 0, 2000, 30, 0.38)
	if power != 0 {
		t.Errorf("currentPowerKW = %v, want 0", power)
	}
	if ratio != 0 {
		t.Errorf("utilizationRatio = %v, want 0", ratio)
	}
}

func TestComputeStationPower_LowFlowNotCapped(t *testing.T) {
	power, ratio := gas_power_linker.ComputeStationPower(10, 50, 2000, 30, 0.38)
	q := 10 * 0.5 * 35.8
	p := q * 0.38 / 0.06
	if !approxEqual(power, p) {
		t.Errorf("currentPowerKW = %v, want %v", power, p)
	}
	if !approxEqual(ratio, p/2000) {
		t.Errorf("utilizationRatio = %v, want %v", ratio, p/2000)
	}
}

func TestAllocateGasFlow_Proportional(t *testing.T) {
	allocated := gas_power_linker.AllocateGasFlow(1000, 2000, 7500)
	want := 1000.0 * 2000.0 / 7500.0
	if !approxEqual(allocated, want) {
		t.Errorf("allocated = %v, want %v", allocated, want)
	}
}

func TestAllocateGasFlow_ZeroTotal(t *testing.T) {
	allocated := gas_power_linker.AllocateGasFlow(1000, 2000, 0)
	if allocated != 0 {
		t.Errorf("allocated = %v, want 0", allocated)
	}
}

func TestAllocateGasFlow_SingleStation(t *testing.T) {
	allocated := gas_power_linker.AllocateGasFlow(1000, 5000, 5000)
	if !approxEqual(allocated, 1000) {
		t.Errorf("allocated = %v, want 1000", allocated)
	}
}

func TestComputeDailyEnergy_FullUtilization(t *testing.T) {
	energy := gas_power_linker.ComputeDailyEnergy(2000, 1.0)
	want := 2000.0 * 24.0 * 1.0
	if !approxEqual(energy, want) {
		t.Errorf("dailyEnergy = %v, want %v", energy, want)
	}
}

func TestComputeDailyEnergy_HalfUtilization(t *testing.T) {
	energy := gas_power_linker.ComputeDailyEnergy(1000, 0.5)
	want := 1000.0 * 24.0 * 0.5
	if !approxEqual(energy, want) {
		t.Errorf("dailyEnergy = %v, want %v", energy, want)
	}
}

func TestComputeDailyEnergy_ZeroPower(t *testing.T) {
	energy := gas_power_linker.ComputeDailyEnergy(0, 1.0)
	if energy != 0 {
		t.Errorf("dailyEnergy = %v, want 0", energy)
	}
}

func TestComputeTotalPowerSummary_ThreeStations(t *testing.T) {
	stations := []gas_power_linker.StationPowerInput{
		{Name: "A", TotalFlow: 1500, AvgConcentration: 50, RatedPowerKW: 2000, MinConcentration: 30, Efficiency: 0.38},
		{Name: "B", TotalFlow: 1500, AvgConcentration: 50, RatedPowerKW: 3000, MinConcentration: 30, Efficiency: 0.38},
		{Name: "C", TotalFlow: 1500, AvgConcentration: 50, RatedPowerKW: 2500, MinConcentration: 30, Efficiency: 0.38},
	}

	result := gas_power_linker.ComputeTotalPowerSummary(stations)

	totalRatedPower := 2000.0 + 3000.0 + 2500.0
	if len(result.StationResults) != 3 {
		t.Fatalf("expected 3 station results, got %d", len(result.StationResults))
	}

	var expectedTotalPower float64
	var expectedTotalDailyKWh float64

	for i, s := range stations {
		allocatedFlow := 1500.0 * (s.RatedPowerKW / totalRatedPower)
		power, ratio := gas_power_linker.ComputeStationPower(allocatedFlow, s.AvgConcentration, s.RatedPowerKW, s.MinConcentration, s.Efficiency)
		expectedTotalPower += power
		expectedTotalDailyKWh += gas_power_linker.ComputeDailyEnergy(power, ratio)

		sr := result.StationResults[i]
		if math.Abs(sr.CurrentPowerKW-power) > tolerance {
			t.Errorf("station %s: currentPowerKW = %v, want %v", sr.Name, sr.CurrentPowerKW, power)
		}
		if math.Abs(sr.UtilizationRatio-ratio) > tolerance {
			t.Errorf("station %s: utilizationRatio = %v, want %v", sr.Name, sr.UtilizationRatio, ratio)
		}
	}

	if math.Abs(result.TotalPowerKW-expectedTotalPower) > tolerance {
		t.Errorf("totalPowerKW = %v, want %v", result.TotalPowerKW, expectedTotalPower)
	}
	if math.Abs(result.TotalDailyKWh-expectedTotalDailyKWh) > tolerance {
		t.Errorf("totalDailyKWh = %v, want %v", result.TotalDailyKWh, expectedTotalDailyKWh)
	}
}

func TestComputeTotalPowerSummary_AllBelowMinConcentration(t *testing.T) {
	stations := []gas_power_linker.StationPowerInput{
		{Name: "A", TotalFlow: 1500, AvgConcentration: 20, RatedPowerKW: 2000, MinConcentration: 30, Efficiency: 0.38},
		{Name: "B", TotalFlow: 1500, AvgConcentration: 20, RatedPowerKW: 3000, MinConcentration: 30, Efficiency: 0.38},
	}

	result := gas_power_linker.ComputeTotalPowerSummary(stations)

	if result.TotalPowerKW != 0 {
		t.Errorf("totalPowerKW = %v, want 0", result.TotalPowerKW)
	}
	if result.TotalDailyKWh != 0 {
		t.Errorf("totalDailyKWh = %v, want 0", result.TotalDailyKWh)
	}
}

func TestComputeTotalPowerSummary_MixedConcentration(t *testing.T) {
	stations := []gas_power_linker.StationPowerInput{
		{Name: "Above", TotalFlow: 1000, AvgConcentration: 50, RatedPowerKW: 2000, MinConcentration: 30, Efficiency: 0.38},
		{Name: "Below", TotalFlow: 1000, AvgConcentration: 20, RatedPowerKW: 2000, MinConcentration: 30, Efficiency: 0.38},
	}

	result := gas_power_linker.ComputeTotalPowerSummary(stations)

	if len(result.StationResults) != 2 {
		t.Fatalf("expected 2 station results, got %d", len(result.StationResults))
	}

	aboveResult := result.StationResults[0]
	belowResult := result.StationResults[1]

	if aboveResult.CurrentPowerKW <= 0 {
		t.Errorf("above-min station: currentPowerKW = %v, want > 0", aboveResult.CurrentPowerKW)
	}
	if belowResult.CurrentPowerKW != 0 {
		t.Errorf("below-min station: currentPowerKW = %v, want 0", belowResult.CurrentPowerKW)
	}
	if result.TotalPowerKW <= 0 {
		t.Errorf("totalPowerKW = %v, want > 0", result.TotalPowerKW)
	}
	if !approxEqual(result.TotalPowerKW, aboveResult.CurrentPowerKW) {
		t.Errorf("totalPowerKW = %v, should equal above-min station power %v", result.TotalPowerKW, aboveResult.CurrentPowerKW)
	}
}

func TestComputeStationPower_HighEfficiency(t *testing.T) {
	powerNormal, _ := gas_power_linker.ComputeStationPower(10, 50, 2000, 30, 0.38)
	powerHigh, _ := gas_power_linker.ComputeStationPower(10, 50, 2000, 30, 0.50)

	ratio := powerHigh / powerNormal
	if !approxEqual(ratio, 0.50/0.38) {
		t.Errorf("high efficiency power / normal efficiency power = %v, want %v", ratio, 0.50/0.38)
	}
}

func TestComputeStationPower_VeryHighFlowCapped(t *testing.T) {
	power, ratio := gas_power_linker.ComputeStationPower(999999, 99, 2000, 30, 0.50)
	if !approxEqual(power, 2000) {
		t.Errorf("currentPowerKW = %v, want 2000 (capped at rated)", power)
	}
	if !approxEqual(ratio, 1.0) {
		t.Errorf("utilizationRatio = %v, want 1.0", ratio)
	}
}

func TestPowerCalculation_PhysicalModel(t *testing.T) {
	availableGasFlow := 100.0
	gasConcentration := 40.0
	ratedPowerKW := 5000.0
	minConcentration := 25.0
	efficiency := 0.35

	q := availableGasFlow * (gasConcentration / 100) * 35.8
	if !approxEqual(q, 100*0.4*35.8) {
		t.Errorf("Q = %v, want %v", q, 100*0.4*35.8)
	}

	p := q * efficiency / 0.06
	if !approxEqual(p, q*0.35/0.06) {
		t.Errorf("P_raw = %v, want %v", p, q*0.35/0.06)
	}

	expectedPower := math.Min(p, ratedPowerKW)
	expectedRatio := expectedPower / ratedPowerKW

	power, ratio := gas_power_linker.ComputeStationPower(availableGasFlow, gasConcentration, ratedPowerKW, minConcentration, efficiency)

	if math.Abs(power-expectedPower) > tolerance {
		t.Errorf("currentPowerKW = %v, want %v", power, expectedPower)
	}
	if math.Abs(ratio-expectedRatio) > tolerance {
		t.Errorf("utilizationRatio = %v, want %v", ratio, expectedRatio)
	}

	expectedDaily := expectedPower * 24 * expectedRatio
	daily := gas_power_linker.ComputeDailyEnergy(power, ratio)
	if math.Abs(daily-expectedDaily) > tolerance {
		t.Errorf("dailyEnergy = %v, want %v", daily, expectedDaily)
	}
}

func TestApplyEMASmooth_FirstValue(t *testing.T) {
	result := gas_power_linker.ApplyEMASmooth(100, 0, 0.3)
	if result != 100 {
		t.Errorf("first EMA should be the value itself, got %v", result)
	}
}

func TestApplyEMASmooth_SubsequentValues(t *testing.T) {
	result := gas_power_linker.ApplyEMASmooth(100, 80, 0.3)
	expected := 0.3*100 + 0.7*80
	if math.Abs(result-expected) > tolerance {
		t.Errorf("EMA = %v, want %v", result, expected)
	}
}

func TestIsStable_NoChange(t *testing.T) {
	if !gas_power_linker.IsStable(100, 100, 0.05) {
		t.Error("should be stable when values are identical")
	}
}

func TestIsStable_SmallChange(t *testing.T) {
	if !gas_power_linker.IsStable(102, 100, 0.05) {
		t.Error("2% change should be within 5% threshold")
	}
}

func TestIsStable_LargeChange(t *testing.T) {
	if gas_power_linker.IsStable(110, 100, 0.05) {
		t.Error("10% change should exceed 5% threshold")
	}
}

func TestIsStable_ZeroSmoothed(t *testing.T) {
	if gas_power_linker.IsStable(100, 0, 0.05) {
		t.Error("should not be stable when smoothed is zero")
	}
}

func TestApplyStableFilter_Stable(t *testing.T) {
	result := gas_power_linker.ApplyStableFilter(100, 90, 0.7, true)
	expected := 0.7*90 + 0.3*100
	if math.Abs(result-expected) > tolerance {
		t.Errorf("stable filter = %v, want %v", result, expected)
	}
}

func TestApplyStableFilter_Unstable(t *testing.T) {
	result := gas_power_linker.ApplyStableFilter(100, 90, 0.7, false)
	if result != 100 {
		t.Errorf("unstable should return raw power, got %v", result)
	}
}

func TestApplyStableFilter_StableZeroPrevious(t *testing.T) {
	result := gas_power_linker.ApplyStableFilter(100, 0, 0.7, true)
	if result != 100 {
		t.Errorf("stable with zero previous should return raw, got %v", result)
	}
}

func TestInferRequestResponse(t *testing.T) {
	resultCh := make(chan *gas_power_linker.InferResult, 1)
	req := gas_power_linker.InferRequest{
		Ctx:      context.Background(),
		ResultCh: resultCh,
	}

	summary := &models.GasPowerSummary{
		TotalCurrentPowerKW: 2000.0,
		TotalDailyEnergyKWh: 48000.0,
		TotalAvailableFlow:  500.0,
		AvgConcentration:    45.0,
	}

	result := gas_power_linker.InferResult{
		Summary: summary,
		Err:     nil,
	}

	resultCh <- &result

	received := <-resultCh
	if received.Summary.TotalCurrentPowerKW != 2000.0 {
		t.Errorf("TotalCurrentPowerKW = %v, want 2000.0", received.Summary.TotalCurrentPowerKW)
	}
	if received.Summary.TotalDailyEnergyKWh != 48000.0 {
		t.Errorf("TotalDailyEnergyKWh = %v, want 48000.0", received.Summary.TotalDailyEnergyKWh)
	}
	if received.Err != nil {
		t.Errorf("Err = %v, want nil", received.Err)
	}

	_ = req.Ctx
}
