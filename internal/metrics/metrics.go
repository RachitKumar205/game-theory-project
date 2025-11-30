package metrics

import (
	"game-theory/internal/miner"
	"math"
	"sort"
)

// Snapshot represents a snapshot of metrics at a particular round
type Snapshot struct {
	Round                   int
	FractionSelfish         float64
	AvgRewardPerHashHonest  float64
	AvgRewardPerHashSelfish float64
	DeltaPayoff             float64
	OrphanRate              float64
	RewardInequality        float64 // Gini coefficient
	SystemEfficiency        float64
}

// CalculateMetrics computes all metrics for the current state
func CalculateMetrics(round int, miners []*miner.Miner, totalBlocksMined, orphanedBlocks, publicChainLength int) Snapshot {
	var honestMiners, selfishMiners []*miner.Miner
	for _, m := range miners {
		if m.IsHonest() {
			honestMiners = append(honestMiners, m)
		} else {
			selfishMiners = append(selfishMiners, m)
		}
	}

	// Calculate average reward per hash for each strategy
	avgRewardHonest := calculateAvgRewardPerHash(honestMiners)
	avgRewardSelfish := calculateAvgRewardPerHash(selfishMiners)

	// Delta payoff
	deltaPayoff := avgRewardSelfish - avgRewardHonest

	// Fraction selfish
	fractionSelfish := float64(len(selfishMiners)) / float64(len(miners))

	// Orphan rate
	var orphanRate float64
	if totalBlocksMined > 0 {
		orphanRate = float64(orphanedBlocks) / float64(totalBlocksMined)
	}

	// System efficiency (accepted blocks / total mined)
	var systemEfficiency float64
	if totalBlocksMined > 0 {
		systemEfficiency = float64(publicChainLength) / float64(totalBlocksMined)
	}

	// Reward inequality (Gini coefficient)
	rewardInequality := calculateGiniCoefficient(miners)

	return Snapshot{
		Round:                   round,
		FractionSelfish:         fractionSelfish,
		AvgRewardPerHashHonest:  avgRewardHonest,
		AvgRewardPerHashSelfish: avgRewardSelfish,
		DeltaPayoff:             deltaPayoff,
		OrphanRate:              orphanRate,
		RewardInequality:        rewardInequality,
		SystemEfficiency:        systemEfficiency,
	}
}

// calculateAvgRewardPerHash calculates the average reward per hash for a group of miners
func calculateAvgRewardPerHash(miners []*miner.Miner) float64 {
	if len(miners) == 0 {
		return 0
	}

	totalReward := 0.0
	totalHashPower := 0.0

	for _, m := range miners {
		totalReward += m.Rewards
		totalHashPower += m.HashPower
	}

	if totalHashPower == 0 {
		return 0
	}

	return totalReward / totalHashPower
}

// calculateGiniCoefficient calculates the Gini coefficient of reward distribution
// Returns a value between 0 (perfect equality) and 1 (maximum inequality)
func calculateGiniCoefficient(miners []*miner.Miner) float64 {
	if len(miners) == 0 {
		return 0
	}

	// Extract rewards
	rewards := make([]float64, len(miners))
	for i, m := range miners {
		rewards[i] = m.Rewards
	}

	// Sort rewards
	sort.Float64s(rewards)

	n := float64(len(rewards))
	sumOfAbsoluteDifferences := 0.0
	mean := 0.0

	for _, r := range rewards {
		mean += r
	}
	mean /= n

	if mean == 0 {
		return 0 // No rewards distributed yet
	}

	// Calculate sum of absolute differences
	for i := 0; i < len(rewards); i++ {
		for j := 0; j < len(rewards); j++ {
			sumOfAbsoluteDifferences += math.Abs(rewards[i] - rewards[j])
		}
	}

	// Gini coefficient formula
	gini := sumOfAbsoluteDifferences / (2 * n * n * mean)

	return gini
}
