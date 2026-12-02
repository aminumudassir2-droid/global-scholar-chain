package keeper_test

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"

	"github.com/aminumudassir2-droid/global-scholar-chain/chain/x/credential/keeper"
)

func testBytes(value byte) []byte {
	return bytes.Repeat([]byte{value}, 32)
}

func newTestKeeper(t *testing.T) (context.Context, keeper.Keeper) {
	t.Helper()

	key := storetypes.NewKVStoreKey("gsc_credential_test")
	transientKey := storetypes.NewTransientStoreKey("gsc_credential_test_transient")
	ctx := testutil.DefaultContext(key, transientKey)
	k, err := keeper.NewKeeper(runtime.NewKVStoreService(key), "gsc-governance-authority")
	require.NoError(t, err)

	return ctx, k
}

func TestAttestRequiresAuthorizedIssuerSigner(t *testing.T) {
	ctx, k := newTestKeeper(t)

	err := k.Attest(ctx, testBytes(1), "university-001", "DEGREE", testBytes(2), testBytes(3), "cosmos1scholar")
	require.ErrorIs(t, err, keeper.ErrUnauthorized)

	require.NoError(t, k.SetIssuerSigner(ctx, "gsc-governance-authority", "university-001", "cosmos1issuer", true))
	require.NoError(t, k.Attest(ctx, testBytes(1), "university-001", "DEGREE", testBytes(2), testBytes(3), "cosmos1issuer"))

	record, err := k.GetRecord(ctx, testBytes(1))
	require.NoError(t, err)
	require.Equal(t, keeper.StatusActive, record.Status)
	require.Equal(t, "university-001", record.IssuerID)
	require.Equal(t, testBytes(2), record.EvidenceHash)
}

func TestRevokePreservesRecordAndRejectsEventReplay(t *testing.T) {
	ctx, k := newTestKeeper(t)
	require.NoError(t, k.SetIssuerSigner(ctx, "gsc-governance-authority", "university-001", "cosmos1issuer", true))
	require.NoError(t, k.Attest(ctx, testBytes(1), "university-001", "DEGREE", testBytes(2), testBytes(3), "cosmos1issuer"))

	require.NoError(t, k.Revoke(ctx, testBytes(1), testBytes(4), 2, "cosmos1issuer"))
	require.ErrorIs(t, k.Revoke(ctx, testBytes(1), testBytes(4), 2, "cosmos1issuer"), keeper.ErrInvalidState)

	record, err := k.GetRecord(ctx, testBytes(1))
	require.NoError(t, err)
	require.Equal(t, keeper.StatusRevoked, record.Status)
	require.Equal(t, testBytes(3), record.AttestedEventID)
}

func TestSupersedeRequiresActiveReplacementFromSameIssuer(t *testing.T) {
	ctx, k := newTestKeeper(t)
	require.NoError(t, k.SetIssuerSigner(ctx, "gsc-governance-authority", "university-001", "cosmos1issuer", true))
	require.NoError(t, k.Attest(ctx, testBytes(1), "university-001", "DEGREE", testBytes(2), testBytes(3), "cosmos1issuer"))
	require.NoError(t, k.Attest(ctx, testBytes(5), "university-001", "DEGREE", testBytes(6), testBytes(7), "cosmos1issuer"))

	require.NoError(t, k.Supersede(ctx, testBytes(1), testBytes(5), testBytes(8), "cosmos1issuer"))

	oldRecord, err := k.GetRecord(ctx, testBytes(1))
	require.NoError(t, err)
	require.Equal(t, keeper.StatusSuperseded, oldRecord.Status)
	require.Equal(t, testBytes(5), oldRecord.ReplacementRef)

	newRecord, err := k.GetRecord(ctx, testBytes(5))
	require.NoError(t, err)
	require.Equal(t, keeper.StatusActive, newRecord.Status)
}
