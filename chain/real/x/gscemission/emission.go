// Package gscemission contains deterministic fixed-supply reward arithmetic.
// The approved parameters below are for testnet configuration only. The GSC
// emission module uses this arithmetic in the application BeginBlock lifecycle.
package gscemission

import "errors"

const (
	// UgscPerGSC is the number of base-denomination units in one GSC.
	UgscPerGSC uint64 = 100_000_000

	// BaseDenom is the chain's canonical smallest denomination.
	BaseDenom = "ugsc"

	// MaximumSupply is the hard protocol supply ceiling in ugsc.
	MaximumSupply uint64 = 21_000_000 * UgscPerGSC

	// TestnetInitialReward is 0.2625 GSC per block, expressed in ugsc.
	TestnetInitialReward uint64 = 26_250_000

	// TestnetHalvingInterval schedules a reward halving every 20 million blocks.
	TestnetHalvingInterval uint64 = 20_000_000

	// ValidatorRewardReserve is 50% of the 21 million GSC maximum supply.
	ValidatorRewardReserve uint64 = 10_500_000 * UgscPerGSC
)

var (
	ErrInvalidParams   = errors.New("invalid GSC emission parameters")
	ErrReserveExceeded = errors.New("emitted rewards exceed the configured reserve")
)

// Params are denominated in the chain's smallest unit (ugsc).
type Params struct {
	InitialReward   uint64
	HalvingInterval uint64
	Reserve         uint64
}

// ApprovedTestnetParams returns the community-approved initial testnet schedule.
// These values must not be treated as a mainnet genesis configuration until a
// separate mainnet launch review and genesis approval have been completed.
func ApprovedTestnetParams() Params {
	return Params{
		InitialReward:   TestnetInitialReward,
		HalvingInterval: TestnetHalvingInterval,
		Reserve:         ValidatorRewardReserve,
	}
}

// RewardForBlock returns the scheduled reward for a zero-based block height,
// capped by the unissued reserve. The caller must pass the consensus-stored
// cumulative amount already emitted; callers must update that amount atomically
// with minting in the same block. This helper alone does not enforce that rule.
func (p Params) RewardForBlock(block, emitted uint64) (uint64, error) {
	if p.InitialReward == 0 || p.HalvingInterval == 0 || p.Reserve == 0 {
		return 0, ErrInvalidParams
	}
	if emitted > p.Reserve {
		return 0, ErrReserveExceeded
	}
	if emitted == p.Reserve {
		return 0, nil
	}

	era := block / p.HalvingInterval
	if era >= 64 {
		return 0, nil
	}
	reward := p.InitialReward >> era
	remaining := p.Reserve - emitted
	if reward > remaining {
		reward = remaining
	}
	return reward, nil
}
