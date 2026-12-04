package types_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"testing"

	msg "cosmossdk.io/api/cosmos/msg/v1"
	googleproto "google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"

	"github.com/aminumudassir2-droid/global-scholar-chain/chain/real/x/credential/types"
)

func TestCredentialMessagesDeclareSDKTransactionSigners(t *testing.T) {
	// The SDK derives required transaction signers from cosmos.msg.v1.signer.
	// Use the SDK's Google Protobuf extension descriptor, not the legacy gogo
	// descriptor, when inspecting the generated file descriptor.
	cases := []struct {
		name    string
		message interface{ Descriptor() ([]byte, []int) }
		signer  string
	}{
		{name: "MsgAttestCredential", message: &types.MsgAttestCredential{}, signer: "creator"},
		{name: "MsgRegisterIssuer", message: &types.MsgRegisterIssuer{}, signer: "authority"},
		{name: "MsgUpdateParams", message: &types.MsgUpdateParams{}, signer: "authority"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			compressed, _ := tc.message.Descriptor()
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
				value := googleproto.GetExtension(message.GetOptions(), msg.E_Signer)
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
