package gas_power_linker

import (
	"math"
)

func ComputeStationPower(availableGasFlow, gasConcentration, ratedPowerKW, minConcentration, efficiency float64) (currentPowerKW, utilizationRatio float64) {
	if gasConcentration < minConcentration {
		return 0, 0
	}
	q := availableGasFlow * (gasConcentration / 100) * 35.8
	p := q * efficiency / 0.06
	currentPowerKW = math.Min(p, ratedPowerKW)
	utilizationRatio = 0
	if ratedPowerKW > 0 {
		utilizationRatio = currentPowerKW / ratedPowerKW
	}
	return
}

func AllocateGasFlow(totalFlow float64, stationRatedPowerKW, totalRatedPowerKW float64) float64 {
	if totalRatedPowerKW <= 0 {
		return 0
	}
	return totalFlow * (stationRatedPowerKW / totalRatedPowerKW)
}

func ComputeDailyEnergy(currentPowerKW, utilizationRatio float64) float64 {
	return currentPowerKW * 24 * utilizationRatio
}

func ComputeTotalPowerSummary(stations []StationPowerInput) PowerSummaryResult {
	var totalRatedPower float64
	for _, s := range stations {
		totalRatedPower += s.RatedPowerKW
	}
	var result PowerSummaryResult
	for _, s := range stations {
		allocatedFlow := AllocateGasFlow(s.TotalFlow, s.RatedPowerKW, totalRatedPower)
		power, ratio := ComputeStationPower(allocatedFlow, s.AvgConcentration, s.RatedPowerKW, s.MinConcentration, s.Efficiency)
		result.TotalPowerKW += power
		result.TotalDailyKWh += ComputeDailyEnergy(power, ratio)
		result.StationResults = append(result.StationResults, StationResult{
			Name:             s.Name,
			RatedPowerKW:     s.RatedPowerKW,
			CurrentPowerKW:   power,
			UtilizationRatio: ratio,
		})
	}
	return result
}

type StationPowerInput struct {
	Name             string
	TotalFlow        float64
	AvgConcentration float64
	RatedPowerKW     float64
	MinConcentration float64
	Efficiency       float64
}

type StationResult struct {
	Name             string
	RatedPowerKW     float64
	CurrentPowerKW   float64
	UtilizationRatio float64
}

type PowerSummaryResult struct {
	TotalPowerKW   float64
	TotalDailyKWh  float64
	StationResults []StationResult
}

func ApplyEMASmooth(current, smoothed float64, alpha float64) float64 {
	if smoothed == 0 {
		return current
	}
	return alpha*current + (1-alpha)*smoothed
}

func IsStable(current, smoothed, threshold float64) bool {
	if smoothed == 0 {
		return false
	}
	relativeChange := math.Abs(current-smoothed) / smoothed
	return relativeChange < threshold
}

func ApplyStableFilter(rawPower, stablePower, beta float64, isStable bool) float64 {
	if isStable && stablePower > 0 {
		return beta*stablePower + (1-beta)*rawPower
	}
	return rawPower
}
