package keeper

import (
	"context"

	errorsmod "cosmossdk.io/errors"
	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/types"
)

func (k msgServer) AttestCredential(ctx context.Context, msg *types.MsgAttestCredential) (*types.MsgAttestCredentialResponse, error) {
	if _, err := k.addressCodec.StringToBytes(msg.Creator); err != nil {
		return nil, errorsmod.Wrap(err, "invalid authority address")
	}

	// TODO: Handle the message

	return &types.MsgAttestCredentialResponse{}, nil
}
