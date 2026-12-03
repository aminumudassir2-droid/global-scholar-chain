package types_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"testing"

	"github.com/cosmos/cosmos-sdk/types/msgservice"
	"github.com/cosmos/gogoproto/proto"
	googleproto "google.golang.org/protobuf/proto"
	descriptorpb "google.golang.org/protobuf/types/descriptorpb"

	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/types"
)

func TestCredentialMessagesDeclareSDKTransactionSigners(t *testing.T) {
	// The SDK uses cosmos.msg.v1.signer annotations to derive the addresses
	// that must sign a transaction. Keep these annotations covered by tests:
	// handler unit tests alone do not exercise the transaction ante-handler.
	cases := []struct {
		name    string
		message proto.Message
		signer  string
	}{
		{name: "MsgAttestCredential", message: &types.MsgAttestCredential{}, signer: "creator"},
		{name: "MsgRegisterIssuer", message: &types.MsgRegisterIssuer{}, signer: "authority"},
		{name: "MsgUpdateParams", message: &types.MsgUpdateParams{}, signer: "authority"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			compressed, _ := tc.message.(interface{ Descriptor() ([]byte, []int) }).Descriptor()
			reader, err := gzip.NewReader(bytes.NewReader(compressed))
			if err != nil {
				t.Fatalf("open generated protobuf descriptor: %v", err)
			}
			raw, err := io.ReadAll(reader)
			if err != nil {
				t.Fatalf("read generated protobuf descriptor: %v", err)
			}
			if err := reader.Close(); err != nil {
				t.Fatalf("close generated protobuf descriptor: %v", err)
			}

			var file descriptorpb.FileDescriptorProto
			if err := googleproto.Unmarshal(raw, &file); err != nil {
				t.Fatalf("decode generated protobuf descriptor: %v", err)
			}

			var found bool
			for _, message := range file.GetMessageType() {
				if message.GetName() != tc.name {
					continue
				}
				found = true
				if message.GetOptions() == nil {
					t.Fatal("message has no protobuf options")
				}
				value, err := googleproto.GetExtension(message.GetOptions(), msgservice.E_Signer)
				if err != nil {
					t.Fatalf("read cosmos.msg.v1.signer annotation: %v", err)
				}
				signers, ok := value.([]string)
				if !ok {
					t.Fatalf("signer annotation has unexpected type %T", value)
				}
				if len(signers) != 1 || signers[0] != tc.signer {
					t.Fatalf("expected signer annotation %q, got %v", tc.signer, signers)
				}
			}
			if !found {
				t.Fatalf("message %s missing from generated protobuf descriptor", tc.name)
			}
		})
	}
}
