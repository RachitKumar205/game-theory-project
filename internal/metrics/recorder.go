package metrics

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
)

// Recorder handles recording metrics to CSV files
type Recorder struct {
	outputPath string
	snapshots  []Snapshot
	file       *os.File
	writer     *csv.Writer
}

// NewRecorder creates a new metrics recorder
func NewRecorder(outputDir, filename string) (*Recorder, error) {
	// Ensure output directory exists
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	outputPath := filepath.Join(outputDir, filename)
	file, err := os.Create(outputPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create output file: %w", err)
	}

	writer := csv.NewWriter(file)

	// Write header
	header := []string{
		"round",
		"fraction_selfish",
		"avg_reward_per_hash_honest",
		"avg_reward_per_hash_selfish",
		"delta_payoff",
		"orphan_rate",
		"reward_inequality",
		"system_efficiency",
	}
	if err := writer.Write(header); err != nil {
		file.Close()
		return nil, fmt.Errorf("failed to write CSV header: %w", err)
	}

	return &Recorder{
		outputPath: outputPath,
		snapshots:  make([]Snapshot, 0),
		file:       file,
		writer:     writer,
	}, nil
}

// Record adds a snapshot and writes it to the CSV file
func (r *Recorder) Record(snapshot Snapshot) error {
	r.snapshots = append(r.snapshots, snapshot)

	// Write to CSV
	row := []string{
		fmt.Sprintf("%d", snapshot.Round),
		fmt.Sprintf("%.6f", snapshot.FractionSelfish),
		fmt.Sprintf("%.6f", snapshot.AvgRewardPerHashHonest),
		fmt.Sprintf("%.6f", snapshot.AvgRewardPerHashSelfish),
		fmt.Sprintf("%.6f", snapshot.DeltaPayoff),
		fmt.Sprintf("%.6f", snapshot.OrphanRate),
		fmt.Sprintf("%.6f", snapshot.RewardInequality),
		fmt.Sprintf("%.6f", snapshot.SystemEfficiency),
	}

	if err := r.writer.Write(row); err != nil {
		return fmt.Errorf("failed to write CSV row: %w", err)
	}

	// Flush to ensure data is written
	r.writer.Flush()

	return r.writer.Error()
}

// Close closes the recorder and flushes any remaining data
func (r *Recorder) Close() error {
	r.writer.Flush()
	if err := r.writer.Error(); err != nil {
		r.file.Close()
		return err
	}
	return r.file.Close()
}

// GetSnapshots returns all recorded snapshots
func (r *Recorder) GetSnapshots() []Snapshot {
	return r.snapshots
}

// GetFinalSnapshot returns the last recorded snapshot
func (r *Recorder) GetFinalSnapshot() *Snapshot {
	if len(r.snapshots) == 0 {
		return nil
	}
	return &r.snapshots[len(r.snapshots)-1]
}
