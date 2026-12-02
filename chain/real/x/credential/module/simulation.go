package credential

import (
	"math/rand"

	"github.com/cosmos/cosmos-sdk/types/module"
	simtypes "github.com/cosmos/cosmos-sdk/types/simulation"
	"github.com/cosmos/cosmos-sdk/x/simulation"

	credentialsimulation "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/simulation"
	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/types"
)

// GenerateGenesisState creates a randomized GenState of the module.
func (AppModule) GenerateGenesisState(simState *module.SimulationState) {
	accs := make([]string, len(simState.Accounts))
	for i, acc := range simState.Accounts {
		accs[i] = acc.Address.String()
	}
	credentialGenesis := types.GenesisState{
		Params: types.DefaultParams(),
	}
	simState.GenState[types.ModuleName] = simState.Cdc.MustMarshalJSON(&credentialGenesis)
}

// RegisterStoreDecoder registers a decoder.
func (am AppModule) RegisterStoreDecoder(_ simtypes.StoreDecoderRegistry) {}

// WeightedOperations returns the all the gov module operations with their respective weights.
func (am AppModule) WeightedOperations(simState module.SimulationState) []simtypes.WeightedOperation {
	operations := make([]simtypes.WeightedOperation, 0)
	const (
		opWeightMsgAttestCredential          = "op_weight_msg_credential"
		defaultWeightMsgAttestCredential int = 100
	)

	var weightMsgAttestCredential int
	simState.AppParams.GetOrGenerate(opWeightMsgAttestCredential, &weightMsgAttestCredential, nil,
		func(_ *rand.Rand) {
			weightMsgAttestCredential = defaultWeightMsgAttestCredential
		},
	)
	operations = append(operations, simulation.NewWeightedOperation(
		weightMsgAttestCredential,
		credentialsimulation.SimulateMsgAttestCredential(am.authKeeper, am.bankKeeper, am.keeper, simState.TxConfig),
	))

	return operations
}

// ProposalMsgs returns msgs used for governance proposals for simulations.
func (am AppModule) ProposalMsgs(simState module.SimulationState) []simtypes.WeightedProposalMsg {
	return []simtypes.WeightedProposalMsg{}
}
