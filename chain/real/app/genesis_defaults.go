package app

import (
	"encoding/json"
	"fmt"
	"strconv"

	gscemission "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/gscemission"
)

// applyGSCGenesisDefaults applies consensus-critical GSC defaults exactly once,
// while the chain is being initialized. Governance protobuf JSON encodes uint64
// fields (such as starting_proposal_id) as strings, so preserve the module JSON
// and update only the threshold field instead of decoding it with encoding/json
// into a Go uint64 struct.
func applyGSCGenesisDefaults(appState []byte) ([]byte, error) {
	var state map[string]json.RawMessage
	if err := json.Unmarshal(appState, &state); err != nil {
		return nil, fmt.Errorf("decode application genesis: %w", err)
	}

	govJSON, ok := state["gov"]
	if !ok {
		return nil, fmt.Errorf("application genesis is missing the gov module state")
	}

	var govState map[string]json.RawMessage
	if err := json.Unmarshal(govJSON, &govState); err != nil {
		return nil, fmt.Errorf("decode governance genesis: %w", err)
	}
	paramsJSON, ok := govState["params"]
	if !ok || string(paramsJSON) == "null" {
		return nil, fmt.Errorf("governance genesis is missing params")
	}

	var params map[string]json.RawMessage
	if err := json.Unmarshal(paramsJSON, &params); err != nil {
		return nil, fmt.Errorf("decode governance params: %w", err)
	}

	if err := validateGSCGenesisSupply(state); err != nil {
		return nil, err
	}

	// Require at least 67% YES voting power for ordinary governance proposals.
	thresholdJSON, _ := json.Marshal("0.67")
	params["threshold"] = thresholdJSON

	updatedParamsJSON, err := json.Marshal(params)
	if err != nil {
		return nil, fmt.Errorf("encode governance params: %w", err)
	}
	govState["params"] = updatedParamsJSON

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

// validateGSCGenesisSupply rejects a genesis state that starts above GSC's
// native-denomination supply ceiling. The bank module separately validates
// that its declared supply matches the sum of genesis account balances.
func validateGSCGenesisSupply(state map[string]json.RawMessage) error {
	bankJSON, ok := state["bank"]
	if !ok {
		return fmt.Errorf("application genesis is missing the bank module state")
	}

	var bankState struct {
		Supply *[]struct {
			Denom  string `json:"denom"`
			Amount string `json:"amount"`
		} `json:"supply"`
	}
	if err := json.Unmarshal(bankJSON, &bankState); err != nil {
		return fmt.Errorf("decode bank genesis: %w", err)
	}

	if bankState.Supply == nil {
		return fmt.Errorf("bank genesis is missing the supply field")
	}

	var nativeSupply uint64
	for _, coin := range *bankState.Supply {
		if coin.Denom != gscemission.BaseDenom {
			continue
		}
		amount, err := strconv.ParseUint(coin.Amount, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid GSC genesis supply amount %q: %w", coin.Amount, err)
		}
		if amount > gscemission.MaximumSupply-nativeSupply {
			return fmt.Errorf("GSC genesis native supply exceeds maximum of %d ugsc", gscemission.MaximumSupply)
		}
		nativeSupply += amount
	}
	return nil
}
