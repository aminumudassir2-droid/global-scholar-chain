package keeper_test

import (
	"bytes"
	"strings"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/keeper"
	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/types"
)

func TestRegisterIssuerByGovernanceAuthority(t *testing.T) {
	f := initFixture(t)
	server := keeper.NewMsgServerImpl(f.keeper)

	authority := authtypes.NewModuleAddress(types.GovModuleName)
	authorityAddress, err := f.addressCodec.BytesToString(authority)
	if err != nil {
		t.Fatalf("encode governance authority: %v", err)
	}
	issuerSigner := sdk.AccAddress(bytes.Repeat([]byte{7}, 20))
	issuerSignerAddress, err := f.addressCodec.BytesToString(issuerSigner)
	if err != nil {
		t.Fatalf("encode issuer signer: %v", err)
	}

	msg := &types.MsgRegisterIssuer{
		Authority:     authorityAddress,
		IssuerId:      "university-verified-001",
		SignerAddress: issuerSignerAddress,
	}
	if _, err := server.RegisterIssuer(f.ctx, msg); err != nil {
		t.Fatalf("governance registration failed: %v", err)
	}

	// Prove that the registered account can now attest a credential.
	attestMsg := &types.MsgAttestCredential{
		Creator:       issuerSignerAddress,
		CredentialRef: strings.Repeat("1", 64),
		IssuerId:      msg.IssuerId,
		EvidenceHash:  strings.Repeat("a", 64),
	}
	if _, err := server.AttestCredential(f.ctx, attestMsg); err != nil {
		t.Fatalf("registered issuer could not attest credential: %v", err)
	}

	if _, err := server.RegisterIssuer(f.ctx, msg); err == nil {
		t.Fatal("expected duplicate issuer registration to be rejected")
	}
}

func TestRegisterIssuerRejectsUnauthorizedAuthority(t *testing.T) {
	f := initFixture(t)
	server := keeper.NewMsgServerImpl(f.keeper)

	unauthorized := sdk.AccAddress(bytes.Repeat([]byte{8}, 20))
	unauthorizedAddress, err := f.addressCodec.BytesToString(unauthorized)
	if err != nil {
		t.Fatalf("encode unauthorized address: %v", err)
	}
	issuerSigner := sdk.AccAddress(bytes.Repeat([]byte{9}, 20))
	issuerSignerAddress, err := f.addressCodec.BytesToString(issuerSigner)
	if err != nil {
		t.Fatalf("encode issuer signer: %v", err)
	}

	msg := &types.MsgRegisterIssuer{
		Authority:     unauthorizedAddress,
		IssuerId:      "university-forbidden-001",
		SignerAddress: issuerSignerAddress,
	}
	if _, err := server.RegisterIssuer(f.ctx, msg); err == nil {
		t.Fatal("expected non-governance authority to be rejected")
	}
}

func TestRegisterIssuerRejectsMalformedInput(t *testing.T) {
	f := initFixture(t)
	server := keeper.NewMsgServerImpl(f.keeper)
	authority := authtypes.NewModuleAddress(types.GovModuleName)
	authorityAddress, err := f.addressCodec.BytesToString(authority)
	if err != nil {
		t.Fatalf("encode governance authority: %v", err)
	}

	validSigner := sdk.AccAddress(bytes.Repeat([]byte{10}, 20))
	validSignerAddress, err := f.addressCodec.BytesToString(validSigner)
	if err != nil {
		t.Fatalf("encode issuer signer: %v", err)
	}

	cases := []struct {
		name string
		msg  *types.MsgRegisterIssuer
	}{
		{
			name: "empty issuer ID",
			msg: &types.MsgRegisterIssuer{
				Authority: authorityAddress, SignerAddress: validSignerAddress,
			},
		},
		{
			name: "malformed authority",
			msg: &types.MsgRegisterIssuer{
				Authority: "not-a-gsc-address", IssuerId: "issuer-invalid-authority",
				SignerAddress: validSignerAddress,
			},
		},
		{
			name: "malformed issuer signer",
			msg: &types.MsgRegisterIssuer{
				Authority: authorityAddress, IssuerId: "issuer-invalid-signer",
				SignerAddress: "not-a-gsc-address",
			},
		},
		{
			name: "issuer ID too long",
			msg: &types.MsgRegisterIssuer{
				Authority: authorityAddress, IssuerId: strings.Repeat("x", 129),
				SignerAddress: validSignerAddress,
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := server.RegisterIssuer(f.ctx, tc.msg); err == nil {
				t.Fatal("expected malformed registration to be rejected")
			}
		})
	}
}
