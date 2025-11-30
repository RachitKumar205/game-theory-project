package main

import (
	"fmt"
	"game-theory/internal/experiment"
	"game-theory/internal/simulation"
	"log"
)

// Execution mode: set to "single" for a single run, or "experiment" for parameter sweep
const MODE = "experiment"

// ===== Single Run Configuration =====
const (
	SINGLE_NUM_MINERS           = 100
	SINGLE_NUM_ROUNDS           = 5000
	SINGLE_SELFISH_FRACTION     = 0.2
	SINGLE_NETWORK_ADVANTAGE    = 0.5
	SINGLE_MUTATION_PROBABILITY = 0.05
	SINGLE_MEASUREMENT_INTERVAL = 50
	SINGLE_RANDOM_SEED          = 0 // 0 for random seed based on time
	SINGLE_OUTPUT_FILE          = "results/simulation.csv"
)

// ===== Experiment Configuration =====
const (
	EXP_NUM_REPLICATES = 50
	EXP_OUTPUT_DIR     = "" // Empty for auto-generated timestamped directory
)

func main() {
	switch MODE {
	case "single":
		runSingle()
	case "experiment":
		runExperiment()
	default:
		fmt.Printf("Unknown MODE: %s. Use 'single' or 'experiment'\n", MODE)
		return
	}
}

func runSingle() {
	fmt.Println("=== Blockchain Mining Simulation - Single Run ===")
	fmt.Printf("Parameters:\n")
	fmt.Printf("  Miners: %d\n", SINGLE_NUM_MINERS)
	fmt.Printf("  Rounds: %d\n", SINGLE_NUM_ROUNDS)
	fmt.Printf("  Initial selfish fraction: %.2f\n", SINGLE_SELFISH_FRACTION)
	fmt.Printf("  Network advantage: %.2f\n", SINGLE_NETWORK_ADVANTAGE)
	fmt.Printf("  Mutation probability: %.2f\n", SINGLE_MUTATION_PROBABILITY)
	fmt.Printf("  Measurement interval: %d\n", SINGLE_MEASUREMENT_INTERVAL)
	fmt.Printf("  Random seed: %d\n", SINGLE_RANDOM_SEED)
	fmt.Println()

	params := simulation.Parameters{
		NumMiners:              SINGLE_NUM_MINERS,
		InitialSelfishFraction: SINGLE_SELFISH_FRACTION,
		NumRounds:              SINGLE_NUM_ROUNDS,
		MeasurementInterval:    SINGLE_MEASUREMENT_INTERVAL,
		BlockReward:            1.0,
		NetworkAdvantage:       SINGLE_NETWORK_ADVANTAGE,
		MutationProbability:    SINGLE_MUTATION_PROBABILITY,
		EqualHashPower:         true,
		HashPowerMean:          1.0,
		HashPowerStdDev:        0.1,
		RandomSeed:             SINGLE_RANDOM_SEED,
	}

	runner, err := simulation.NewRunner(params, "results", SINGLE_OUTPUT_FILE)
	if err != nil {
		log.Fatalf("Failed to create simulation runner: %v", err)
	}

	fmt.Println("Running simulation...")
	if err := runner.Run(); err != nil {
		runner.Close()
		log.Fatalf("Simulation failed: %v", err)
	}

	if err := runner.Close(); err != nil {
		log.Fatalf("Failed to close runner: %v", err)
	}

	finalMetrics := runner.GetFinalMetrics()
	if finalMetrics != nil {
		fmt.Println("\n=== Final Results ===")
		fmt.Printf("Round: %d\n", finalMetrics.Round)
		fmt.Printf("Fraction selfish: %.3f\n", finalMetrics.FractionSelfish)
		fmt.Printf("Avg reward/hash (honest): %.6f\n", finalMetrics.AvgRewardPerHashHonest)
		fmt.Printf("Avg reward/hash (selfish): %.6f\n", finalMetrics.AvgRewardPerHashSelfish)
		fmt.Printf("Delta payoff: %.6f\n", finalMetrics.DeltaPayoff)
		fmt.Printf("Orphan rate: %.3f\n", finalMetrics.OrphanRate)
		fmt.Printf("Reward inequality (Gini): %.3f\n", finalMetrics.RewardInequality)
		fmt.Printf("System efficiency: %.3f\n", finalMetrics.SystemEfficiency)
	}

	fmt.Printf("\nResults saved to: %s\n", SINGLE_OUTPUT_FILE)
}

func runExperiment() {
	fmt.Println("=== Blockchain Mining Simulation - Parameter Sweep Experiment ===")

	config := experiment.DefaultConfiguration()
	config.NumReplicates = EXP_NUM_REPLICATES

	if EXP_OUTPUT_DIR != "" {
		config.OutputDir = EXP_OUTPUT_DIR
	}

	fmt.Printf("Configuration:\n")
	fmt.Printf("  Base parameters: %d miners, %d rounds\n",
		config.BaseParams.NumMiners, config.BaseParams.NumRounds)
	fmt.Printf("  Network advantage values: %v\n", config.NetworkAdvantageValues)
	fmt.Printf("  Initial selfish fraction values: %v\n", config.InitialSelfishFractionValues)
	fmt.Printf("  Replicates per combination: %d\n", config.NumReplicates)
	fmt.Printf("  Total simulations: %d\n",
		len(config.NetworkAdvantageValues)*len(config.InitialSelfishFractionValues)*config.NumReplicates)
	fmt.Printf("  Output directory: %s\n", config.OutputDir)
	fmt.Println()

	results, err := experiment.RunExperiment(config)
	if err != nil {
		log.Fatalf("Experiment failed: %v", err)
	}

	fmt.Printf("\n=== Experiment Complete ===\n")
	fmt.Printf("Total parameter combinations tested: %d\n", len(results))
	fmt.Printf("Results saved to: %s/aggregated_results.csv\n", config.OutputDir)
}
