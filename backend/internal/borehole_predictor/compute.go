package borehole_predictor

import (
	"fmt"
	"math"
	"time"
)

type ConcentrationPoint struct {
	Concentration float64
	RecordedAt    time.Time
}

func FitExponentialDecay(points []ConcentrationPoint) (decayRate float64, c0 float64, rSquared float64) {
	if len(points) < 5 {
		return 0, 0, 0
	}
	t0 := points[0].RecordedAt
	n := len(points)
	xs := make([]float64, n)
	ys := make([]float64, n)
	for i, pt := range points {
		xs[i] = pt.RecordedAt.Sub(t0).Hours()
		if pt.Concentration <= 0 {
			ys[i] = math.Log(0.001)
		} else {
			ys[i] = math.Log(pt.Concentration)
		}
	}
	var sumX, sumY, sumXY, sumX2 float64
	for i := 0; i < n; i++ {
		sumX += xs[i]
		sumY += ys[i]
		sumXY += xs[i] * ys[i]
		sumX2 += xs[i] * xs[i]
	}
	denom := float64(n)*sumX2 - sumX*sumX
	if denom == 0 {
		return 0, 0, 0
	}
	slope := (float64(n)*sumXY - sumX*sumY) / denom
	intercept := (sumY - slope*sumX) / float64(n)
	decayRate = -slope
	c0 = math.Exp(intercept)
	var ssTot, ssRes float64
	meanY := sumY / float64(n)
	for i := 0; i < n; i++ {
		predicted := intercept + slope*xs[i]
		ssRes += (ys[i] - predicted) * (ys[i] - predicted)
		ssTot += (ys[i] - meanY) * (ys[i] - meanY)
	}
	if ssTot > 0 {
		rSquared = 1 - ssRes/ssTot
	}
	return
}

func PredictDaysToLow(decayRate, c0, currentConcentration float64) float64 {
	if decayRate <= 0 || c0 <= 0 {
		return -1
	}
	threshold := 0.10 * c0
	if currentConcentration <= threshold {
		return 0
	}
	hoursToLow := math.Log(c0/threshold) / decayRate
	return hoursToLow / 24.0
}

func PredictConcentration7d(c0, decayRate float64) float64 {
	return c0 * math.Exp(-decayRate*168)
}

func ComputePressureReallocation(currentPressure float64, predictedDaysToLow float64) (reallocated float64, recommendation string) {
	if predictedDaysToLow >= 0 && predictedDaysToLow < 7 {
		reallocated = currentPressure * 0.3
		recommendation = fmt.Sprintf("建议降低负压至%.2f kPa，将资源分配给高效钻孔", reallocated)
	}
	return
}
