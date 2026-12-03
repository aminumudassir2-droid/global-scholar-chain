package app

import (
	"encoding/json"
	"testing"

	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	"github.com/stretchr/testify/require"
)

func TestApplyGSCGenesisDefaultsSetsGovernanceThreshold(t *testing.T) {
	govState := govv1.DefaultGenesisState()
	govJSON, err := json.Marshal(govState)
	require.NoError(t, err)

	appJSON, err := json.Marshal(map[string]json.RawMessage{
		"auth": json.RawMessage(`{}`),
		"gov":  govJSON,
	})
	require.NoError(t, err)

	updated, err := applyGSCGenesisDefaults(appJSON)
	require.NoError(t, err)

	var state map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(updated, &state))

	var updatedGov govv1.GenesisState
	require.NoError(t, json.Unmarshal(state["gov"], &updatedGov))
	require.Equal(t, "0.67", updatedGov.Params.Threshold)
}

func TestApplyGSCGenesisDefaultsRejectsMissingGovernanceState(t *testing.T) {
	_, err := applyGSCGenesisDefaults([]byte(`{"auth":{}}`))
	require.ErrorContains(t, err, "missing the gov module state")
}

func TestApplyGSCGenesisDefaultsRejectsMissingGovernanceParams(t *testing.T) {
	// Protobuf JSON encodes uint64 fields as JSON numbers, not strings.
	appJSON := []byte(`{"gov":{"starting_proposal_id":1}}`)
	_, err := applyGSCGenesisDefaults(appJSON)
	require.ErrorContains(t, err, "missing params")
}
