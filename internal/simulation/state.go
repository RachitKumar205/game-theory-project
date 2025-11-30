package simulation

import (
	"game-theory/internal/miner"
	"math/rand"
)

// State represents the current state of the simulation
type State struct {
	Miners     []*miner.Miner
	Round      int
	Parameters Parameters
	RNG        *rand.Rand

	// Chain state
	PublicChainLength   int
	TotalBlocksMined    int
	OrphanedBlocks      int

	// Network state
	SelfshminerWithPrivateChain *miner.Miner // Tracks which selfish miner has a private chain advantage
}

// NewState creates a new simulation state with initialized miners
func NewState(params Parameters) *State {
	rng := rand.New(rand.NewSource(params.RandomSeed))

	miners := make([]*miner.Miner, params.NumMiners)
	numSelfish := int(float64(params.NumMiners) * params.InitialSelfishFraction)

	for i := 0; i < params.NumMiners; i++ {
		var strategy miner.Strategy
		if i < numSelfish {
			strategy = miner.StrategySelfsh
		} else {
			strategy = miner.StrategyHonest
		}

		var hashPower float64
		if params.EqualHashPower {
			hashPower = 1.0
		} else {
			// Sample from normal distribution
			hashPower = rng.NormFloat64()*params.HashPowerStdDev + params.HashPowerMean
			if hashPower < 0.1 {
				hashPower = 0.1 // Minimum hash power
			}
		}

		miners[i] = miner.NewMiner(i, strategy, hashPower)
	}

	return &State{
		Miners:              miners,
		Round:               0,
		Parameters:          params,
		RNG:                 rng,
		PublicChainLength:   0,
		TotalBlocksMined:    0,
		OrphanedBlocks:      0,
		SelfshminerWithPrivateChain: nil,
	}
}

// TotalHashPower returns the sum of all miners' hash power
func (s *State) TotalHashPower() float64 {
	total := 0.0
	for _, m := range s.Miners {
		total += m.HashPower
	}
	return total
}

// CountSelfishMiners returns the number of selfish miners
func (s *State) CountSelfishMiners() int {
	count := 0
	for _, m := range s.Miners {
		if m.IsSelfsh() {
			count++
		}
	}
	return count
}

// FractionSelfish returns the fraction of selfish miners
func (s *State) FractionSelfish() float64 {
	return float64(s.CountSelfishMiners()) / float64(len(s.Miners))
}

// OrphanRate returns the fraction of orphaned blocks
func (s *State) OrphanRate() float64 {
	if s.TotalBlocksMined == 0 {
		return 0
	}
	return float64(s.OrphanedBlocks) / float64(s.TotalBlocksMined)
}
