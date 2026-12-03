package app

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestApplyGSCGenesisDefaultsSetsGovernanceThresholdAndPreservesUint64Strings(t *testing.T) {
	appJSON := []byte(`{"auth":{},"gov":{"starting_proposal_id":"1","params":{"threshold":"0.5","min_deposit":[{"denom":"stake","amount":"1"}]}}}`)

	updated, err := applyGSCGenesisDefaults(appJSON)
	require.NoError(t, err)

	var state map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(updated, &state))

	var govState map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(state["gov"], &govState))
	require.JSONEq(t, `"1"`, string(govState["starting_proposal_id"]))

	var params map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(govState["params"], &params))
	require.JSONEq(t, `"0.67"`, string(params["threshold"]))
	require.JSONEq(t, `[{"denom":"stake","amount":"1"}]`, string(params["min_deposit"]))
}

func TestApplyGSCGenesisDefaultsRejectsMissingGovernanceState(t *testing.T) {
	_, err := applyGSCGenesisDefaults([]byte(`{"auth":{}}`))
	require.ErrorContains(t, err, "missing the gov module state")
}

func TestApplyGSCGenesisDefaultsRejectsMissingGovernanceParams(t *testing.T) {
	appJSON := []byte(`{"gov":{"starting_proposal_id":"1"}}`)
	_, err := applyGSCGenesisDefaults(appJSON)
	require.ErrorContains(t, err, "missing params")
}
