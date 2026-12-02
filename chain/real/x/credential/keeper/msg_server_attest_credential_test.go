package keeper_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/types"
	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/keeper"
)

func TestAttestCredentialRequiresRegisteredIssuerSigner(t *testing.T) {
	f := initFixture(t)
	signer := sdk.AccAddress(bytes.Repeat([]byte{1}, 20))
	otherSigner := sdk.AccAddress(bytes.Repeat([]byte{2}, 20))
	signerAddress, err := f.addressCodec.BytesToString(signer)
	if err != nil { t.Fatal(err) }
	otherAddress, err := f.addressCodec.BytesToString(otherSigner)
	if err != nil { t.Fatal(err) }

	server := keeper.NewMsgServerImpl(f.keeper)
	msg := &types.MsgAttestCredential{
		Creator: signerAddress,
		CredentialRef: strings.Repeat("a", 64),
		IssuerId: "university-001",
		EvidenceHash: strings.Repeat("b", 64),
	}

	if _, err := server.AttestCredential(f.ctx, msg); err == nil {
		t.Fatal("expected unregistered issuer to be rejected")
	}

	authority := authtypes.NewModuleAddress(types.GovModuleName)
	if err := f.keeper.RegisterIssuer(f.ctx, authority, msg.IssuerId, signerAddress); err != nil {
		t.Fatalf("register issuer: %v", err)
	}
	if err := f.keeper.RegisterIssuer(f.ctx, signer, "unauthorized-change", otherAddress); err == nil {
		t.Fatal("expected non-governance authority to be rejected")
	}

	if _, err := server.AttestCredential(f.ctx, msg); err != nil {
		t.Fatalf("authorized attestation failed: %v", err)
	}

	stored, err := f.keeper.GetCredential(f.ctx, msg.CredentialRef)
	if err != nil { t.Fatalf("read credential proof: %v", err) }
	var record map[string]string
	if err := json.Unmarshal(stored, &record); err != nil { t.Fatalf("decode proof record: %v", err) }
	if record["credential_ref"] != msg.CredentialRef || record["issuer_id"] != msg.IssuerId || record["evidence_hash"] != msg.EvidenceHash || record["status"] != "ACTIVE" {
		t.Fatalf("unexpected stored proof record: %#v", record)
	}

	if _, err := server.AttestCredential(f.ctx, msg); err == nil {
		t.Fatal("expected duplicate credential reference to be rejected")
	}
}

func TestAttestCredentialRejectsInvalidHashesAndWrongSigner(t *testing.T) {
	f := initFixture(t)
	signer := sdk.AccAddress(bytes.Repeat([]byte{3}, 20))
	wrongSigner := sdk.AccAddress(bytes.Repeat([]byte{4}, 20))
	signerAddress, _ := f.addressCodec.BytesToString(signer)
	wrongAddress, _ := f.addressCodec.BytesToString(wrongSigner)
	authority := authtypes.NewModuleAddress(types.GovModuleName)
	if err := f.keeper.RegisterIssuer(f.ctx, authority, "issuer-002", signerAddress); err != nil {
		t.Fatal(err)
	}
	server := keeper.NewMsgServerImpl(f.keeper)

	wrongSignerMsg := &types.MsgAttestCredential{
		Creator: wrongAddress, CredentialRef: strings.Repeat("c", 64),
		IssuerId: "issuer-002", EvidenceHash: strings.Repeat("d", 64),
	}
	if _, err := server.AttestCredential(f.ctx, wrongSignerMsg); err == nil {
		t.Fatal("expected wrong issuer signer to be rejected")
	}

	invalidHashMsg := &types.MsgAttestCredential{
		Creator: signerAddress, CredentialRef: strings.Repeat("e", 64),
		IssuerId: "issuer-002", EvidenceHash: "not-a-sha256-hash",
	}
	if _, err := server.AttestCredential(f.ctx, invalidHashMsg); err == nil {
		t.Fatal("expected malformed evidence hash to be rejected")
	}
}
