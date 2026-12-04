package app

import (
	"context"
	"testing"
	"time"


	"cosmossdk.io/depinject"
	"cosmossdk.io/log/v2"
	"github.com/cosmos/cosmos-sdk/baseapp"

	dbm "github.com/cosmos/cosmos-db"
	sdkmath "cosmossdk.io/math"
	"github.com/stretchr/testify/require"

	credentialkeeper "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/keeper"
	credentialtypes "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/types"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	"github.com/cosmos/cosmos-sdk/crypto/keys/ed25519"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/testutil/sims"
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	govmodule "github.com/cosmos/cosmos-sdk/x/gov"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	authsign "github.com/cosmos/cosmos-sdk/x/auth/signing"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	govv1types "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	govkeeper "github.com/cosmos/cosmos-sdk/x/gov/keeper"
)

type txAuthFixture struct {
	app       interface{ SimCheck(sdk.TxEncoder, sdk.Tx) (sdk.GasInfo, *sdk.Result, error) }
	txConfig  client.TxConfig
	keeper    credentialkeeper.Keeper
	gov       *govkeeper.Keeper
	staking   *stakingkeeper.Keeper
	auth      authkeeper.AccountKeeper
	ctx       sdk.Context
	issuerKey *secp256k1.PrivKey
	attacker  *secp256k1.PrivKey
}

func newTxAuthFixture(t *testing.T) *txAuthFixture {
	t.Helper()

	issuerKey := secp256k1.GenPrivKey()
	attackerKey := secp256k1.GenPrivKey()
	makeGenesisAccount := func(key *secp256k1.PrivKey) sims.GenesisAccount {
		base := authtypes.NewBaseAccount(key.PubKey().Address().Bytes(), key.PubKey(), 0, 0)
		return sims.GenesisAccount{
			GenesisAccount: base,
			Coins: sdk.NewCoins(sdk.NewCoin(sdk.DefaultBondDenom, sdkmath.NewInt(100000000))),
		}
	}

	startup := sims.DefaultStartUpConfig()
	startup.DB = dbm.NewMemDB()
	startup.GenesisAccounts = []sims.GenesisAccount{
		makeGenesisAccount(issuerKey),
		makeGenesisAccount(attackerKey),
	}

	var txConfig client.TxConfig
	var credentialKeeper credentialkeeper.Keeper
	var accountKeeper authkeeper.AccountKeeper
	var bankKeeper bankkeeper.Keeper
	var governanceKeeper *govkeeper.Keeper
	var stakingKeeper *stakingkeeper.Keeper
	var anteErr error
	startup.BaseAppOption = func(baseApp *baseapp.BaseApp) {
		anteErr = configureAnteHandler(baseApp, accountKeeper, bankKeeper, txConfig)
	}
	baseApp, err := sims.SetupWithConfiguration(
		depinject.Configs(AppConfig(), depinject.Supply(log.NewNopLogger())),
		startup,
		&txConfig,
		&credentialKeeper,
		&accountKeeper,
		&bankKeeper,
		&governanceKeeper,
		&stakingKeeper,
	)
	require.NoError(t, err)
	require.NotNil(t, baseApp)
	require.NotNil(t, txConfig)
	require.NotNil(t, accountKeeper)
	require.NotNil(t, bankKeeper)
	require.NotNil(t, governanceKeeper)
	require.NotNil(t, stakingKeeper)
	require.NoError(t, anteErr, "configure production SDK ante handler before app is sealed")

	_, err = baseApp.Commit()
	require.NoError(t, err, "commit initialized test chain before opening a test block")
	ctx := baseApp.NewContext(true)
	issuerAddress := sdk.AccAddress(issuerKey.PubKey().Address()).String()
	governanceAuthority := authtypes.NewModuleAddress(govtypes.ModuleName)
	require.NoError(t, credentialKeeper.RegisterIssuer(ctx, governanceAuthority, "university-test", issuerAddress))

	return &txAuthFixture{
		app: baseApp, txConfig: txConfig, keeper: credentialKeeper, gov: governanceKeeper, staking: stakingKeeper,
		auth: accountKeeper, ctx: ctx, issuerKey: issuerKey, attacker: attackerKey,
	}
}

// signedTx builds a real SDK TxBuilder transaction. expectedSigner is the
// address declared by the message's cosmos.msg.v1.signer annotation. For the
// forged cases, the attacker signs bytes for that expected address using a
// different private key, reproducing a signer-address spoof attempt.
func (f *txAuthFixture) signedTx(t *testing.T, msg sdk.Msg, key *secp256k1.PrivKey, expectedSigner string) []byte {
	t.Helper()

	builder := f.txConfig.NewTxBuilder()
	require.NoError(t, builder.SetMsgs(msg))

	signMode, err := authsign.APISignModeToInternal(f.txConfig.SignModeHandler().DefaultMode())
	require.NoError(t, err)
	sigV2 := signing.SignatureV2{
		PubKey: key.PubKey(),
		Data: &signing.SingleSignatureData{SignMode: signMode},
		Sequence: 0,
	}
	require.NoError(t, builder.SetSignatures(sigV2))
	builder.SetFeeAmount(sdk.NewCoins(sdk.NewCoin(sdk.DefaultBondDenom, sdkmath.NewInt(1))))
	builder.SetGasLimit(2_000_000)

	signerData := authsign.SignerData{
		Address: expectedSigner,
		ChainID: f.ctx.ChainID(),
		AccountNumber: 0,
		Sequence: 0,
		PubKey: key.PubKey(),
	}
	signBytes, err := authsign.GetSignBytesAdapter(
		context.Background(), f.txConfig.SignModeHandler(), signMode, signerData, builder.GetTx(),
	)
	require.NoError(t, err)
	signature, err := key.Sign(signBytes)
	require.NoError(t, err)
	sigV2.Data.(*signing.SingleSignatureData).Signature = signature
	require.NoError(t, builder.SetSignatures(sigV2))

	txBytes, err := f.txConfig.TxEncoder()(builder.GetTx())
	require.NoError(t, err)
	return txBytes
}

func TestSignedCredentialTransactionAuthenticatesIssuerWallet(t *testing.T) {
	f := newTxAuthFixture(t)
	issuerAddress := sdk.AccAddress(f.issuerKey.PubKey().Address()).String()
	msg := &credentialtypes.MsgAttestCredential{
		Creator: issuerAddress,
		CredentialRef: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		IssuerId: "university-test",
		EvidenceHash: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
	}

	txBytes := f.signedTx(t, msg, f.issuerKey, issuerAddress)
	tx, err := f.txConfig.TxDecoder()(txBytes)
	require.NoError(t, err)
	// SDK CheckTx runs the ante pipeline (including signature verification)
	// without executing message handlers; message behavior is covered by keeper tests.
	_, _, err = f.app.SimCheck(f.txConfig.TxEncoder(), tx)
	require.NoError(t, err, "a transaction signed by the registered institution wallet should pass SDK authentication")
}

func TestSignedCredentialTransactionRejectsForgedCreator(t *testing.T) {
	f := newTxAuthFixture(t)
	issuerAddress := sdk.AccAddress(f.issuerKey.PubKey().Address()).String()
	msg := &credentialtypes.MsgAttestCredential{
		Creator: issuerAddress,
		CredentialRef: "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
		IssuerId: "university-test",
		EvidenceHash: "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd",
	}

	txBytes := f.signedTx(t, msg, f.attacker, issuerAddress)
	tx, err := f.txConfig.TxDecoder()(txBytes)
	require.NoError(t, err)
	_, _, err = f.app.SimCheck(f.txConfig.TxEncoder(), tx)
	require.Error(t, err, "a different wallet must not be able to sign as the registered institution")
}

func TestSignedTransactionRejectsGovernanceAuthoritySpoof(t *testing.T) {
	f := newTxAuthFixture(t)
	governanceAddress := authtypes.NewModuleAddress(govtypes.ModuleName).String()
	issuerAddress := sdk.AccAddress(f.issuerKey.PubKey().Address()).String()
	msg := &credentialtypes.MsgRegisterIssuer{
		Authority: governanceAddress,
		IssuerId: "attacker-created-issuer",
		SignerAddress: issuerAddress,
	}

	txBytes := f.signedTx(t, msg, f.attacker, governanceAddress)
	tx, err := f.txConfig.TxDecoder()(txBytes)
	require.NoError(t, err)
	_, _, err = f.app.SimCheck(f.txConfig.TxEncoder(), tx)
	require.Error(t, err, "an ordinary wallet must not be able to sign a message as the governance module account")
	registered, stateErr := f.keeper.HasIssuer(f.ctx, msg.IssuerId)
	require.NoError(t, stateErr)
	require.False(t, registered, "rejected governance spoof must leave the issuer registry unchanged")
}


// TestGovernanceProposalRegistersIssuerOnlyAfterVotePasses exercises the
// governance deposit, validator vote, and end-block execution path. The issuer
// registry must remain unchanged before approval and update only after the
// proposal passes and the governance module executes MsgRegisterIssuer.
func TestGovernanceProposalRegistersIssuerOnlyAfterVotePasses(t *testing.T) {
	f := newTxAuthFixture(t)
	governanceAddress := authtypes.NewModuleAddress(govtypes.ModuleName).String()
	issuerAccount := sdk.AccAddress(f.issuerKey.PubKey().Address())
	issuerAddress := issuerAccount.String()
	const issuerID = "proposal-university"

	// Create a test-only validator backed by the fixture's funded issuer account.
	consensusKey := ed25519.GenPrivKey()
	selfBond := sdk.NewCoin(sdk.DefaultBondDenom, sdk.TokensFromConsensusPower(10, sdk.DefaultPowerReduction))
	createValidatorMsg, err := stakingtypes.NewMsgCreateValidator(
		sdk.ValAddress(issuerAccount).String(),
		consensusKey.PubKey(),
		selfBond,
		stakingtypes.Description{Moniker: "GSC governance test"},
		stakingtypes.NewCommissionRates(sdkmath.LegacyZeroDec(), sdkmath.LegacyZeroDec(), sdkmath.LegacyZeroDec()),
		sdkmath.OneInt(),
	)
	require.NoError(t, err)
	_, err = stakingkeeper.NewMsgServerImpl(f.staking).CreateValidator(f.ctx, createValidatorMsg)
	require.NoError(t, err)
	_, err = f.staking.EndBlocker(f.ctx)
	require.NoError(t, err, "the test validator must become active before voting")

	msg := &credentialtypes.MsgRegisterIssuer{
		Authority:     governanceAddress,
		IssuerId:      issuerID,
		SignerAddress: issuerAddress,
	}
	proposal, err := f.gov.SubmitProposal(
		f.ctx,
		[]sdk.Msg{msg},
		"",
		"Register a verified university issuer",
		"Authorize the university wallet to attest credential proofs.",
		issuerAccount,
		false,
	)
	require.NoError(t, err, "governance should accept a correctly-authorized issuer registration message")
	require.NotZero(t, proposal.Id)
	require.Equal(t, govv1types.ProposalStatus_PROPOSAL_STATUS_DEPOSIT_PERIOD, proposal.Status)

	registered, err := f.keeper.HasIssuer(f.ctx, issuerID)
	require.NoError(t, err)
	require.False(t, registered, "proposal submission alone must not register an issuer")

	params, err := f.gov.Params.Get(f.ctx)
	require.NoError(t, err)
	govMsgServer := govkeeper.NewMsgServerImpl(f.gov)
	_, err = govMsgServer.Deposit(f.ctx, govv1types.NewMsgDeposit(issuerAccount, proposal.Id, params.MinDeposit))
	require.NoError(t, err, "the minimum deposit should move the proposal into voting")

	proposal, err = f.gov.Proposals.Get(f.ctx, proposal.Id)
	require.NoError(t, err)
	require.Equal(t, govv1types.ProposalStatus_PROPOSAL_STATUS_VOTING_PERIOD, proposal.Status)

	err = f.gov.AddVote(f.ctx, proposal.Id, issuerAccount, govv1types.NewNonSplitVoteOption(govv1types.OptionYes), "")
	require.NoError(t, err, "the active validator should be able to vote yes")

	newHeader := f.ctx.BlockHeader()
	newHeader.Time = newHeader.Time.Add(*params.MaxDepositPeriod).Add(*params.VotingPeriod).Add(time.Second)
	votingEndCtx := f.ctx.WithBlockHeader(newHeader)
	require.NoError(t, govmodule.EndBlocker(votingEndCtx, f.gov), "governance end blocker should execute a passed proposal")

	proposal, err = f.gov.Proposals.Get(votingEndCtx, proposal.Id)
	require.NoError(t, err)
	require.Equal(t, govv1types.ProposalStatus_PROPOSAL_STATUS_PASSED, proposal.Status)

	registered, err = f.keeper.HasIssuer(votingEndCtx, issuerID)
	require.NoError(t, err)
	require.True(t, registered, "the issuer should be registered only after successful governance execution")
}

func TestGovernanceRejectsIssuerRegistrationWhenValidatorVotesNo(t *testing.T) {
	f := newTxAuthFixture(t)
	governanceAddress := authtypes.NewModuleAddress(govtypes.ModuleName).String()
	issuerAccount := sdk.AccAddress(f.issuerKey.PubKey().Address())
	issuerAddress := issuerAccount.String()
	const issuerID = "rejected-proposal-university"

	// Create a test-only validator backed by the fixture's funded issuer account.
	consensusKey := ed25519.GenPrivKey()
	selfBond := sdk.NewCoin(sdk.DefaultBondDenom, sdk.TokensFromConsensusPower(10, sdk.DefaultPowerReduction))
	createValidatorMsg, err := stakingtypes.NewMsgCreateValidator(
		sdk.ValAddress(issuerAccount).String(),
		consensusKey.PubKey(),
		selfBond,
		stakingtypes.Description{Moniker: "GSC governance test"},
		stakingtypes.NewCommissionRates(sdkmath.LegacyZeroDec(), sdkmath.LegacyZeroDec(), sdkmath.LegacyZeroDec()),
		sdkmath.OneInt(),
	)
	require.NoError(t, err)
	_, err = stakingkeeper.NewMsgServerImpl(f.staking).CreateValidator(f.ctx, createValidatorMsg)
	require.NoError(t, err)
	_, err = f.staking.EndBlocker(f.ctx)
	require.NoError(t, err, "the test validator must become active before voting")

	msg := &credentialtypes.MsgRegisterIssuer{
		Authority:     governanceAddress,
		IssuerId:      issuerID,
		SignerAddress: issuerAddress,
	}
	proposal, err := f.gov.SubmitProposal(
		f.ctx,
		[]sdk.Msg{msg},
		"",
		"Register an unapproved university issuer",
		"This proposal must be rejected by validator governance.",
		issuerAccount,
		false,
	)
	require.NoError(t, err, "governance should accept a correctly-authorized issuer registration message")
	require.NotZero(t, proposal.Id)
	require.Equal(t, govv1types.ProposalStatus_PROPOSAL_STATUS_DEPOSIT_PERIOD, proposal.Status)

	registered, err := f.keeper.HasIssuer(f.ctx, issuerID)
	require.NoError(t, err)
	require.False(t, registered, "proposal submission alone must not register an issuer")

	params, err := f.gov.Params.Get(f.ctx)
	require.NoError(t, err)
	govMsgServer := govkeeper.NewMsgServerImpl(f.gov)
	_, err = govMsgServer.Deposit(f.ctx, govv1types.NewMsgDeposit(issuerAccount, proposal.Id, params.MinDeposit))
	require.NoError(t, err, "the minimum deposit should move the proposal into voting")

	proposal, err = f.gov.Proposals.Get(f.ctx, proposal.Id)
	require.NoError(t, err)
	require.Equal(t, govv1types.ProposalStatus_PROPOSAL_STATUS_VOTING_PERIOD, proposal.Status)

	err = f.gov.AddVote(f.ctx, proposal.Id, issuerAccount, govv1types.NewNonSplitVoteOption(govv1types.OptionNo), "")
	require.NoError(t, err, "the active validator should be able to vote no")

	newHeader := f.ctx.BlockHeader()
	newHeader.Time = newHeader.Time.Add(*params.MaxDepositPeriod).Add(*params.VotingPeriod).Add(time.Second)
	votingEndCtx := f.ctx.WithBlockHeader(newHeader)
	require.NoError(t, govmodule.EndBlocker(votingEndCtx, f.gov), "governance end blocker should finalize a rejected proposal")

	proposal, err = f.gov.Proposals.Get(votingEndCtx, proposal.Id)
	require.NoError(t, err)
	require.Equal(t, govv1types.ProposalStatus_PROPOSAL_STATUS_REJECTED, proposal.Status)

	registered, err = f.keeper.HasIssuer(votingEndCtx, issuerID)
	require.NoError(t, err)
	require.False(t, registered, "a rejected governance proposal must never register the issuer")
}

func TestGovernanceRequiresValidatorMajorityToRegisterIssuer(t *testing.T) {
	f := newTxAuthFixture(t)
	governanceAddress := authtypes.NewModuleAddress(govtypes.ModuleName).String()
	issuerAccount := sdk.AccAddress(f.issuerKey.PubKey().Address())
	issuerAddress := issuerAccount.String()
	const issuerID = "split-vote-university"

	// Create two independent test validators backed by separately funded accounts.
	selfBond := sdk.NewCoin(sdk.DefaultBondDenom, sdk.TokensFromConsensusPower(10, sdk.DefaultPowerReduction))
	stakingMsgServer := stakingkeeper.NewMsgServerImpl(f.staking)
	for _, account := range []sdk.AccAddress{issuerAccount, sdk.AccAddress(f.attacker.PubKey().Address())} {
		consensusKey := ed25519.GenPrivKey()
		createValidatorMsg, createErr := stakingtypes.NewMsgCreateValidator(
			sdk.ValAddress(account).String(),
			consensusKey.PubKey(),
			selfBond,
			stakingtypes.Description{Moniker: "GSC governance test"},
			stakingtypes.NewCommissionRates(sdkmath.LegacyZeroDec(), sdkmath.LegacyZeroDec(), sdkmath.LegacyZeroDec()),
			sdkmath.OneInt(),
		)
		require.NoError(t, createErr)
		_, createErr = stakingMsgServer.CreateValidator(f.ctx, createValidatorMsg)
		require.NoError(t, createErr)
	}
	_, err := f.staking.EndBlocker(f.ctx)
	require.NoError(t, err, "both test validators must become active before voting")

	msg := &credentialtypes.MsgRegisterIssuer{
		Authority:     governanceAddress,
		IssuerId:      issuerID,
		SignerAddress: issuerAddress,
	}
	proposal, err := f.gov.SubmitProposal(
		f.ctx,
		[]sdk.Msg{msg},
		"",
		"Register university with split validator vote",
		"Two equal-power validators disagree; neither side has a majority.",
		issuerAccount,
		false,
	)
	require.NoError(t, err, "governance should accept a correctly-authorized issuer registration message")
	require.NotZero(t, proposal.Id)
	require.Equal(t, govv1types.ProposalStatus_PROPOSAL_STATUS_DEPOSIT_PERIOD, proposal.Status)

	registered, err := f.keeper.HasIssuer(f.ctx, issuerID)
	require.NoError(t, err)
	require.False(t, registered, "proposal submission alone must not register an issuer")

	params, err := f.gov.Params.Get(f.ctx)
	require.NoError(t, err)
	// The SDK default threshold is 50%, which permits a 50/50 tie to pass.
	// GSC requires a supermajority for issuer governance changes.
	params.Threshold = "0.67"
	require.NoError(t, f.gov.Params.Set(f.ctx, params))
	govMsgServer := govkeeper.NewMsgServerImpl(f.gov)
	_, err = govMsgServer.Deposit(f.ctx, govv1types.NewMsgDeposit(issuerAccount, proposal.Id, params.MinDeposit))
	require.NoError(t, err, "the minimum deposit should move the proposal into voting")

	proposal, err = f.gov.Proposals.Get(f.ctx, proposal.Id)
	require.NoError(t, err)
	require.Equal(t, govv1types.ProposalStatus_PROPOSAL_STATUS_VOTING_PERIOD, proposal.Status)

	err = f.gov.AddVote(f.ctx, proposal.Id, issuerAccount, govv1types.NewNonSplitVoteOption(govv1types.OptionYes), "")
	require.NoError(t, err, "the first validator should be able to vote yes")
	secondValidator := sdk.AccAddress(f.attacker.PubKey().Address())
	err = f.gov.AddVote(f.ctx, proposal.Id, secondValidator, govv1types.NewNonSplitVoteOption(govv1types.OptionNo), "")
	require.NoError(t, err, "the second validator should be able to vote no")

	newHeader := f.ctx.BlockHeader()
	newHeader.Time = newHeader.Time.Add(*params.MaxDepositPeriod).Add(*params.VotingPeriod).Add(time.Second)
	votingEndCtx := f.ctx.WithBlockHeader(newHeader)
	require.NoError(t, govmodule.EndBlocker(votingEndCtx, f.gov), "governance end blocker should reject a proposal without a validator majority")

	proposal, err = f.gov.Proposals.Get(votingEndCtx, proposal.Id)
	require.NoError(t, err)
	require.Equal(t, govv1types.ProposalStatus_PROPOSAL_STATUS_REJECTED, proposal.Status)

	registered, err = f.keeper.HasIssuer(votingEndCtx, issuerID)
	require.NoError(t, err)
	require.False(t, registered, "a split validator vote without a majority must not register the issuer")
}
