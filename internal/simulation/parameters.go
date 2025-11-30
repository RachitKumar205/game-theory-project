package simulation

// Parameters defines all configurable simulation parameters
type Parameters struct {
	// Population parameters
	NumMiners              int
	InitialSelfishFraction float64

	// Simulation parameters
	NumRounds           int
	MeasurementInterval int

	// Game mechanics
	BlockReward        float64
	NetworkAdvantage   float64 // Probability selfish miner wins fork
	MutationProbability float64 // Probability of strategy imitation

	// Hash power distribution
	EqualHashPower bool // If true, all miners have equal hash power
	HashPowerMean  float64
	HashPowerStdDev float64

	// Random seed for reproducibility
	RandomSeed int64
}

// DefaultParameters returns a set of default parameters for the simulation
func DefaultParameters() Parameters {
	return Parameters{
		NumMiners:              100,
		InitialSelfishFraction: 0.2,
		NumRounds:              5000,
		MeasurementInterval:    50,
		BlockReward:            1.0,
		NetworkAdvantage:       0.5,
		MutationProbability:    0.05,
		EqualHashPower:         true,
		HashPowerMean:          1.0,
		HashPowerStdDev:        0.1,
		RandomSeed:             0,
	}
}
