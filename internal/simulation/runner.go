package simulation

import (
	"fmt"
	"game-theory/internal/metrics"
)

// Runner executes a complete simulation
type Runner struct {
	state    *State
	recorder *metrics.Recorder
}

// NewRunner creates a new simulation runner
func NewRunner(params Parameters, outputDir, filename string) (*Runner, error) {
	state := NewState(params)

	recorder, err := metrics.NewRecorder(outputDir, filename)
	if err != nil {
		return nil, fmt.Errorf("failed to create metrics recorder: %w", err)
	}

	return &Runner{
		state:    state,
		recorder: recorder,
	}, nil
}

// Run executes the complete simulation
func (r *Runner) Run() error {
	params := r.state.Parameters

	// Record initial metrics
	snapshot := metrics.CalculateMetrics(
		0,
		r.state.Miners,
		r.state.TotalBlocksMined,
		r.state.OrphanedBlocks,
		r.state.PublicChainLength,
	)
	if err := r.recorder.Record(snapshot); err != nil {
		return fmt.Errorf("failed to record initial metrics: %w", err)
	}

	// Main simulation loop
	for round := 1; round <= params.NumRounds; round++ {
		// Execute one mining round
		r.state.ExecuteMiningRound()

		// Perform evolutionary update at measurement intervals
		if round%params.MeasurementInterval == 0 {
			r.state.ExecuteEvolutionaryUpdate()

			// Calculate and record metrics
			snapshot := metrics.CalculateMetrics(
				round,
				r.state.Miners,
				r.state.TotalBlocksMined,
				r.state.OrphanedBlocks,
				r.state.PublicChainLength,
			)
			if err := r.recorder.Record(snapshot); err != nil {
				return fmt.Errorf("failed to record metrics at round %d: %w", round, err)
			}
		}
	}

	return nil
}

// Close closes the runner and flushes all data
func (r *Runner) Close() error {
	return r.recorder.Close()
}

// GetFinalMetrics returns the final metrics snapshot
func (r *Runner) GetFinalMetrics() *metrics.Snapshot {
	return r.recorder.GetFinalSnapshot()
}

// GetState returns the current simulation state
func (r *Runner) GetState() *State {
	return r.state
}
