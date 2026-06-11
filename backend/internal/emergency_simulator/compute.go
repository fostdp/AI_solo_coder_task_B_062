package emergency_simulator

import (
	"fmt"
	"math"
)

type ShutdownStep struct {
	StepOrder    int
	TargetType   string
	TargetID     int
	Action       string
	ActionValue  float64
	DelaySeconds float64
	Description  string
}

func GeneratePipelineLeakSteps(pumpStationID int, boreholeIDs []int, neighbors []NeighborStation) []ShutdownStep {
	var steps []ShutdownStep
	stepOrder := 0
	stepOrder++
	for _, bhID := range boreholeIDs {
		steps = append(steps, ShutdownStep{
			StepOrder: stepOrder, TargetType: "borehole", TargetID: bhID,
			Action: "close_valve", ActionValue: 0, DelaySeconds: 0,
			Description: fmt.Sprintf("Close valve on borehole %d of pump station %d", bhID, pumpStationID),
		})
	}
	stepOrder++
	steps = append(steps, ShutdownStep{
		StepOrder: stepOrder, TargetType: "pump_station", TargetID: pumpStationID,
		Action: "set_pressure", ActionValue: 0, DelaySeconds: 5,
		Description: fmt.Sprintf("Reduce pressure on pump station %d to 0", pumpStationID),
	})
	stepOrder++
	for _, n := range neighbors {
		steps = append(steps, ShutdownStep{
			StepOrder: stepOrder, TargetType: "pump_station", TargetID: n.ID,
			Action: "set_pressure", ActionValue: n.NegativePressure * 0.5, DelaySeconds: 15,
			Description: fmt.Sprintf("Reduce pressure on neighboring pump station %d by 50%%", n.ID),
		})
	}
	stepOrder++
	for _, n := range neighbors {
		steps = append(steps, ShutdownStep{
			StepOrder: stepOrder, TargetType: "pump_station", TargetID: n.ID,
			Action: "set_pressure", ActionValue: n.NegativePressure * 0.5, DelaySeconds: 20,
			Description: fmt.Sprintf("Further reduce pressure on neighboring pump station %d", n.ID),
		})
	}
	return steps
}

func GeneratePumpFailureSteps(pumpStationID int, boreholeIDs []int, neighbors []NeighborStation) []ShutdownStep {
	var steps []ShutdownStep
	stepOrder := 0
	stepOrder++
	for _, bhID := range boreholeIDs {
		steps = append(steps, ShutdownStep{
			StepOrder: stepOrder, TargetType: "borehole", TargetID: bhID,
			Action: "close_valve", ActionValue: 0, DelaySeconds: 0,
			Description: fmt.Sprintf("Close valve on borehole %d of failed pump station %d", bhID, pumpStationID),
		})
	}
	stepOrder++
	steps = append(steps, ShutdownStep{
		StepOrder: stepOrder, TargetType: "pump_station", TargetID: pumpStationID,
		Action: "set_pressure", ActionValue: 0, DelaySeconds: 3,
		Description: fmt.Sprintf("Set pressure on failed pump station %d to 0", pumpStationID),
	})
	stepOrder++
	for _, n := range neighbors {
		steps = append(steps, ShutdownStep{
			StepOrder: stepOrder, TargetType: "pump_station", TargetID: n.ID,
			Action: "set_pressure", ActionValue: n.NegativePressure * 1.2, DelaySeconds: 10,
			Description: fmt.Sprintf("Increase pressure on neighboring pump station %d by 20%%", n.ID),
		})
	}
	return steps
}

func GenerateGasOverConcSteps(pumpStationID int, boreholeIDs []int, epicenterPressure float64, neighbors []NeighborStation) []ShutdownStep {
	var steps []ShutdownStep
	stepOrder := 0
	stepOrder++
	for _, bhID := range boreholeIDs {
		steps = append(steps, ShutdownStep{
			StepOrder: stepOrder, TargetType: "borehole", TargetID: bhID,
			Action: "close_valve", ActionValue: 0, DelaySeconds: 0,
			Description: fmt.Sprintf("Close valve on affected borehole %d", bhID),
		})
	}
	stepOrder++
	steps = append(steps, ShutdownStep{
		StepOrder: stepOrder, TargetType: "pump_station", TargetID: pumpStationID,
		Action: "set_pressure", ActionValue: epicenterPressure * 0.6, DelaySeconds: 5,
		Description: fmt.Sprintf("Reduce pressure on affected pump station %d by 40%%", pumpStationID),
	})
	stepOrder++
	for _, n := range neighbors {
		steps = append(steps, ShutdownStep{
			StepOrder: stepOrder, TargetType: "pump_station", TargetID: n.ID,
			Action: "set_pressure", ActionValue: n.NegativePressure * 1.1, DelaySeconds: 10,
			Description: fmt.Sprintf("Increase ventilation on neighboring pump station %d", n.ID),
		})
	}
	return steps
}

type NeighborStation struct {
	ID               int
	NegativePressure float64
}

func ValidateShutdownSequence(steps []ShutdownStep) []string {
	var warnings []string
	closeValveFirst := false
	setPressureFirst := false
	for _, s := range steps {
		if s.Action == "close_valve" && s.DelaySeconds == 0 {
			closeValveFirst = true
		}
		if s.Action == "set_pressure" && s.DelaySeconds == 0 {
			setPressureFirst = true
		}
	}
	if setPressureFirst && !closeValveFirst {
		warnings = append(warnings, "pressure change before valve closure may cause pipeline damage")
	}
	for i := 1; i < len(steps); i++ {
		if steps[i].DelaySeconds < steps[i-1].DelaySeconds {
			warnings = append(warnings, "step ordering violation: later step has shorter delay")
			break
		}
	}
	var totalFlowCutoff float64
	for _, s := range steps {
		if s.Action == "close_valve" {
			totalFlowCutoff++
		}
	}
	if totalFlowCutoff == 0 {
		warnings = append(warnings, "no valve closure in shutdown sequence")
	}
	cycleWarnings := DetectCircularDependencies(steps)
	warnings = append(warnings, cycleWarnings...)
	return warnings
}

func DetectCircularDependencies(steps []ShutdownStep) []string {
	var warnings []string
	type targetKey struct {
		targetType string
		targetID   int
	}
	targetFirstAction := make(map[targetKey]int)
	for i, s := range steps {
		key := targetKey{targetType: s.TargetType, targetID: s.TargetID}
		if _, exists := targetFirstAction[key]; !exists {
			targetFirstAction[key] = i
		}
	}

	graph := make(map[int][]int)
	inDegree := make(map[int]int)
	for i := range steps {
		inDegree[i] = 0
	}

	for i := 0; i < len(steps); i++ {
		for j := i + 1; j < len(steps); j++ {
			if steps[i].TargetType == steps[j].TargetType && steps[i].TargetID == steps[j].TargetID {
				if HasActionDependency(steps[i], steps[j]) {
					graph[i] = append(graph[i], j)
					inDegree[j]++
				}
			}
			if steps[i].TargetType == "borehole" && steps[j].TargetType == "pump_station" ||
				steps[i].TargetType == "pump_station" && steps[j].TargetType == "borehole" {
				if hasCrossDependency(steps[i], steps[j]) {
					graph[i] = append(graph[i], j)
					inDegree[j]++
				}
			}
		}
	}

	var queue []int
	for i := range steps {
		if inDegree[i] == 0 {
			queue = append(queue, i)
		}
	}
	visited := 0
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		visited++
		for _, neighbor := range graph[node] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	if visited < len(steps) {
		warnings = append(warnings, fmt.Sprintf("circular dependency detected in shutdown sequence: %d of %d steps in cycle", len(steps)-visited, len(steps)))
	}

	return warnings
}

func HasActionDependency(a, b ShutdownStep) bool {
	if a.Action == "close_valve" && b.Action == "set_pressure" {
		return true
	}
	if a.Action == "set_valve" && b.Action == "set_pressure" {
		return true
	}
	if a.Action == "set_pressure" && b.Action == "set_valve" && a.ActionValue == 0 {
		return true
	}
	return false
}

func hasCrossDependency(a, b ShutdownStep) bool {
	if a.Action == "close_valve" && b.Action == "set_pressure" && a.DelaySeconds < b.DelaySeconds {
		return true
	}
	return false
}

func ComputeDrillScore(totalResponseTimeMs float64, stepsCompleted, stepsTotal int) float64 {
	score := 100.0 - totalResponseTimeMs/100.0
	if score < 0 {
		score = 0
	}
	if stepsTotal > 0 && stepsCompleted < stepsTotal {
		incompletePenalty := float64(stepsTotal-stepsCompleted) / float64(stepsTotal) * 50
		score -= incompletePenalty
		if score < 0 {
			score = 0
		}
	}
	return math.Round(score*100) / 100
}
