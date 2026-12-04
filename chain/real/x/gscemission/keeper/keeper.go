// Package keeper stores consensus-critical GSC emission state.
package keeper

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"

	"cosmossdk.io/collections"
	corestore "cosmossdk.io/core/store"

	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/gscemission"
)

var (
	ErrAlreadyInitialized = errors.New("GSC emission state is already initialized")
	ErrNotInitialized    = errors.New("GSC emission state is not initialized")
	ErrBlockAlreadyProcessed = errors.New("GSC emission block has already been processed")
	ErrUnexpectedBlockHeight = errors.New("GSC emission block height is not sequential")
	ErrInvalidState      = errors.New("invalid GSC emission state encoding")
)

const stateEncodingSize = 42

// State is consensus state. All fields are encoded into one collection item so
// emitted supply and the last processed height are committed in one store write.
type State struct {
	Params             gscemission.Params
	Emitted             uint64
	LastProcessedBlock  uint64
	HasProcessedBlock   bool
}

type Keeper struct {
	state collections.Item[[]byte]
}

func NewKeeper(storeService corestore.KVStoreService) (Keeper, error) {
	sb := collections.NewSchemaBuilder(storeService)
	k := Keeper{state: collections.NewItem(sb, collections.NewPrefix("gsc_emission_state"), "gsc_emission_state", collections.BytesValue)}
	if _, err := sb.Build(); err != nil {
		return Keeper{}, fmt.Errorf("build GSC emission store schema: %w", err)
	}
	return k, nil
}

// Init installs a fresh genesis schedule exactly once. It does not mint coins.
func (k Keeper) Init(ctx context.Context, params gscemission.Params) error {
	return k.InitState(ctx, State{Params: params})
}

// InitState restores the complete consensus state exactly once, including
// emitted rewards and the last processed height during state export/import.
func (k Keeper) InitState(ctx context.Context, state State) error {
	bz, err := encodeState(state)
	if err != nil {
		return err
	}
	exists, err := k.state.Has(ctx)
	if err != nil {
		return fmt.Errorf("check GSC emission initialization: %w", err)
	}
	if exists {
		return ErrAlreadyInitialized
	}
	return k.state.Set(ctx, bz)
}

func (k Keeper) GetState(ctx context.Context) (State, error) {
	bz, err := k.state.Get(ctx)
	if err != nil {
		if errors.Is(err, collections.ErrNotFound) {
			return State{}, ErrNotInitialized
		}
		return State{}, fmt.Errorf("read GSC emission state: %w", err)
	}
	return decodeState(bz)
}

// ProcessBlock calculates and records one block's reward in consensus state.
// Calling it twice for the same or an earlier height fails closed. This function
// records the amount atomically with the processed block height. The application
// module performs the corresponding mint and fee-collector transfer in the same
// block cache, so a failed block cannot commit only one side of the operation.
func (k Keeper) ProcessBlock(ctx context.Context, height uint64) (uint64, error) {
	state, err := k.GetState(ctx)
	if err != nil {
		return 0, err
	}
	if err := validateBlockHeight(state.HasProcessedBlock, state.LastProcessedBlock, height); err != nil {
		return 0, err
	}
	reward, err := state.Params.RewardForBlock(height-1, state.Emitted)
	if err != nil {
		return 0, err
	}
	if ^uint64(0)-state.Emitted < reward {
		return 0, ErrInvalidState
	}
	state.Emitted += reward
	state.LastProcessedBlock = height
	state.HasProcessedBlock = true
	bz, err := encodeState(state)
	if err != nil {
		return 0, err
	}
	if err := k.state.Set(ctx, bz); err != nil {
		return 0, fmt.Errorf("persist GSC emission state: %w", err)
	}
	return reward, nil
}

func encodeState(state State) ([]byte, error) {
	if state.Params.InitialReward == 0 || state.Params.HalvingInterval == 0 || state.Params.Reserve == 0 || state.Params.Reserve > gscemission.MaximumSupply {
		return nil, gscemission.ErrInvalidParams
	}
	if state.Emitted > state.Params.Reserve ||
		state.HasProcessedBlock != (state.LastProcessedBlock > 0) ||
		(!state.HasProcessedBlock && state.Emitted != 0) {
		return nil, ErrInvalidState
	}
	bz := make([]byte, stateEncodingSize)
	bz[0] = 1 // encoding version
	if state.HasProcessedBlock {
		bz[1] = 1
	}
	binary.BigEndian.PutUint64(bz[2:10], state.Params.InitialReward)
	binary.BigEndian.PutUint64(bz[10:18], state.Params.HalvingInterval)
	binary.BigEndian.PutUint64(bz[18:26], state.Params.Reserve)
	binary.BigEndian.PutUint64(bz[26:34], state.Emitted)
	binary.BigEndian.PutUint64(bz[34:42], state.LastProcessedBlock)
	return bz, nil
}

func decodeState(bz []byte) (State, error) {
	if len(bz) != stateEncodingSize || bz[0] != 1 || bz[1] > 1 {
		return State{}, ErrInvalidState
	}
	state := State{
		HasProcessedBlock: bz[1] == 1,
		Params: gscemission.Params{
			InitialReward: binary.BigEndian.Uint64(bz[2:10]),
			HalvingInterval: binary.BigEndian.Uint64(bz[10:18]),
			Reserve: binary.BigEndian.Uint64(bz[18:26]),
		},
		Emitted: binary.BigEndian.Uint64(bz[26:34]),
		LastProcessedBlock: binary.BigEndian.Uint64(bz[34:42]),
	}
	if _, err := encodeState(state); err != nil {
		return State{}, ErrInvalidState
	}
	return state, nil
}

func validateBlockHeight(hasProcessed bool, lastHeight, height uint64) error {
	if !hasProcessed {
		if height != 1 {
			return ErrUnexpectedBlockHeight
		}
		return nil
	}
	if height <= lastHeight {
		return ErrBlockAlreadyProcessed
	}
	if lastHeight == ^uint64(0) || height != lastHeight+1 {
		return ErrUnexpectedBlockHeight
	}
	return nil
}
