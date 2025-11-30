package experiment

import (
	"encoding/csv"
	"fmt"
	"game-theory/internal/simulation"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Configuration defines the experiment configuration
type Configuration struct {
	BaseParams simulation.Parameters

	// Parameter sweep ranges
	NetworkAdvantageValues   []float64
	InitialSelfishFractionValues []float64

	// Statistical parameters
	NumReplicates int // Number of runs per parameter combination

	// Output
	OutputDir string
}

// Result represents the aggregated result of multiple simulation runs
type Result struct {
	NetworkAdvantage       float64
	InitialSelfishFraction float64

	// Aggregated metrics (mean over replicates)
	MeanFinalFractionSelfish  float64
	MeanFinalDeltaPayoff      float64
	MeanFinalOrphanRate       float64
	MeanFinalInequality       float64
	MeanFinalEfficiency       float64

	// Fixation probability
	FixationProbability float64 // Fraction of runs where selfish > 0.8

	NumReplicates int
}

// RunExperiment executes a full parameter sweep experiment
func RunExperiment(config Configuration) ([]Result, error) {
	fmt.Printf("Starting experiment with %d parameter combinations and %d replicates each\n",
		len(config.NetworkAdvantageValues)*len(config.InitialSelfishFractionValues),
		config.NumReplicates)

	// Create output directory
	if err := os.MkdirAll(config.OutputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	results := make([]Result, 0)
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Iterate over parameter combinations
	for _, networkAdv := range config.NetworkAdvantageValues {
		for _, selfishFrac := range config.InitialSelfishFractionValues {
			wg.Add(1)

			go func(netAdv, selFrac float64) {
				defer wg.Done()

				result := runParameterCombination(config, netAdv, selFrac)

				mu.Lock()
				results = append(results, result)
				mu.Unlock()

				fmt.Printf("Completed: NetworkAdv=%.2f, InitialSelfish=%.2f, FinalSelfish=%.3f, Fixation=%.3f\n",
					netAdv, selFrac, result.MeanFinalFractionSelfish, result.FixationProbability)
			}(networkAdv, selfishFrac)
		}
	}

	wg.Wait()

	// Save aggregated results
	if err := saveAggregatedResults(config.OutputDir, results); err != nil {
		return nil, fmt.Errorf("failed to save aggregated results: %w", err)
	}

	fmt.Printf("Experiment completed. Results saved to %s\n", config.OutputDir)
	return results, nil
}

// runParameterCombination runs multiple replicates for a single parameter combination
func runParameterCombination(config Configuration, networkAdv, selfishFrac float64) Result {
	var finalFractionSelfish, finalDeltaPayoff, finalOrphanRate, finalInequality, finalEfficiency float64
	fixationCount := 0

	for rep := 0; rep < config.NumReplicates; rep++ {
		// Create parameters for this run
		params := config.BaseParams
		params.NetworkAdvantage = networkAdv
		params.InitialSelfishFraction = selfishFrac
		params.RandomSeed = time.Now().UnixNano() + int64(rep)

		// Create output filename for this replicate
		filename := fmt.Sprintf("sim_netadv_%.3f_initself_%.3f_rep_%d.csv",
			networkAdv, selfishFrac, rep)

		// Run simulation
		runner, err := simulation.NewRunner(params, config.OutputDir, filename)
		if err != nil {
			fmt.Printf("Error creating runner: %v\n", err)
			continue
		}

		if err := runner.Run(); err != nil {
			fmt.Printf("Error running simulation: %v\n", err)
			runner.Close()
			continue
		}

		// Get final metrics
		finalMetrics := runner.GetFinalMetrics()
		if finalMetrics != nil {
			finalFractionSelfish += finalMetrics.FractionSelfish
			finalDeltaPayoff += finalMetrics.DeltaPayoff
			finalOrphanRate += finalMetrics.OrphanRate
			finalInequality += finalMetrics.RewardInequality
			finalEfficiency += finalMetrics.SystemEfficiency

			// Check for fixation (selfish strategy dominates)
			if finalMetrics.FractionSelfish > 0.8 {
				fixationCount++
			}
		}

		runner.Close()
	}

	// Calculate means
	n := float64(config.NumReplicates)
	return Result{
		NetworkAdvantage:         networkAdv,
		InitialSelfishFraction:   selfishFrac,
		MeanFinalFractionSelfish: finalFractionSelfish / n,
		MeanFinalDeltaPayoff:     finalDeltaPayoff / n,
		MeanFinalOrphanRate:      finalOrphanRate / n,
		MeanFinalInequality:      finalInequality / n,
		MeanFinalEfficiency:      finalEfficiency / n,
		FixationProbability:      float64(fixationCount) / n,
		NumReplicates:            config.NumReplicates,
	}
}

// saveAggregatedResults saves the aggregated experimental results to CSV
func saveAggregatedResults(outputDir string, results []Result) error {
	filename := filepath.Join(outputDir, "aggregated_results.csv")
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"network_advantage",
		"initial_selfish_fraction",
		"mean_final_fraction_selfish",
		"mean_final_delta_payoff",
		"mean_final_orphan_rate",
		"mean_final_inequality",
		"mean_final_efficiency",
		"fixation_probability",
		"num_replicates",
	}
	if err := writer.Write(header); err != nil {
		return err
	}

	// Write data
	for _, result := range results {
		row := []string{
			fmt.Sprintf("%.6f", result.NetworkAdvantage),
			fmt.Sprintf("%.6f", result.InitialSelfishFraction),
			fmt.Sprintf("%.6f", result.MeanFinalFractionSelfish),
			fmt.Sprintf("%.6f", result.MeanFinalDeltaPayoff),
			fmt.Sprintf("%.6f", result.MeanFinalOrphanRate),
			fmt.Sprintf("%.6f", result.MeanFinalInequality),
			fmt.Sprintf("%.6f", result.MeanFinalEfficiency),
			fmt.Sprintf("%.6f", result.FixationProbability),
			fmt.Sprintf("%d", result.NumReplicates),
		}
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}

// DefaultConfiguration returns a default experiment configuration
func DefaultConfiguration() Configuration {
	return Configuration{
		BaseParams: simulation.DefaultParameters(),
		NetworkAdvantageValues: []float64{
			0.0, 0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 1.0,
		},
		InitialSelfishFractionValues: []float64{
			0.0, 0.1, 0.2, 0.3, 0.4, 0.5,
		},
		NumReplicates: 50,
		OutputDir:     "results/experiment_" + time.Now().Format("20060102_150405"),
	}
}
