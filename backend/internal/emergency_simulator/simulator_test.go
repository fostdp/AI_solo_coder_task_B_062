package emergency_simulator_test

import (
	"gas-drainage-system/internal/emergency_simulator"
	"testing"
)

func TestGeneratePipelineLeakSteps_CompleteSequence(t *testing.T) {
	neighbors := []emergency_simulator.NeighborStation{
		{ID: 2, NegativePressure: 42},
		{ID: 3, NegativePressure: 38},
	}
	steps := emergency_simulator.GeneratePipelineLeakSteps(1, []int{1, 2, 3}, neighbors)

	expectedCount := 3 + 1 + 2
	if len(steps) != expectedCount {
		t.Fatalf("expected %d steps, got %d", expectedCount, len(steps))
	}

	for i := 0; i < 3; i++ {
		if steps[i].Action != "close_valve" {
			t.Errorf("step %d: expected action close_valve, got %s", i, steps[i].Action)
		}
		if steps[i].DelaySeconds != 0 {
			t.Errorf("step %d: expected delay 0, got %f", i, steps[i].DelaySeconds)
		}
	}

	if steps[3].Action != "set_pressure" {
		t.Errorf("step 4: expected action set_pressure, got %s", steps[3].Action)
	}
	if steps[3].ActionValue != 0 {
		t.Errorf("step 4: expected action_value 0, got %f", steps[3].ActionValue)
	}
	if steps[3].DelaySeconds != 5 {
		t.Errorf("step 4: expected delay 5, got %f", steps[3].DelaySeconds)
	}

	for i := 4; i < len(steps); i++ {
		if steps[i].DelaySeconds < 15 {
			t.Errorf("neighbor step %d: expected delay >= 15, got %f", i, steps[i].DelaySeconds)
		}
	}
}

func TestGeneratePipelineLeakSteps_NoNeighbors(t *testing.T) {
	steps := emergency_simulator.GeneratePipelineLeakSteps(1, []int{1, 2}, nil)

	expectedCount := 2 + 1
	if len(steps) != expectedCount {
		t.Fatalf("expected %d steps, got %d", expectedCount, len(steps))
	}

	for i := 0; i < 2; i++ {
		if steps[i].Action != "close_valve" {
			t.Errorf("step %d: expected close_valve, got %s", i, steps[i].Action)
		}
	}
	if steps[2].Action != "set_pressure" {
		t.Errorf("step 3: expected set_pressure, got %s", steps[2].Action)
	}
}

func TestGeneratePipelineLeakSteps_NoBoreholes(t *testing.T) {
	neighbors := []emergency_simulator.NeighborStation{
		{ID: 2, NegativePressure: 40},
	}
	steps := emergency_simulator.GeneratePipelineLeakSteps(1, []int{}, neighbors)

	boreholeCount := 0
	pressureCount := 0
	for _, s := range steps {
		if s.Action == "close_valve" {
			boreholeCount++
		}
		if s.Action == "set_pressure" {
			pressureCount++
		}
	}

	if boreholeCount != 0 {
		t.Errorf("expected 0 borehole closures, got %d", boreholeCount)
	}
	if pressureCount == 0 {
		t.Error("expected at least one set_pressure step")
	}
}

func TestGeneratePumpFailureSteps_CompleteSequence(t *testing.T) {
	neighbors := []emergency_simulator.NeighborStation{
		{ID: 2, NegativePressure: 40},
	}
	steps := emergency_simulator.GeneratePumpFailureSteps(1, []int{10, 20}, neighbors)

	for i := 0; i < 2; i++ {
		if steps[i].Action != "close_valve" {
			t.Errorf("step %d: expected close_valve, got %s", i, steps[i].Action)
		}
		if steps[i].DelaySeconds != 0 {
			t.Errorf("step %d: expected delay 0, got %f", i, steps[i].DelaySeconds)
		}
	}

	pumpStep := steps[2]
	if pumpStep.Action != "set_pressure" {
		t.Errorf("pump step: expected set_pressure, got %s", pumpStep.Action)
	}
	if pumpStep.ActionValue != 0 {
		t.Errorf("pump step: expected action_value 0, got %f", pumpStep.ActionValue)
	}
	if pumpStep.DelaySeconds != 3 {
		t.Errorf("pump step: expected delay 3, got %f", pumpStep.DelaySeconds)
	}

	neighborStep := steps[3]
	if neighborStep.ActionValue != 40*1.2 {
		t.Errorf("neighbor step: expected action_value %f, got %f", 40*1.2, neighborStep.ActionValue)
	}
	if neighborStep.DelaySeconds != 10 {
		t.Errorf("neighbor step: expected delay 10, got %f", neighborStep.DelaySeconds)
	}
}

func TestGeneratePumpFailureSteps_NeighborPressureIncrease(t *testing.T) {
	neighbors := []emergency_simulator.NeighborStation{
		{ID: 5, NegativePressure: 40},
	}
	steps := emergency_simulator.GeneratePumpFailureSteps(1, []int{1}, neighbors)

	for _, s := range steps {
		if s.TargetID == 5 && s.Action == "set_pressure" {
			expected := 40.0 * 1.2
			if s.ActionValue != expected {
				t.Errorf("neighbor pressure: expected %f, got %f", expected, s.ActionValue)
			}
			return
		}
	}
	t.Error("no set_pressure step found for neighbor station 5")
}

func TestGenerateGasOverConcSteps_CompleteSequence(t *testing.T) {
	neighbors := []emergency_simulator.NeighborStation{
		{ID: 2, NegativePressure: 30},
	}
	steps := emergency_simulator.GenerateGasOverConcSteps(1, []int{1, 2}, 50.0, neighbors)

	closeValveCount := 0
	for _, s := range steps {
		if s.Action == "close_valve" {
			closeValveCount++
		}
	}
	if closeValveCount != 2 {
		t.Errorf("expected 2 close_valve steps, got %d", closeValveCount)
	}

	var epicenterStep *emergency_simulator.ShutdownStep
	for i := range steps {
		if steps[i].TargetType == "pump_station" && steps[i].TargetID == 1 {
			epicenterStep = &steps[i]
			break
		}
	}
	if epicenterStep == nil {
		t.Fatal("no epicenter pump station step found")
	}
	if epicenterStep.ActionValue != 50.0*0.6 {
		t.Errorf("epicenter pressure: expected %f, got %f", 50.0*0.6, epicenterStep.ActionValue)
	}

	var neighborStep *emergency_simulator.ShutdownStep
	for i := range steps {
		if steps[i].TargetID == 2 && steps[i].Action == "set_pressure" {
			neighborStep = &steps[i]
			break
		}
	}
	if neighborStep == nil {
		t.Fatal("no neighbor ventilation step found")
	}
	if neighborStep.ActionValue != 30*1.1 {
		t.Errorf("neighbor ventilation: expected %f, got %f", 30*1.1, neighborStep.ActionValue)
	}
}

func TestGenerateGasOverConcSteps_PressureReduction(t *testing.T) {
	neighbors := []emergency_simulator.NeighborStation{
		{ID: 2, NegativePressure: 30},
	}
	steps := emergency_simulator.GenerateGasOverConcSteps(1, []int{1}, 40.0, neighbors)

	for _, s := range steps {
		if s.TargetType == "pump_station" && s.TargetID == 1 {
			if s.ActionValue != 24.0 {
				t.Errorf("expected action_value 24.0 (40*0.6), got %f", s.ActionValue)
			}
			return
		}
	}
	t.Error("no epicenter pump station step found")
}

func TestValidateShutdownSequence_ValidSequence(t *testing.T) {
	steps := []emergency_simulator.ShutdownStep{
		{StepOrder: 1, Action: "close_valve", DelaySeconds: 0},
		{StepOrder: 2, Action: "set_pressure", DelaySeconds: 5},
		{StepOrder: 3, Action: "set_pressure", DelaySeconds: 10},
	}
	warnings := emergency_simulator.ValidateShutdownSequence(steps)
	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got %v", warnings)
	}
}

func TestValidateShutdownSequence_PressureBeforeValve(t *testing.T) {
	steps := []emergency_simulator.ShutdownStep{
		{StepOrder: 1, Action: "set_pressure", DelaySeconds: 0},
		{StepOrder: 2, Action: "close_valve", DelaySeconds: 5},
	}
	warnings := emergency_simulator.ValidateShutdownSequence(steps)
	found := false
	for _, w := range warnings {
		if w == "pressure change before valve closure may cause pipeline damage" {
			found = true
		}
	}
	if !found {
		t.Error("expected warning about pressure change before valve closure")
	}
}

func TestValidateShutdownSequence_DisorderedDelays(t *testing.T) {
	steps := []emergency_simulator.ShutdownStep{
		{StepOrder: 1, Action: "close_valve", DelaySeconds: 10},
		{StepOrder: 2, Action: "set_pressure", DelaySeconds: 5},
	}
	warnings := emergency_simulator.ValidateShutdownSequence(steps)
	found := false
	for _, w := range warnings {
		if w == "step ordering violation: later step has shorter delay" {
			found = true
		}
	}
	if !found {
		t.Error("expected warning about step ordering violation")
	}
}

func TestValidateShutdownSequence_NoValveClosure(t *testing.T) {
	steps := []emergency_simulator.ShutdownStep{
		{StepOrder: 1, Action: "set_pressure", DelaySeconds: 5},
		{StepOrder: 2, Action: "set_pressure", DelaySeconds: 10},
	}
	warnings := emergency_simulator.ValidateShutdownSequence(steps)
	found := false
	for _, w := range warnings {
		if w == "no valve closure in shutdown sequence" {
			found = true
		}
	}
	if !found {
		t.Error("expected warning about no valve closure")
	}
}

func TestComputeDrillScore_FastResponse(t *testing.T) {
	score := emergency_simulator.ComputeDrillScore(500, 6, 6)
	if score != 95.0 {
		t.Errorf("expected score 95.0, got %f", score)
	}
}

func TestComputeDrillScore_SlowResponse(t *testing.T) {
	score := emergency_simulator.ComputeDrillScore(10000, 5, 5)
	if score != 0 {
		t.Errorf("expected score 0, got %f", score)
	}
}

func TestComputeDrillScore_ZeroResponseTime(t *testing.T) {
	score := emergency_simulator.ComputeDrillScore(0, 5, 5)
	if score != 100.0 {
		t.Errorf("expected score 100.0, got %f", score)
	}
}

func TestComputeDrillScore_IncompleteSteps(t *testing.T) {
	score := emergency_simulator.ComputeDrillScore(500, 3, 5)
	base := 100.0 - 500.0/100.0
	penalty := float64(5-3) / float64(5) * 50
	expected := base - penalty
	expected = float64(int(expected*100)) / 100
	if score != expected {
		t.Errorf("expected score %f, got %f", expected, score)
	}
}

func TestComputeDrillScore_AllStepsComplete(t *testing.T) {
	score := emergency_simulator.ComputeDrillScore(200, 5, 5)
	expected := 100.0 - 200.0/100.0
	if score != expected {
		t.Errorf("expected score %f, got %f", expected, score)
	}
}

func TestComputeDrillScore_NegativeClamp(t *testing.T) {
	score := emergency_simulator.ComputeDrillScore(50000, 2, 5)
	if score != 0 {
		t.Errorf("expected score 0 (clamped), got %f", score)
	}
}

func TestEndToEnd_PipelineLeakSequenceSafety(t *testing.T) {
	neighbors := []emergency_simulator.NeighborStation{
		{ID: 2, NegativePressure: 40},
	}
	steps := emergency_simulator.GeneratePipelineLeakSteps(1, []int{1, 2}, neighbors)
	warnings := emergency_simulator.ValidateShutdownSequence(steps)
	if len(warnings) != 0 {
		t.Errorf("pipeline leak sequence produced warnings: %v", warnings)
	}
}

func TestEndToEnd_PumpFailureSequenceSafety(t *testing.T) {
	neighbors := []emergency_simulator.NeighborStation{
		{ID: 2, NegativePressure: 40},
	}
	steps := emergency_simulator.GeneratePumpFailureSteps(1, []int{1, 2}, neighbors)
	warnings := emergency_simulator.ValidateShutdownSequence(steps)
	if len(warnings) != 0 {
		t.Errorf("pump failure sequence produced warnings: %v", warnings)
	}
}

func TestEndToEnd_ImpactRangeAccuracy(t *testing.T) {
	neighbors := []emergency_simulator.NeighborStation{
		{ID: 2, NegativePressure: 40},
		{ID: 3, NegativePressure: 35},
	}
	steps := emergency_simulator.GeneratePipelineLeakSteps(1, []int{1, 2, 3}, neighbors)

	for _, s := range steps {
		if s.DelaySeconds == 0 && s.TargetType == "borehole" && s.TargetID != 1 && s.TargetID != 2 && s.TargetID != 3 {
			t.Errorf("found non-epicenter borehole in immediate closure: target %d", s.TargetID)
		}
	}

	for _, s := range steps {
		if s.DelaySeconds == 0 && (s.TargetType == "pump_station" && s.TargetID != 1) {
			t.Errorf("found non-epicenter pump station in immediate response: target %d", s.TargetID)
		}
	}

	targetSet := map[int]bool{}
	for _, s := range steps {
		targetSet[s.TargetID] = true
	}
	totalTargets := len(targetSet)
	boreholeCount := 3
	pumpStationCount := 1 + len(neighbors)
	expectedTotal := boreholeCount + pumpStationCount
	if totalTargets != expectedTotal {
		t.Errorf("expected %d total affected targets, got %d", expectedTotal, totalTargets)
	}
}

func TestEndToEnd_DrillEvaluationMetrics(t *testing.T) {
	fastScore := emergency_simulator.ComputeDrillScore(100, 5, 5)
	slowScore := emergency_simulator.ComputeDrillScore(5000, 5, 5)

	if fastScore <= slowScore {
		t.Errorf("expected fast score > slow score, got fast=%f slow=%f", fastScore, slowScore)
	}

	if fastScore < 0 || slowScore < 0 {
		t.Error("scores should not be negative")
	}

	responseTimes := []float64{0, 100, 500, 1000, 2000, 5000}
	var prevScore float64 = 101
	for _, rt := range responseTimes {
		score := emergency_simulator.ComputeDrillScore(rt, 5, 5)
		if score > prevScore {
			t.Errorf("score not monotonically decreasing: prev=%f, current=%f at responseTime=%f", prevScore, score, rt)
		}
		prevScore = score
	}
}

func TestStepOrdering_PipelineLeak_DelayMonotonicity(t *testing.T) {
	neighbors := []emergency_simulator.NeighborStation{
		{ID: 2, NegativePressure: 40},
		{ID: 3, NegativePressure: 35},
	}
	steps := emergency_simulator.GeneratePipelineLeakSteps(1, []int{1, 2}, neighbors)

	for i := 1; i < len(steps); i++ {
		if steps[i].DelaySeconds < steps[i-1].DelaySeconds {
			t.Errorf("delay monotonicity violated at step %d: %f < %f", i, steps[i].DelaySeconds, steps[i-1].DelaySeconds)
		}
	}
}

func TestStepOrdering_AllScenarioTypes(t *testing.T) {
	neighbors := []emergency_simulator.NeighborStation{
		{ID: 2, NegativePressure: 40},
	}
	boreholes := []int{1, 2}

	pipelineSteps := emergency_simulator.GeneratePipelineLeakSteps(1, boreholes, neighbors)
	pumpSteps := emergency_simulator.GeneratePumpFailureSteps(1, boreholes, neighbors)
	gasSteps := emergency_simulator.GenerateGasOverConcSteps(1, boreholes, 50.0, neighbors)

	allScenarios := []struct {
		name  string
		steps []emergency_simulator.ShutdownStep
	}{
		{"pipeline_leak", pipelineSteps},
		{"pump_failure", pumpSteps},
		{"gas_over_concentration", gasSteps},
	}

	for _, sc := range allScenarios {
		if len(sc.steps) == 0 {
			t.Errorf("%s: expected at least one step", sc.name)
			continue
		}
		if sc.steps[0].Action != "close_valve" {
			t.Errorf("%s: expected first action to be close_valve, got %s", sc.name, sc.steps[0].Action)
		}
	}
}

func TestDetectCircularDependencies_NoCycle(t *testing.T) {
	steps := []emergency_simulator.ShutdownStep{
		{StepOrder: 1, TargetType: "borehole", TargetID: 1, Action: "close_valve", DelaySeconds: 0},
		{StepOrder: 2, TargetType: "pump_station", TargetID: 1, Action: "set_pressure", DelaySeconds: 5},
		{StepOrder: 3, TargetType: "pump_station", TargetID: 2, Action: "set_pressure", DelaySeconds: 10},
	}
	warnings := emergency_simulator.DetectCircularDependencies(steps)
	if len(warnings) != 0 {
		t.Errorf("expected no cycle warnings, got %v", warnings)
	}
}

func TestDetectCircularDependencies_WithCycle(t *testing.T) {
	steps := []emergency_simulator.ShutdownStep{
		{StepOrder: 1, TargetType: "borehole", TargetID: 1, Action: "close_valve", DelaySeconds: 0},
		{StepOrder: 2, TargetType: "borehole", TargetID: 1, Action: "set_pressure", DelaySeconds: 5},
		{StepOrder: 3, TargetType: "borehole", TargetID: 1, Action: "close_valve", DelaySeconds: 10},
		{StepOrder: 4, TargetType: "borehole", TargetID: 1, Action: "set_pressure", DelaySeconds: 15},
	}
	warnings := emergency_simulator.DetectCircularDependencies(steps)
	if len(warnings) == 0 {
		t.Error("expected cycle warning for alternating close_valve/set_pressure on same target")
	}
}

func TestDetectCircularDependencies_EmptySteps(t *testing.T) {
	warnings := emergency_simulator.DetectCircularDependencies(nil)
	if len(warnings) != 0 {
		t.Errorf("expected no warnings for empty steps, got %v", warnings)
	}
}

func TestDetectCircularDependencies_SingleStep(t *testing.T) {
	steps := []emergency_simulator.ShutdownStep{
		{StepOrder: 1, TargetType: "borehole", TargetID: 1, Action: "close_valve", DelaySeconds: 0},
	}
	warnings := emergency_simulator.DetectCircularDependencies(steps)
	if len(warnings) != 0 {
		t.Errorf("expected no warnings for single step, got %v", warnings)
	}
}

func TestValidateShutdownSequence_IntegratesCycleDetection(t *testing.T) {
	steps := []emergency_simulator.ShutdownStep{
		{StepOrder: 1, TargetType: "borehole", TargetID: 1, Action: "close_valve", DelaySeconds: 0},
		{StepOrder: 2, TargetType: "borehole", TargetID: 1, Action: "set_pressure", DelaySeconds: 5},
		{StepOrder: 3, TargetType: "borehole", TargetID: 1, Action: "close_valve", DelaySeconds: 10},
		{StepOrder: 4, TargetType: "borehole", TargetID: 1, Action: "set_pressure", DelaySeconds: 15},
	}
	warnings := emergency_simulator.ValidateShutdownSequence(steps)
	found := false
	for _, w := range warnings {
		if len(w) > 0 {
			found = true
		}
	}
	if !found {
		t.Error("ValidateShutdownSequence should detect cycle dependency via integrated DetectCircularDependencies")
	}
}

func TestHasActionDependency_CloseValveThenPressure(t *testing.T) {
	a := emergency_simulator.ShutdownStep{Action: "close_valve"}
	b := emergency_simulator.ShutdownStep{Action: "set_pressure"}
	if !emergency_simulator.HasActionDependency(a, b) {
		t.Error("close_valve -> set_pressure should be a dependency")
	}
}

func TestHasActionDependency_NoDependency(t *testing.T) {
	a := emergency_simulator.ShutdownStep{Action: "set_pressure"}
	b := emergency_simulator.ShutdownStep{Action: "close_valve"}
	if emergency_simulator.HasActionDependency(a, b) {
		t.Error("set_pressure -> close_valve should not be a dependency")
	}
}

func TestPipelineGraph_AddNodeAndGet(t *testing.T) {
	g := emergency_simulator.NewPipelineGraph()
	metadata := map[string]float64{"negative_pressure": 42.5, "flow_rate": 100.0}
	g.AddNode(1, "pump_station", metadata)

	node := g.GetNode(1)
	if node == nil {
		t.Fatal("GetNode(1) returned nil, expected non-nil node")
	}
	if node.ID != 1 {
		t.Errorf("node.ID = %d, want 1", node.ID)
	}
	if node.NodeType != "pump_station" {
		t.Errorf("node.NodeType = %q, want %q", node.NodeType, "pump_station")
	}
	if node.Metadata["negative_pressure"] != 42.5 {
		t.Errorf("node.Metadata[\"negative_pressure\"] = %v, want 42.5", node.Metadata["negative_pressure"])
	}
	if node.Metadata["flow_rate"] != 100.0 {
		t.Errorf("node.Metadata[\"flow_rate\"] = %v, want 100.0", node.Metadata["flow_rate"])
	}

	missingNode := g.GetNode(999)
	if missingNode != nil {
		t.Error("GetNode(999) should return nil for non-existent node")
	}
}

func TestPipelineGraph_AddEdgeAndGetNeighbors(t *testing.T) {
	g := emergency_simulator.NewPipelineGraph()
	g.AddNode(1, "pump_station", nil)
	g.AddNode(2, "pump_station", nil)
	g.AddEdge(1, 2, "pipeline", 1.0)

	neighbors := g.GetNeighbors(1)
	if len(neighbors) != 1 {
		t.Fatalf("GetNeighbors(1) returned %d neighbors, want 1", len(neighbors))
	}
	if neighbors[0] != 2 {
		t.Errorf("neighbors[0] = %d, want 2", neighbors[0])
	}

	neighbors2 := g.GetNeighbors(2)
	if len(neighbors2) != 0 {
		t.Errorf("GetNeighbors(2) returned %d neighbors, want 0", len(neighbors2))
	}
}

func TestPipelineGraph_TopologicalSort_NoCycle(t *testing.T) {
	g := emergency_simulator.NewPipelineGraph()
	g.AddNode(1, "pump_station", nil)
	g.AddNode(2, "pump_station", nil)
	g.AddNode(3, "pump_station", nil)
	g.AddEdge(1, 2, "pipeline", 1.0)
	g.AddEdge(2, 3, "pipeline", 1.0)

	sorted, err := g.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort returned error: %v", err)
	}
	if len(sorted) != 3 {
		t.Fatalf("expected 3 nodes in sorted order, got %d", len(sorted))
	}

	pos := make(map[int]int)
	for i, id := range sorted {
		pos[id] = i
	}
	if pos[1] > pos[2] {
		t.Error("node 1 should come before node 2 in topological order")
	}
	if pos[2] > pos[3] {
		t.Error("node 2 should come before node 3 in topological order")
	}
}

func TestPipelineGraph_TopologicalSort_WithCycle(t *testing.T) {
	g := emergency_simulator.NewPipelineGraph()
	g.AddNode(1, "pump_station", nil)
	g.AddNode(2, "pump_station", nil)
	g.AddNode(3, "pump_station", nil)
	g.AddEdge(1, 2, "pipeline", 1.0)
	g.AddEdge(2, 3, "pipeline", 1.0)
	g.AddEdge(3, 1, "pipeline", 1.0)

	_, err := g.TopologicalSort()
	if err == nil {
		t.Error("TopologicalSort should return error for cyclic graph")
	}
}

func TestPipelineGraph_DetectCycle_NoCycle(t *testing.T) {
	g := emergency_simulator.NewPipelineGraph()
	g.AddNode(1, "pump_station", nil)
	g.AddNode(2, "pump_station", nil)
	g.AddEdge(1, 2, "pipeline", 1.0)

	if g.DetectCycle() {
		t.Error("DetectCycle should return false for DAG")
	}
}

func TestPipelineGraph_DetectCycle_WithCycle(t *testing.T) {
	g := emergency_simulator.NewPipelineGraph()
	g.AddNode(1, "pump_station", nil)
	g.AddNode(2, "pump_station", nil)
	g.AddEdge(1, 2, "pipeline", 1.0)
	g.AddEdge(2, 1, "pipeline", 1.0)

	if !g.DetectCycle() {
		t.Error("DetectCycle should return true for cyclic graph")
	}
}

func TestPipelineGraph_FindReachableNodes(t *testing.T) {
	g := emergency_simulator.NewPipelineGraph()
	g.AddNode(1, "pump_station", nil)
	g.AddNode(2, "pump_station", nil)
	g.AddNode(3, "pump_station", nil)
	g.AddNode(4, "pump_station", nil)
	g.AddEdge(1, 2, "pipeline", 1.0)
	g.AddEdge(1, 3, "pipeline", 1.0)
	g.AddEdge(2, 4, "pipeline", 1.0)

	reachable := g.FindReachableNodes(1)
	if len(reachable) != 4 {
		t.Fatalf("expected 4 reachable nodes from node 1, got %d", len(reachable))
	}

	reachableSet := make(map[int]bool)
	for _, id := range reachable {
		reachableSet[id] = true
	}
	for _, expected := range []int{1, 2, 3, 4} {
		if !reachableSet[expected] {
			t.Errorf("expected node %d to be reachable from node 1", expected)
		}
	}

	reachableFrom3 := g.FindReachableNodes(3)
	if len(reachableFrom3) != 1 {
		t.Errorf("expected 1 reachable node from node 3, got %d", len(reachableFrom3))
	}
}

func TestPipelineGraph_EmptyGraph(t *testing.T) {
	g := emergency_simulator.NewPipelineGraph()

	node := g.GetNode(1)
	if node != nil {
		t.Error("GetNode on empty graph should return nil")
	}

	neighbors := g.GetNeighbors(1)
	if len(neighbors) != 0 {
		t.Errorf("GetNeighbors on empty graph should return empty slice, got %d", len(neighbors))
	}

	sorted, err := g.TopologicalSort()
	if err != nil {
		t.Errorf("TopologicalSort on empty graph should not error, got: %v", err)
	}
	if len(sorted) != 0 {
		t.Errorf("TopologicalSort on empty graph should return empty slice, got %d nodes", len(sorted))
	}

	if g.DetectCycle() {
		t.Error("DetectCycle on empty graph should return false")
	}

	reachable := g.FindReachableNodes(1)
	if len(reachable) != 0 {
		t.Errorf("FindReachableNodes on empty graph should return empty slice, got %d", len(reachable))
	}
}
