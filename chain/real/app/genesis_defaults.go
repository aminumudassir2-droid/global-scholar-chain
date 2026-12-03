package app

import (
	"encoding/json"
	"fmt"

	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
)

// applyGSCGenesisDefaults applies consensus-critical GSC defaults exactly once,
// while the chain is being initialized. Runtime governance changes are not
// overwritten on subsequent process restarts.
func applyGSCGenesisDefaults(appState []byte) ([]byte, error) {
	var state map[string]json.RawMessage
	if err := json.Unmarshal(appState, &state); err != nil {
		return nil, fmt.Errorf("decode application genesis: %w", err)
	}

	govJSON, ok := state["gov"]
	if !ok {
		return nil, fmt.Errorf("application genesis is missing the gov module state")
	}

	var govState govv1.GenesisState
	if err := json.Unmarshal(govJSON, &govState); err != nil {
		return nil, fmt.Errorf("decode governance genesis: %w", err)
	}
	if govState.Params == nil {
		return nil, fmt.Errorf("governance genesis is missing params")
	}

	// Require at least 67% YES voting power for ordinary governance proposals.
	govState.Params.Threshold = "0.67"

	updatedGovJSON, err := json.Marshal(govState)
	if err != nil {
		return nil, fmt.Errorf("encode governance genesis: %w", err)
	}
	state["gov"] = updatedGovJSON

	updatedState, err := json.Marshal(state)
	if err != nil {
		return nil, fmt.Errorf("encode application genesis: %w", err)
	}
	return updatedState, nil
}
