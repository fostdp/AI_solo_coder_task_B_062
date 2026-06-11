package emergency_simulator

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"

	"gas-drainage-system/internal/database"
	"gas-drainage-system/internal/models"
)

type Broadcaster interface {
	Broadcast(msgType string, payload interface{})
}

type CommandDispatcherer interface {
	Dispatch(ctx context.Context, targetType string, targetID int, command interface{}) error
}

type EmergencySimulator struct {
	db         *database.DB
	hub        Broadcaster
	dispatcher CommandDispatcherer
	graph      *PipelineGraph
}

func NewEmergencySimulator(db *database.DB, hub Broadcaster, dispatcher CommandDispatcherer) *EmergencySimulator {
	return &EmergencySimulator{
		db:         db,
		hub:        hub,
		dispatcher: dispatcher,
		graph:      NewPipelineGraph(),
	}
}

func (m *EmergencySimulator) LoadGraph(ctx context.Context) error {
	if err := m.graph.LoadFromDB(ctx, m.db.Pool); err != nil {
		return fmt.Errorf("load graph from db: %w", err)
	}
	return nil
}

func (m *EmergencySimulator) CreateScenario(ctx context.Context, name, scenarioType, description, epicenterType string, epicenterID int, severity string) (*models.EmergencyScenario, error) {
	var pumpStationID int
	switch epicenterType {
	case "pump_station":
		pumpStationID = epicenterID
	case "borehole":
		err := m.db.Pool.QueryRow(ctx, "SELECT pump_station_id FROM boreholes WHERE id = $1", epicenterID).Scan(&pumpStationID)
		if err != nil {
			return nil, fmt.Errorf("query borehole pump station: %w", err)
		}
	case "pipeline":
		err := m.db.Pool.QueryRow(ctx, "SELECT pump_station_id FROM pipelines WHERE id = $1", epicenterID).Scan(&pumpStationID)
		if err != nil {
			return nil, fmt.Errorf("query pipeline pump station: %w", err)
		}
	default:
		pumpStationID = epicenterID
	}

	if _, err := m.graph.TopologicalSort(); err != nil {
		return nil, fmt.Errorf("cycle detected in dependency graph: %w", err)
	}

	var scenario models.EmergencyScenario
	err := m.db.Pool.QueryRow(ctx,
		`INSERT INTO emergency_scenarios (name, scenario_type, description, epicenter_type, epicenter_id, severity, status, created_at) VALUES ($1, $2, $3, $4, $5, $6, 'created', NOW()) RETURNING id, name, scenario_type, description, epicenter_type, epicenter_id, severity, status, created_at`,
		name, scenarioType, description, epicenterType, epicenterID, severity,
	).Scan(&scenario.ID, &scenario.Name, &scenario.ScenarioType, &scenario.Description, &scenario.EpicenterType, &scenario.EpicenterID, &scenario.Severity, &scenario.Status, &scenario.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert scenario: %w", err)
	}

	boreholeRows, err := m.db.Pool.Query(ctx, "SELECT id FROM boreholes WHERE pump_station_id = $1", pumpStationID)
	if err != nil {
		return nil, fmt.Errorf("query boreholes: %w", err)
	}
	var boreholeIDs []int
	for boreholeRows.Next() {
		var id int
		if err := boreholeRows.Scan(&id); err != nil {
			boreholeRows.Close()
			return nil, fmt.Errorf("scan borehole: %w", err)
		}
		boreholeIDs = append(boreholeIDs, id)
	}
	boreholeRows.Close()

	neighborIDs := m.graph.GetNeighbors(pumpStationID)
	var neighbors []NeighborStation
	for _, nid := range neighborIDs {
		node := m.graph.GetNode(nid)
		var negPressure float64
		if node != nil && node.Metadata != nil {
			negPressure = node.Metadata["negative_pressure"]
		}
		neighbors = append(neighbors, NeighborStation{
			ID:               nid,
			NegativePressure: negPressure,
		})
	}

	var epicenterPressure float64
	err = m.db.Pool.QueryRow(ctx, "SELECT negative_pressure FROM pump_stations WHERE id = $1", pumpStationID).Scan(&epicenterPressure)
	if err != nil {
		return nil, fmt.Errorf("query epicenter pressure: %w", err)
	}

	stepOrder := 0

	switch scenarioType {
	case "pipeline_leak":
		stepOrder++
		for _, bhID := range boreholeIDs {
			desc := fmt.Sprintf("Close valve on borehole %d of pump station %d", bhID, pumpStationID)
			_, err = m.db.Pool.Exec(ctx,
				`INSERT INTO emergency_shutdown_steps (scenario_id, step_order, target_type, target_id, action, action_value, delay_seconds, description, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')`,
				scenario.ID, stepOrder, "borehole", bhID, "close_valve", 0, 0, desc,
			)
			if err != nil {
				return nil, fmt.Errorf("insert step: %w", err)
			}
		}

		stepOrder++
		{
			desc := fmt.Sprintf("Reduce pressure on pump station %d to 0", pumpStationID)
			_, err = m.db.Pool.Exec(ctx,
				`INSERT INTO emergency_shutdown_steps (scenario_id, step_order, target_type, target_id, action, action_value, delay_seconds, description, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')`,
				scenario.ID, stepOrder, "pump_station", pumpStationID, "set_pressure", 0, 5, desc,
			)
			if err != nil {
				return nil, fmt.Errorf("insert step: %w", err)
			}
		}

		stepOrder++
		for _, n := range neighbors {
			nbhRows, qErr := m.db.Pool.Query(ctx, "SELECT id FROM boreholes WHERE pump_station_id = $1", n.ID)
			if qErr != nil {
				return nil, fmt.Errorf("query neighbor boreholes: %w", qErr)
			}
			for nbhRows.Next() {
				var nbhID int
				if sErr := nbhRows.Scan(&nbhID); sErr != nil {
					nbhRows.Close()
					return nil, fmt.Errorf("scan neighbor borehole: %w", sErr)
				}
				desc := fmt.Sprintf("Close valve on borehole %d of neighboring pump station %d", nbhID, n.ID)
				_, err = m.db.Pool.Exec(ctx,
					`INSERT INTO emergency_shutdown_steps (scenario_id, step_order, target_type, target_id, action, action_value, delay_seconds, description, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')`,
					scenario.ID, stepOrder, "borehole", nbhID, "close_valve", 0, 15, desc,
				)
				if err != nil {
					nbhRows.Close()
					return nil, fmt.Errorf("insert step: %w", err)
				}
			}
			nbhRows.Close()
		}

		stepOrder++
		for _, n := range neighbors {
			desc := fmt.Sprintf("Reduce pressure on neighboring pump station %d by 50%%", n.ID)
			_, err = m.db.Pool.Exec(ctx,
				`INSERT INTO emergency_shutdown_steps (scenario_id, step_order, target_type, target_id, action, action_value, delay_seconds, description, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')`,
				scenario.ID, stepOrder, "pump_station", n.ID, "set_pressure", n.NegativePressure*0.5, 20, desc,
			)
			if err != nil {
				return nil, fmt.Errorf("insert step: %w", err)
			}
		}

	case "pump_failure":
		stepOrder++
		for _, bhID := range boreholeIDs {
			desc := fmt.Sprintf("Close valve on borehole %d of failed pump station %d", bhID, pumpStationID)
			_, err = m.db.Pool.Exec(ctx,
				`INSERT INTO emergency_shutdown_steps (scenario_id, step_order, target_type, target_id, action, action_value, delay_seconds, description, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')`,
				scenario.ID, stepOrder, "borehole", bhID, "close_valve", 0, 0, desc,
			)
			if err != nil {
				return nil, fmt.Errorf("insert step: %w", err)
			}
		}

		stepOrder++
		{
			desc := fmt.Sprintf("Set pressure on failed pump station %d to 0", pumpStationID)
			_, err = m.db.Pool.Exec(ctx,
				`INSERT INTO emergency_shutdown_steps (scenario_id, step_order, target_type, target_id, action, action_value, delay_seconds, description, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')`,
				scenario.ID, stepOrder, "pump_station", pumpStationID, "set_pressure", 0, 3, desc,
			)
			if err != nil {
				return nil, fmt.Errorf("insert step: %w", err)
			}
		}

		stepOrder++
		for _, n := range neighbors {
			desc := fmt.Sprintf("Increase pressure on neighboring pump station %d by 20%%", n.ID)
			_, err = m.db.Pool.Exec(ctx,
				`INSERT INTO emergency_shutdown_steps (scenario_id, step_order, target_type, target_id, action, action_value, delay_seconds, description, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')`,
				scenario.ID, stepOrder, "pump_station", n.ID, "set_pressure", n.NegativePressure*1.2, 10, desc,
			)
			if err != nil {
				return nil, fmt.Errorf("insert step: %w", err)
			}
		}

		stepOrder++
		for _, n := range neighbors {
			nbhRows, qErr := m.db.Pool.Query(ctx, "SELECT id FROM boreholes WHERE pump_station_id = $1", n.ID)
			if qErr != nil {
				return nil, fmt.Errorf("query neighbor boreholes: %w", qErr)
			}
			for nbhRows.Next() {
				var nbhID int
				if sErr := nbhRows.Scan(&nbhID); sErr != nil {
					nbhRows.Close()
					return nil, fmt.Errorf("scan neighbor borehole: %w", sErr)
				}
				desc := fmt.Sprintf("Open valve on borehole %d of neighboring pump station %d to 80%%", nbhID, n.ID)
				_, err = m.db.Pool.Exec(ctx,
					`INSERT INTO emergency_shutdown_steps (scenario_id, step_order, target_type, target_id, action, action_value, delay_seconds, description, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')`,
					scenario.ID, stepOrder, "borehole", nbhID, "set_valve", 80, 15, desc,
				)
				if err != nil {
					nbhRows.Close()
					return nil, fmt.Errorf("insert step: %w", err)
				}
			}
			nbhRows.Close()
		}

	case "gas_over_concentration":
		stepOrder++
		for _, bhID := range boreholeIDs {
			desc := fmt.Sprintf("Close valve on affected borehole %d of pump station %d", bhID, pumpStationID)
			_, err = m.db.Pool.Exec(ctx,
				`INSERT INTO emergency_shutdown_steps (scenario_id, step_order, target_type, target_id, action, action_value, delay_seconds, description, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')`,
				scenario.ID, stepOrder, "borehole", bhID, "close_valve", 0, 0, desc,
			)
			if err != nil {
				return nil, fmt.Errorf("insert step: %w", err)
			}
		}

		stepOrder++
		{
			desc := fmt.Sprintf("Reduce pressure on affected pump station %d by 40%%", pumpStationID)
			_, err = m.db.Pool.Exec(ctx,
				`INSERT INTO emergency_shutdown_steps (scenario_id, step_order, target_type, target_id, action, action_value, delay_seconds, description, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')`,
				scenario.ID, stepOrder, "pump_station", pumpStationID, "set_pressure", epicenterPressure*0.6, 5, desc,
			)
			if err != nil {
				return nil, fmt.Errorf("insert step: %w", err)
			}
		}

		stepOrder++
		for _, n := range neighbors {
			desc := fmt.Sprintf("Increase ventilation on neighboring pump station %d", n.ID)
			_, err = m.db.Pool.Exec(ctx,
				`INSERT INTO emergency_shutdown_steps (scenario_id, step_order, target_type, target_id, action, action_value, delay_seconds, description, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 'pending')`,
				scenario.ID, stepOrder, "pump_station", n.ID, "set_pressure", n.NegativePressure*1.1, 10, desc,
			)
			if err != nil {
				return nil, fmt.Errorf("insert step: %w", err)
			}
		}
	}

	_, err = m.db.Pool.Exec(ctx, "UPDATE emergency_scenarios SET status = 'ready' WHERE id = $1", scenario.ID)
	if err != nil {
		return nil, fmt.Errorf("update scenario status: %w", err)
	}
	scenario.Status = "ready"

	m.hub.Broadcast("emergency_scenario_created", scenario)
	return &scenario, nil
}

func (m *EmergencySimulator) StartDrill(ctx context.Context, scenarioID int, drillName string) (*models.DrillRecord, error) {
	var drill models.DrillRecord
	err := m.db.Pool.QueryRow(ctx,
		`INSERT INTO drill_records (scenario_id, drill_name, started_at, created_at) VALUES ($1, $2, NOW(), NOW()) RETURNING id, scenario_id, drill_name, started_at, completed_at, total_response_time_ms, steps_completed, steps_total, score, notes, created_at`,
		scenarioID, drillName,
	).Scan(&drill.ID, &drill.ScenarioID, &drill.DrillName, &drill.StartedAt, &drill.CompletedAt, &drill.TotalResponseTimeMs, &drill.StepsCompleted, &drill.StepsTotal, &drill.Score, &drill.Notes, &drill.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert drill record: %w", err)
	}

	_, err = m.db.Pool.Exec(ctx, "UPDATE emergency_scenarios SET status = 'active' WHERE id = $1", scenarioID)
	if err != nil {
		return nil, fmt.Errorf("update scenario status: %w", err)
	}

	rows, err := m.db.Pool.Query(ctx,
		"SELECT id, scenario_id, step_order, target_type, target_id, action, action_value, delay_seconds, description, status, executed_at, response_time_ms FROM emergency_shutdown_steps WHERE scenario_id = $1 ORDER BY step_order",
		scenarioID,
	)
	if err != nil {
		return nil, fmt.Errorf("query steps: %w", err)
	}
	var steps []models.EmergencyShutdownStep
	for rows.Next() {
		var s models.EmergencyShutdownStep
		if err := rows.Scan(&s.ID, &s.ScenarioID, &s.StepOrder, &s.TargetType, &s.TargetID, &s.Action, &s.ActionValue, &s.DelaySeconds, &s.Description, &s.Status, &s.ExecutedAt, &s.ResponseTimeMs); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan step: %w", err)
		}
		steps = append(steps, s)
	}
	rows.Close()

	drillStart := time.Now()
	var totalResponseTimeMs float64
	stepsCompleted := 0

	for _, step := range steps {
		elapsed := time.Since(drillStart).Seconds()
		waitDuration := step.DelaySeconds - elapsed
		if waitDuration > 0 {
			select {
			case <-time.After(time.Duration(waitDuration * float64(time.Second))):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		cmd := map[string]interface{}{
			"action": step.Action,
			"value":  step.ActionValue,
		}
		cmdJSON, _ := json.Marshal(cmd)
		log.Printf("Dispatching step %d: %s -> %s/%d: %s", step.StepOrder, step.Action, step.TargetType, step.TargetID, string(cmdJSON))

		execStart := time.Now()
		dispatchErr := m.dispatcher.Dispatch(ctx, step.TargetType, step.TargetID, cmd)
		responseTimeMs := float64(time.Since(execStart).Milliseconds())
		if dispatchErr != nil {
			log.Printf("Dispatch error for step %d: %v", step.ID, dispatchErr)
		}

		now := time.Now()
		_, err = m.db.Pool.Exec(ctx,
			"UPDATE emergency_shutdown_steps SET status = 'executed', executed_at = $1, response_time_ms = $2 WHERE id = $3",
			now, responseTimeMs, step.ID,
		)
		if err != nil {
			log.Printf("Update step error: %v", err)
		}

		totalResponseTimeMs += responseTimeMs
		stepsCompleted++

		m.hub.Broadcast("emergency_step_executed", map[string]interface{}{
			"step_id":          step.ID,
			"step_order":       step.StepOrder,
			"target_type":      step.TargetType,
			"target_id":        step.TargetID,
			"action":           step.Action,
			"action_value":     step.ActionValue,
			"response_time_ms": responseTimeMs,
		})
	}

	score := 100.0 - totalResponseTimeMs/100
	if score < 0 {
		score = 0
	}

	completedAt := time.Now()
	_, err = m.db.Pool.Exec(ctx,
		"UPDATE drill_records SET completed_at = $1, total_response_time_ms = $2, steps_completed = $3, steps_total = $4, score = $5 WHERE id = $6",
		completedAt, totalResponseTimeMs, stepsCompleted, len(steps), score, drill.ID,
	)
	if err != nil {
		return nil, fmt.Errorf("update drill record: %w", err)
	}

	drill.CompletedAt = &completedAt
	drill.TotalResponseTimeMs = totalResponseTimeMs
	drill.StepsCompleted = stepsCompleted
	drill.StepsTotal = len(steps)
	drill.Score = score

	m.hub.Broadcast("emergency_drill_completed", drill)
	return &drill, nil
}

func (m *EmergencySimulator) GetScenarios(ctx context.Context) ([]models.EmergencyScenario, error) {
	rows, err := m.db.Pool.Query(ctx, "SELECT id, name, scenario_type, description, epicenter_type, epicenter_id, severity, status, created_at FROM emergency_scenarios")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scenarios []models.EmergencyScenario
	for rows.Next() {
		var s models.EmergencyScenario
		if err := rows.Scan(&s.ID, &s.Name, &s.ScenarioType, &s.Description, &s.EpicenterType, &s.EpicenterID, &s.Severity, &s.Status, &s.CreatedAt); err != nil {
			return nil, err
		}
		scenarios = append(scenarios, s)
	}
	return scenarios, rows.Err()
}

func (m *EmergencySimulator) GetScenarioSteps(ctx context.Context, scenarioID int) ([]models.EmergencyShutdownStep, error) {
	rows, err := m.db.Pool.Query(ctx,
		"SELECT id, scenario_id, step_order, target_type, target_id, action, action_value, delay_seconds, description, status, executed_at, response_time_ms FROM emergency_shutdown_steps WHERE scenario_id = $1",
		scenarioID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var steps []models.EmergencyShutdownStep
	for rows.Next() {
		var s models.EmergencyShutdownStep
		if err := rows.Scan(&s.ID, &s.ScenarioID, &s.StepOrder, &s.TargetType, &s.TargetID, &s.Action, &s.ActionValue, &s.DelaySeconds, &s.Description, &s.Status, &s.ExecutedAt, &s.ResponseTimeMs); err != nil {
			return nil, err
		}
		steps = append(steps, s)
	}
	return steps, rows.Err()
}

func (m *EmergencySimulator) GetDrillRecords(ctx context.Context) ([]models.DrillRecord, error) {
	rows, err := m.db.Pool.Query(ctx,
		"SELECT id, scenario_id, drill_name, started_at, completed_at, total_response_time_ms, steps_completed, steps_total, score, notes, created_at FROM drill_records ORDER BY created_at DESC LIMIT 20",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []models.DrillRecord
	for rows.Next() {
		var r models.DrillRecord
		if err := rows.Scan(&r.ID, &r.ScenarioID, &r.DrillName, &r.StartedAt, &r.CompletedAt, &r.TotalResponseTimeMs, &r.StepsCompleted, &r.StepsTotal, &r.Score, &r.Notes, &r.CreatedAt); err != nil {
			return nil, err
		}
		records = append(records, r)
	}
	return records, rows.Err()
}

func (m *EmergencySimulator) GetActiveDrill(ctx context.Context) (*models.DrillRecord, error) {
	var drill models.DrillRecord
	err := m.db.Pool.QueryRow(ctx,
		"SELECT id, scenario_id, drill_name, started_at, completed_at, total_response_time_ms, steps_completed, steps_total, score, notes, created_at FROM drill_records WHERE completed_at IS NULL",
	).Scan(&drill.ID, &drill.ScenarioID, &drill.DrillName, &drill.StartedAt, &drill.CompletedAt, &drill.TotalResponseTimeMs, &drill.StepsCompleted, &drill.StepsTotal, &drill.Score, &drill.Notes, &drill.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &drill, nil
}
