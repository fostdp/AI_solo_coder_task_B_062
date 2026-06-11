package power_generator

import (
	"context"
	"log"
	"math"
	"time"

	"gas-drainage-system/internal/database"
	"gas-drainage-system/internal/models"
)

type Broadcaster interface {
	Broadcast(msgType string, payload interface{})
}

type PowerGenerator struct {
	db                  *database.DB
	hub                 Broadcaster
	interval            time.Duration
	smoothedFlow        float64
	smoothedConcentration float64
	stablePowerKW       float64
	stableDailyKWh      float64
}

func NewPowerGenerator(db *database.DB, hub Broadcaster, interval time.Duration) *PowerGenerator {
	return &PowerGenerator{
		db:       db,
		hub:      hub,
		interval: interval,
	}
}

func (pg *PowerGenerator) Start(ctx context.Context) {
	ticker := time.NewTicker(pg.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			calcCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			_, err := pg.Calculate(calcCtx)
			cancel()
			if err != nil {
				log.Printf("PowerGenerator calculate error: %v", err)
			}
		case <-ctx.Done():
			return
		}
	}
}

func (pg *PowerGenerator) Calculate(ctx context.Context) (*models.GasPowerSummary, error) {
	var totalFlow, avgConcentration float64
	err := pg.db.Pool.QueryRow(ctx,
		"SELECT COALESCE(SUM(gas_flow), 0), COALESCE(AVG(gas_concentration), 0) FROM borehole_data WHERE recorded_at >= NOW() - INTERVAL '1 hour'",
	).Scan(&totalFlow, &avgConcentration)
	if err != nil {
		return nil, err
	}

	alpha := 0.3
	if pg.smoothedFlow == 0 {
		pg.smoothedFlow = totalFlow
		pg.smoothedConcentration = avgConcentration
	} else {
		pg.smoothedFlow = alpha*totalFlow + (1-alpha)*pg.smoothedFlow
		pg.smoothedConcentration = alpha*avgConcentration + (1-alpha)*pg.smoothedConcentration
	}

	stableThreshold := 0.05
	flowChange := 0.0
	if pg.smoothedFlow > 0 {
		flowChange = math.Abs(totalFlow-pg.smoothedFlow) / pg.smoothedFlow
	}
	concChange := 0.0
	if pg.smoothedConcentration > 0 {
		concChange = math.Abs(avgConcentration-pg.smoothedConcentration) / pg.smoothedConcentration
	}
	isStable := flowChange < stableThreshold && concChange < stableThreshold

	smoothedFlow := pg.smoothedFlow
	smoothedConc := pg.smoothedConcentration

	rows, err := pg.db.Pool.Query(ctx,
		"SELECT id, name, pump_station_id, ST_X(geom), ST_Y(geom), rated_power_kw, min_concentration, efficiency, status FROM gas_power_stations ORDER BY id",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type stationRow struct {
		id               int
		name             string
		pumpStationID    int
		lng              float64
		lat              float64
		ratedPowerKW     float64
		minConcentration float64
		efficiency       float64
		status           string
	}

	var stations []stationRow
	for rows.Next() {
		var s stationRow
		if err := rows.Scan(&s.id, &s.name, &s.pumpStationID, &s.lng, &s.lat, &s.ratedPowerKW, &s.minConcentration, &s.efficiency, &s.status); err != nil {
			return nil, err
		}
		stations = append(stations, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var totalRatedPower float64
	for _, s := range stations {
		totalRatedPower += s.ratedPowerKW
	}

	summary := &models.GasPowerSummary{
		TotalAvailableFlow: smoothedFlow,
		AvgConcentration:   smoothedConc,
	}

	var rawTotalPowerKW float64
	var rawTotalDailyKWh float64
	var stationStatuses []models.PowerStationStatus

	for _, s := range stations {
		var availableGasFlow float64
		if totalRatedPower > 0 {
			availableGasFlow = smoothedFlow * (s.ratedPowerKW / totalRatedPower)
		}

		availableGasConcentration := smoothedConc

		var currentPowerKW, utilizationRatio, dailyEnergyKWh float64

		if availableGasConcentration >= s.minConcentration {
			q := availableGasFlow * (availableGasConcentration / 100) * 35.8
			p := q * s.efficiency / 0.06
			currentPowerKW = math.Min(p, s.ratedPowerKW)
			utilizationRatio = currentPowerKW / s.ratedPowerKW
		}

		var existingDailyKWh float64
		err := pg.db.Pool.QueryRow(ctx,
			"SELECT COALESCE(daily_energy_kwh, 0) FROM gas_power_data WHERE power_station_id = $1 ORDER BY recorded_at DESC LIMIT 1",
			s.id,
		).Scan(&existingDailyKWh)
		if err != nil {
			dailyEnergyKWh = currentPowerKW * 24 * utilizationRatio
		} else {
			dailyEnergyKWh = existingDailyKWh
		}

		_, err = pg.db.Pool.Exec(ctx,
			"INSERT INTO gas_power_data (power_station_id, available_gas_flow, available_gas_concentration, current_power_kw, daily_energy_kwh, generator_efficiency, recorded_at) VALUES ($1, $2, $3, $4, $5, $6, NOW())",
			s.id, availableGasFlow, availableGasConcentration, currentPowerKW, dailyEnergyKWh, s.efficiency,
		)
		if err != nil {
			log.Printf("insert gas_power_data error for station %d: %v", s.id, err)
			continue
		}

		stationStatuses = append(stationStatuses, models.PowerStationStatus{
			ID:               s.id,
			Name:             s.name,
			RatedPowerKW:     s.ratedPowerKW,
			CurrentPowerKW:   currentPowerKW,
			DailyEnergyKWh:   dailyEnergyKWh,
			UtilizationRatio: utilizationRatio,
			Status:           s.status,
		})

		rawTotalPowerKW += currentPowerKW
		rawTotalDailyKWh += dailyEnergyKWh
	}

	if isStable && pg.stablePowerKW > 0 {
		beta := 0.7
		summary.TotalCurrentPowerKW = beta*pg.stablePowerKW + (1-beta)*rawTotalPowerKW
		summary.TotalDailyEnergyKWh = beta*pg.stableDailyKWh + (1-beta)*rawTotalDailyKWh
	} else {
		summary.TotalCurrentPowerKW = rawTotalPowerKW
		summary.TotalDailyEnergyKWh = rawTotalDailyKWh
	}

	pg.stablePowerKW = summary.TotalCurrentPowerKW
	pg.stableDailyKWh = summary.TotalDailyEnergyKWh

	summary.Stations = stationStatuses

	pg.hub.Broadcast("power_update", summary)

	return summary, nil
}
