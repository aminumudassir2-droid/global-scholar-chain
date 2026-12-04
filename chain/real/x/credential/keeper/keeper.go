package keeper

import (
	"bytes"
	"context"
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/address"
	corestore "cosmossdk.io/core/store"
	"github.com/cosmos/cosmos-sdk/codec"

	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/types"
)

type Keeper struct {
	storeService corestore.KVStoreService
	cdc          codec.Codec
	addressCodec address.Codec
	// Address capable of registering issuers. In production this is the governance module account.
	authority []byte

	Schema        collections.Schema
	Params        collections.Item[types.Params]
	records       collections.Map[string, []byte]
	issuerSigners collections.Map[string, []byte]
}

func NewKeeper(
	storeService corestore.KVStoreService,
	cdc codec.Codec,
	addressCodec address.Codec,
	authority []byte,
	authKeeper types.AuthKeeper,
) Keeper {
	if _, err := addressCodec.BytesToString(authority); err != nil {
		panic(fmt.Sprintf("invalid authority address %s: %s", authority, err))
	}

	sb := collections.NewSchemaBuilder(storeService)
	k := Keeper{
		storeService:  storeService,
		cdc:           cdc,
		addressCodec:  addressCodec,
		authority:     append([]byte(nil), authority...),
		Params:        collections.NewItem(sb, types.ParamsKey, "params", codec.CollValue[types.Params](cdc)),
		records:       collections.NewMap(sb, collections.NewPrefix("credential_records"), "credential_records", collections.StringKey, collections.BytesValue),
		issuerSigners: collections.NewMap(sb, collections.NewPrefix("issuer_signers"), "issuer_signers", collections.StringKey, collections.BytesValue),
	}
	_ = authKeeper

	schema, err := sb.Build()
	if err != nil {
		panic(err)
	}
	k.Schema = schema
	return k
}

// GetAuthority returns the module's governance authority.
func (k Keeper) GetAuthority() []byte {
	return append([]byte(nil), k.authority...)
}

// RegisterIssuer binds a public issuer identifier to the account allowed to attest
// credentials for that issuer. Only the configured governance authority may call it.
// Existing registrations cannot be overwritten by this operation.
func (k Keeper) RegisterIssuer(ctx context.Context, authority []byte, issuerID, signer string) error {
	if !bytes.Equal(authority, k.authority) {
		return types.ErrInvalidSigner
	}
	if issuerID == "" || len(issuerID) > 128 {
		return types.ErrInvalidIssuerID
	}
	exists, err := k.issuerSigners.Has(ctx, issuerID)
	if err != nil {
		return fmt.Errorf("check issuer registration: %w", err)
	}
	if exists {
		return types.ErrIssuerAlreadyRegistered
	}
	signerBytes, err := k.addressCodec.StringToBytes(signer)
	if err != nil {
		return fmt.Errorf("invalid issuer signer address: %w", err)
	}
	return k.issuerSigners.Set(ctx, issuerID, signerBytes)
}

// GetCredential returns the public proof record for an opaque credential reference.
func (k Keeper) GetCredential(ctx context.Context, credentialRef string) ([]byte, error) {
	return k.records.Get(ctx, credentialRef)
}

// HasIssuer reports whether an issuer ID has been registered.
func (k Keeper) HasIssuer(ctx context.Context, issuerID string) (bool, error) {
	return k.issuerSigners.Has(ctx, issuerID)
}

func (k Keeper) issuerSigner(ctx context.Context, issuerID string) ([]byte, error) {
	return k.issuerSigners.Get(ctx, issuerID)
}

func (k Keeper) saveCredential(ctx context.Context, credentialRef string, record []byte) error {
	return k.records.Set(ctx, credentialRef, record)
}

func (k Keeper) credentialExists(ctx context.Context, credentialRef string) (bool, error) {
	return k.records.Has(ctx, credentialRef)
}
