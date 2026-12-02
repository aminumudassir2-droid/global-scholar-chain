package keeper

import (
	"context"
	"strings"

	errorsmod "cosmossdk.io/errors"
	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/types"
)

// RegisterIssuer accepts a transaction signed by the configured governance authority.
// The SDK message service authenticates the authority signer; the keeper independently
// compares that address with its configured governance authority before changing state.
func (k msgServer) RegisterIssuer(ctx context.Context, msg *types.MsgRegisterIssuer) (*types.MsgRegisterIssuerResponse, error) {
	if msg == nil {
		return nil, errorsmod.Wrap(types.ErrInvalidSigner, "empty message")
	}
	issuerID := strings.TrimSpace(msg.IssuerId)
	if issuerID == "" || len(issuerID) > 128 {
		return nil, types.ErrInvalidIssuerID
	}
	authority := strings.TrimSpace(msg.Authority)
	authorityBytes, err := k.addressCodec.StringToBytes(authority)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidSigner, "invalid authority address")
	}
	signerAddress := strings.TrimSpace(msg.SignerAddress)
	if _, err := k.addressCodec.StringToBytes(signerAddress); err != nil {
		return nil, errorsmod.Wrap(err, "invalid issuer signer address")
	}
	if err := k.Keeper.RegisterIssuer(ctx, authorityBytes, issuerID, signerAddress); err != nil {
		return nil, err
	}
	return &types.MsgRegisterIssuerResponse{}, nil
}
