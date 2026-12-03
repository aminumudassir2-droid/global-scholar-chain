package app_test

import (
	"context"
	"testing"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	"cosmossdk.io/depinject"
	"cosmossdk.io/log/v2"

	dbm "github.com/cosmos/cosmos-db"
	sdkmath "cosmossdk.io/math"
	"github.com/stretchr/testify/require"

	gscapp "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/app"
	credentialkeeper "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/keeper"
	credentialtypes "github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/types"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/testutil/sims"
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	authsign "github.com/cosmos/cosmos-sdk/x/auth/signing"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
)

type txAuthFixture struct {
	app       interface{ SimDeliver(sdk.TxEncoder, sdk.Tx) (sdk.GasInfo, *sdk.Result, error) }
	txConfig  client.TxConfig
	keeper    credentialkeeper.Keeper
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
	baseApp, err := sims.SetupWithConfiguration(
		depinject.Configs(gscapp.AppConfig(), depinject.Supply(log.NewNopLogger())),
		startup,
		&txConfig,
		&credentialKeeper,
		&accountKeeper,
	)
	require.NoError(t, err)
	require.NotNil(t, baseApp)
	require.NotNil(t, txConfig)
	require.NotNil(t, accountKeeper)

	_, err = baseApp.Commit()
	require.NoError(t, err, "commit initialized test chain before opening a test block")
	ctx := baseApp.NewNextBlockContext(cmtproto.Header{ChainID: "gsc-signed-tx-test", Height: 2})
	issuerAddress := sdk.AccAddress(issuerKey.PubKey().Address()).String()
	governanceAuthority := authtypes.NewModuleAddress(govtypes.ModuleName)
	require.NoError(t, credentialKeeper.RegisterIssuer(ctx, governanceAuthority, "university-test", issuerAddress))

	return &txAuthFixture{
		app: baseApp, txConfig: txConfig, keeper: credentialKeeper,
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
		ChainID: "gsc-signed-tx-test",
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
	_, _, err = f.app.SimDeliver(f.txConfig.TxEncoder(), tx)
	require.NoError(t, err, "a transaction signed by the registered institution wallet should pass ante and message execution")

	stored, err := f.keeper.GetCredential(f.ctx, msg.CredentialRef)
	require.Error(t, err, "simulation must not persist the credential into committed state")
	require.Nil(t, stored)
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
	_, _, err = f.app.SimDeliver(f.txConfig.TxEncoder(), tx)
	require.Error(t, err, "a different wallet must not be able to sign as the registered institution")
	_, readErr := f.keeper.GetCredential(f.ctx, msg.CredentialRef)
	require.Error(t, readErr, "rejected forged transaction must not create credential state")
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
	_, _, err = f.app.SimDeliver(f.txConfig.TxEncoder(), tx)
	require.Error(t, err, "an ordinary wallet must not be able to sign a message as the governance module account")
	govAuthority := authtypes.NewModuleAddress(govtypes.ModuleName)
	registerErr := f.keeper.RegisterIssuer(f.ctx, govAuthority, msg.IssuerId, issuerAddress)
	require.NoError(t, registerErr, "rejected governance spoof must not register an issuer")
}
