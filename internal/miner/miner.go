package miner

// Strategy represents the mining strategy
type Strategy string

const (
	StrategyHonest  Strategy = "honest"
	StrategySelfsh Strategy = "selfish"
)

// Miner represents an individual miner agent
type Miner struct {
	ID           int
	Strategy     Strategy
	HashPower    float64
	Rewards      float64
	BlocksMined  int
	PrivateChain int // Number of blocks in private chain (for selfish miners)
}

// NewMiner creates a new miner with the given parameters
func NewMiner(id int, strategy Strategy, hashPower float64) *Miner {
	return &Miner{
		ID:           id,
		Strategy:     strategy,
		HashPower:    hashPower,
		Rewards:      0,
		BlocksMined:  0,
		PrivateChain: 0,
	}
}

// RewardPerHash calculates the average reward per unit of hash power
func (m *Miner) RewardPerHash() float64 {
	if m.HashPower == 0 {
		return 0
	}
	return m.Rewards / m.HashPower
}

// IsSelfsh returns true if the miner is using selfish strategy
func (m *Miner) IsSelfsh() bool {
	return m.Strategy == StrategySelfsh
}

// IsHonest returns true if the miner is using honest strategy
func (m *Miner) IsHonest() bool {
	return m.Strategy == StrategyHonest
}

// AddReward adds a reward to the miner's total
func (m *Miner) AddReward(amount float64) {
	m.Rewards += amount
}

// IncrementBlocksMined increments the count of blocks mined
func (m *Miner) IncrementBlocksMined() {
	m.BlocksMined++
}

// AddPrivateBlock adds a block to the miner's private chain
func (m *Miner) AddPrivateBlock() {
	m.PrivateChain++
}

// ResetPrivateChain resets the private chain counter
func (m *Miner) ResetPrivateChain() {
	m.PrivateChain = 0
}

// SwitchStrategy changes the miner's strategy
func (m *Miner) SwitchStrategy(newStrategy Strategy) {
	m.Strategy = newStrategy
	// Reset private chain when switching strategies
	m.PrivateChain = 0
}
