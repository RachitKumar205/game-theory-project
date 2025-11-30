# Blockchain Mining Game Theory Simulation

A simulation-based study of cooperation and defection in blockchain mining using evolutionary game theory to identify when honest mining or selfish mining becomes an Evolutionarily Stable Strategy (ESS).

## Overview

This project models a population of miners who must decide between two strategies:
- **Honest mining**: Immediately publish blocks (cooperation)
- **Selfish mining**: Withhold blocks to gain competitive advantage (defection)

The simulation tracks how these strategies evolve over time based on relative payoffs, mapping conditions where each strategy dominates.

## Project Structure

```
game-theory/
├── cmd/
│   └── simulation/
│       └── main.go              # Entry point with configuration constants
├── internal/
│   ├── miner/
│   │   └── miner.go            # Miner agent definition
│   ├── simulation/
│   │   ├── parameters.go       # Simulation parameters
│   │   ├── state.go           # Simulation state management
│   │   ├── mechanics.go       # Core mining and evolution mechanics
│   │   └── runner.go          # Simulation execution engine
│   ├── metrics/
│   │   ├── metrics.go         # Metrics calculation
│   │   └── recorder.go        # CSV recording
│   └── experiment/
│       └── experiment.go      # Parameter sweep infrastructure
├── scripts/
│   ├── analyze_results.py     # Visualization and analysis
│   └── requirements.txt       # Python dependencies
├── results/                    # Output directory (created at runtime)
├── go.mod
└── README.md
```

## Installation

### Prerequisites

- Go 1.21 or higher
- Python 3.8+ (for visualization)

### Setup

1. Clone the repository:
```bash
cd game-theory
```

2. Build the simulation:
```bash
go build ./cmd/simulation
```

3. Install Python dependencies (for visualization):
```bash
pip install -r scripts/requirements.txt
```

## Configuration

All parameters are configured as constants in `cmd/simulation/main.go`:

### Execution Mode
```go
const MODE = "experiment"  // "single" or "experiment"
```

### Single Run Parameters
```go
const (
    SINGLE_NUM_MINERS           = 100    // Number of miners
    SINGLE_NUM_ROUNDS           = 5000   // Simulation rounds
    SINGLE_SELFISH_FRACTION     = 0.2    // Initial fraction selfish
    SINGLE_NETWORK_ADVANTAGE    = 0.5    // Selfish miner advantage (0-1)
    SINGLE_MUTATION_PROBABILITY = 0.05   // Strategy imitation rate
    SINGLE_MEASUREMENT_INTERVAL = 50     // Rounds between recordings
    SINGLE_RANDOM_SEED          = 0      // 0 for random
    SINGLE_OUTPUT_FILE          = "results/simulation.csv"
)
```

### Experiment Parameters
```go
const (
    EXP_NUM_REPLICATES = 50    // Runs per parameter combination
    EXP_OUTPUT_DIR     = ""    // Empty for auto-generated
)
```
