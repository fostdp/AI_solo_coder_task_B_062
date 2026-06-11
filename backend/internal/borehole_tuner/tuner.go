package borehole_tuner

import (
	"context"
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"gas-drainage-system/internal/database"
	"gas-drainage-system/internal/models"
)

type Broadcaster interface {
	Broadcast(msgType string, payload interface{})
}

type InferRequest struct {
	Ctx      context.Context
	ResultCh chan *InferResult
}

type InferResult struct {
	Predictions []models.BoreholePrediction
	Err         error
}

type BoreholeTuner struct {
	db        *database.DB
	hub       Broadcaster
	interval  time.Duration
	PredictCh chan struct{}
	InferCh   chan *InferRequest
}

func NewBoreholeTuner(db *database.DB, hub Broadcaster, interval time.Duration) *BoreholeTuner {
	return &BoreholeTuner{
		db:        db,
		hub:       hub,
		interval:  interval,
		PredictCh: make(chan struct{}, 1),
		InferCh:   make(chan *InferRequest),
	}
}

func (t *BoreholeTuner) Start(ctx context.Context) {
	go t.startInferWorker()

	ticker := time.NewTicker(t.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			predCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
			resultCh := make(chan *InferResult, 1)
			req := &InferRequest{
				Ctx:      predCtx,
				ResultCh: resultCh,
			}
			select {
			case t.InferCh <- req:
			default:
				log.Printf("borehole tuner: infer channel full, skipping tick")
			}
			go func() {
				defer cancel()
				result := <-resultCh
				if result.Err != nil {
					log.Printf("borehole prediction error: %v", result.Err)
				}
				_ = result.Predictions
			}()
		case <-ctx.Done():
			return
		}
	}
}

func (t *BoreholeTuner) startInferWorker() {
	for req := range t.InferCh {
		predictions, err := t.Predict(req.Ctx)
		req.ResultCh <- &InferResult{
			Predictions: predictions,
			Err:         err,
		}
	}
}

func (t *BoreholeTuner) Predict(ctx context.Context) ([]models.BoreholePrediction, error) {
	rows, err := t.db.Pool.Query(ctx,
		"SELECT b.id, b.pump_station_id, bd.gas_concentration, bd.recorded_at FROM borehole_data bd JOIN boreholes b ON bd.borehole_id = b.id WHERE bd.recorded_at >= NOW() - INTERVAL '7 days' ORDER BY b.pump_station_id, bd.borehole_id, bd.recorded_at",
	)
	if err != nil {
		return nil, fmt.Errorf("query concentration history: %w", err)
	}
	defer rows.Close()

	type dataPoint struct {
		concentration float64
		recordedAt    time.Time
	}
	type boreholeKey struct {
		boreholeID    int
		pumpStationID int
	}
	grouped := make(map[boreholeKey][]dataPoint)
	for rows.Next() {
		var boreholeID, pumpStationID int
		var conc float64
		var recordedAt time.Time
		if err := rows.Scan(&boreholeID, &pumpStationID, &conc, &recordedAt); err != nil {
			return nil, fmt.Errorf("scan concentration data: %w", err)
		}
		key := boreholeKey{boreholeID: boreholeID, pumpStationID: pumpStationID}
		grouped[key] = append(grouped[key], dataPoint{concentration: conc, recordedAt: recordedAt})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate concentration rows: %w", err)
	}

	stationGroups := make(map[int][]boreholeKey)
	for key := range grouped {
		stationGroups[key.pumpStationID] = append(stationGroups[key.pumpStationID], key)
	}

	type predictResult struct {
		prediction models.BoreholePrediction
		err        error
	}

	var mu sync.Mutex
	var allPredictions []models.BoreholePrediction
	var firstErr error

	var wg sync.WaitGroup
	sem := make(chan struct{}, 10)

	for stationID, boreholeKeys := range stationGroups {
		wg.Add(1)
		go func(sid int, keys []boreholeKey) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			var groupPredictions []models.BoreholePrediction

			for _, key := range keys {
				points := grouped[key]
				if len(points) < 5 {
					continue
				}

				pts := make([]ConcentrationPoint, len(points))
				for i, pt := range points {
					pts[i] = ConcentrationPoint{Concentration: pt.concentration, RecordedAt: pt.recordedAt}
				}

				decayRate, c0, _ := FitExponentialDecay(pts)

				currentConcentration := points[len(points)-1].concentration
				predictedDaysToLow := PredictDaysToLow(decayRate, c0, currentConcentration)
				predictedConcentration7d := PredictConcentration7d(c0, decayRate)

				var pressureReallocated float64
				var recommendation string

				if predictedDaysToLow >= 0 && predictedDaysToLow < 7 {
					var currentPressure float64
					err := t.db.Pool.QueryRow(ctx,
						"SELECT b.negative_pressure FROM boreholes b WHERE b.id = $1",
						key.boreholeID,
					).Scan(&currentPressure)
					if err != nil {
						log.Printf("query borehole pressure for id %d: %v", key.boreholeID, err)
						currentPressure = 0
					}
					pressureReallocated, recommendation = ComputePressureReallocation(currentPressure, predictedDaysToLow)
				}

				prediction := models.BoreholePrediction{
					BoreholeID:               key.boreholeID,
					DecayRate:                decayRate,
					PredictedDaysToLow:       predictedDaysToLow,
					CurrentConcentration:     currentConcentration,
					PredictedConcentration7d: predictedConcentration7d,
					PressureReallocated:      pressureReallocated,
					Recommendation:           recommendation,
				}

				_, err := t.db.Pool.Exec(ctx,
					`INSERT INTO borehole_predictions (borehole_id, decay_rate, predicted_days_to_low, current_concentration, predicted_concentration_7d, pressure_reallocated, recommendation, created_at)
					VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())`,
					prediction.BoreholeID,
					prediction.DecayRate,
					prediction.PredictedDaysToLow,
					prediction.CurrentConcentration,
					prediction.PredictedConcentration7d,
					prediction.PressureReallocated,
					prediction.Recommendation,
				)
				if err != nil {
					log.Printf("store prediction for borehole %d: %v", key.boreholeID, err)
					continue
				}

				groupPredictions = append(groupPredictions, prediction)
			}

			if len(groupPredictions) > 0 {
				mu.Lock()
				allPredictions = append(allPredictions, groupPredictions...)
				if firstErr == nil {
					firstErr = nil
				}
				mu.Unlock()
			}

			_ = sid
		}(stationID, boreholeKeys)
	}

	wg.Wait()

	t.hub.Broadcast("borehole_prediction", allPredictions)
	return allPredictions, firstErr
}
