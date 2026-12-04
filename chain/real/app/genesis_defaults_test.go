package app

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestApplyGSCGenesisDefaultsSetsGovernanceThresholdAndPreservesUint64Strings(t *testing.T) {
	appJSON := []byte(`{"auth":{},"bank":{"supply":[]},"gov":{"starting_proposal_id":"1","params":{"threshold":"0.5","min_deposit":[{"denom":"stake","amount":"1"}]}}}`)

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
	appJSON := []byte(`{"bank":{"supply":[]},"gov":{"starting_proposal_id":"1"}}`)
	_, err := applyGSCGenesisDefaults(appJSON)
	require.ErrorContains(t, err, "missing params")
}

func TestApplyGSCGenesisDefaultsRejectsNativeSupplyAboveMaximum(t *testing.T) {
	appJSON := []byte(`{"bank":{"supply":[{"denom":"ugsc","amount":"2100000000000001"}]},"gov":{"params":{}}}`)
	_, err := applyGSCGenesisDefaults(appJSON)
	require.ErrorContains(t, err, "GSC genesis native supply exceeds maximum")
}

func TestApplyGSCGenesisDefaultsAcceptsNativeSupplyAtMaximum(t *testing.T) {
	appJSON := []byte(`{"bank":{"supply":[{"denom":"ugsc","amount":"2100000000000000"}]},"gov":{"params":{}}}`)
	_, err := applyGSCGenesisDefaults(appJSON)
	require.NoError(t, err)
}

func TestApplyGSCGenesisDefaultsRejectsInvalidNativeSupplyAmount(t *testing.T) {
	appJSON := []byte(`{"bank":{"supply":[{"denom":"ugsc","amount":"not-a-number"}]},"gov":{"params":{}}}`)
	_, err := applyGSCGenesisDefaults(appJSON)
	require.ErrorContains(t, err, "invalid GSC genesis supply amount")
}

func TestApplyGSCGenesisDefaultsRejectsMissingBankSupplyField(t *testing.T) {
	appJSON := []byte(`{"bank":{},"gov":{"params":{}}}`)
	_, err := applyGSCGenesisDefaults(appJSON)
	require.ErrorContains(t, err, "bank genesis is missing the supply field")
}
