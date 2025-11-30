package simulation

import (
	"game-theory/internal/miner"
)

// SelectMinerWeighted selects a miner weighted by hash power
func (s *State) SelectMinerWeighted() *miner.Miner {
	totalHashPower := s.TotalHashPower()
	r := s.RNG.Float64() * totalHashPower

	cumulative := 0.0
	for _, m := range s.Miners {
		cumulative += m.HashPower
		if r <= cumulative {
			return m
		}
	}

	// Fallback (should never reach here)
	return s.Miners[len(s.Miners)-1]
}

// ProcessHonestMining handles the mining event when an honest miner finds a block
func (s *State) ProcessHonestMining(m *miner.Miner) {
	// Honest miner publishes immediately
	m.IncrementBlocksMined()
	m.AddReward(s.Parameters.BlockReward)
	s.PublicChainLength++
	s.TotalBlocksMined++

	// Reset all selfish miners' private chains when honest block is published
	for _, miner := range s.Miners {
		if miner.IsSelfsh() && miner.PrivateChain > 0 {
			// All blocks in private chains become orphaned
			s.OrphanedBlocks += miner.PrivateChain
			miner.ResetPrivateChain()
		}
	}

	s.SelfshminerWithPrivateChain = nil
}

// ProcessSelfishMining handles the mining event when a selfish miner finds a block
func (s *State) ProcessSelfishMining(m *miner.Miner) {
	m.IncrementBlocksMined()
	m.AddPrivateBlock()
	s.TotalBlocksMined++

	// Track the selfish miner with private chain
	s.SelfshminerWithPrivateChain = m

	// Check if selfish miner should release their private chain
	shouldRelease := s.ShouldReleasePrivateChain(m)

	if shouldRelease {
		s.ReleasePrivateChain(m)
	}
}

// ShouldReleasePrivateChain determines if a selfish miner should release their private chain
func (s *State) ShouldReleasePrivateChain(m *miner.Miner) bool {
	// Release strategies:
	// 1. If private chain is 2+ blocks ahead, always release
	if m.PrivateChain >= 2 {
		return true
	}

	// 2. If private chain is 1 block ahead, release with network advantage probability
	if m.PrivateChain == 1 {
		return s.RNG.Float64() < s.Parameters.NetworkAdvantage
	}

	return false
}

// ReleasePrivateChain releases a selfish miner's private chain
func (s *State) ReleasePrivateChain(m *miner.Miner) {
	privateChainLen := m.PrivateChain

	// Selfish miner wins the fork and gets rewards for all private blocks
	for i := 0; i < privateChainLen; i++ {
		m.AddReward(s.Parameters.BlockReward)
	}

	// The public chain blocks that were mined during this time become orphaned
	// This is a simplified model - we assume the private chain replaces the public chain
	blocksToOrphan := privateChainLen
	if blocksToOrphan > 0 {
		s.OrphanedBlocks += blocksToOrphan - 1 // One block extends the chain
	}

	s.PublicChainLength += privateChainLen
	m.ResetPrivateChain()
	s.SelfshminerWithPrivateChain = nil
}

// ExecuteMiningRound executes one round of mining
func (s *State) ExecuteMiningRound() {
	// Select a miner weighted by hash power
	selectedMiner := s.SelectMinerWeighted()

	// Process mining based on strategy
	if selectedMiner.IsHonest() {
		s.ProcessHonestMining(selectedMiner)
	} else {
		s.ProcessSelfishMining(selectedMiner)
	}

	s.Round++
}

// ExecuteEvolutionaryUpdate performs evolutionary update (strategy imitation)
func (s *State) ExecuteEvolutionaryUpdate() {
	// Each miner compares payoff with a random peer and may imitate
	for _, m := range s.Miners {
		// Select a random peer
		peerIdx := s.RNG.Intn(len(s.Miners))
		peer := s.Miners[peerIdx]

		if peer.ID == m.ID {
			continue // Skip self
		}

		// Compare payoff per hash
		myPayoff := m.RewardPerHash()
		peerPayoff := peer.RewardPerHash()

		// If peer is doing better, consider imitating with mutation probability
		if peerPayoff > myPayoff && s.RNG.Float64() < s.Parameters.MutationProbability {
			m.SwitchStrategy(peer.Strategy)
		}
	}
}
