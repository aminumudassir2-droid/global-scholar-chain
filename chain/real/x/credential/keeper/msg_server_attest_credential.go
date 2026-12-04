package keeper

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	errorsmod "cosmossdk.io/errors"
	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/types"
)

type credentialProofRecord struct {
	CredentialRef string `json:"credential_ref"`
	IssuerID      string `json:"issuer_id"`
	EvidenceHash  string `json:"evidence_hash"`
	Status        string `json:"status"`
}

func (k msgServer) AttestCredential(ctx context.Context, msg *types.MsgAttestCredential) (*types.MsgAttestCredentialResponse, error) {
	if msg == nil {
		return nil, errorsmod.Wrap(types.ErrInvalidCredentialRef, "empty message")
	}
	creator := strings.TrimSpace(msg.Creator)
	creatorBytes, err := k.addressCodec.StringToBytes(creator)
	if err != nil {
		return nil, errorsmod.Wrap(err, "invalid creator address")
	}

	credentialRef := strings.TrimSpace(msg.CredentialRef)
	if err := validateHex32(credentialRef); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidCredentialRef, err.Error())
	}
	evidenceHash := strings.TrimSpace(msg.EvidenceHash)
	if err := validateHex32(evidenceHash); err != nil {
		return nil, errorsmod.Wrap(types.ErrInvalidEvidenceHash, err.Error())
	}
	issuerID := strings.TrimSpace(msg.IssuerId)
	if issuerID == "" || len(issuerID) > 128 {
		return nil, types.ErrInvalidIssuerID
	}

	authorizedSigner, err := k.issuerSigner(ctx, issuerID)
	if err != nil {
		return nil, errorsmod.Wrap(types.ErrUnauthorizedIssuer, "issuer is not registered")
	}
	if !equalBytes(creatorBytes, authorizedSigner) {
		return nil, types.ErrUnauthorizedIssuer
	}

	exists, err := k.credentialExists(ctx, credentialRef)
	if err != nil {
		return nil, fmt.Errorf("check credential reference: %w", err)
	}
	if exists {
		return nil, types.ErrCredentialExists
	}

	record, err := json.Marshal(credentialProofRecord{
		CredentialRef: credentialRef,
		IssuerID: issuerID,
		EvidenceHash: strings.ToLower(evidenceHash),
		Status: "ACTIVE",
	})
	if err != nil {
		return nil, fmt.Errorf("encode credential proof: %w", err)
	}
	if err := k.saveCredential(ctx, credentialRef, record); err != nil {
		return nil, fmt.Errorf("store credential proof: %w", err)
	}

	return &types.MsgAttestCredentialResponse{}, nil
}

func validateHex32(value string) error {
	decoded, err := hex.DecodeString(value)
	if err != nil || len(decoded) != 32 {
		return fmt.Errorf("must be exactly 32 bytes encoded as 64 hexadecimal characters")
	}
	return nil
}

func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}
