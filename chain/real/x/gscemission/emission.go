// Package gscemission contains deterministic fixed-supply reward arithmetic.
// It is deliberately not wired into the application until the chain's emission
// parameters and state-transition design are approved and integration-tested.
package gscemission

import "errors"

var (
	ErrInvalidParams = errors.New("invalid GSC emission parameters")
	ErrReserveExceeded = errors.New("emitted rewards exceed the configured reserve")
)

// Params are denominated in the chain's smallest unit (ugsc).
type Params struct {
	InitialReward  uint64
	HalvingInterval uint64
	Reserve        uint64
}

// RewardForBlock returns the scheduled reward for a zero-based block height,
// capped by the unissued reserve. The caller must pass the consensus-stored
// cumulative amount already emitted; callers must update that amount atomically
// with minting in the same block.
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
