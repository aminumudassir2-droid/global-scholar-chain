package credential

import (
	"errors"
	"testing"
)

func testID(fill byte) []byte {
	value := make([]byte, ReferenceSize)
	for i := range value {
		value[i] = fill
	}
	return value
}

func attest(t *testing.T, state *State, refFill, eventFill byte) {
	t.Helper()
	err := state.Attest(AttestRequest{
		CredentialRef: testID(refFill),
		IssuerID: "gsc:issuer:university-001",
		CredentialType: "BACHELORS_DEGREE",
		EvidenceHash: testID(90),
		EventID: testID(eventFill),
		Authorized: true,
	})
	if err != nil {
		t.Fatalf("attestation failed: %v", err)
	}
}

func TestAttestAndRejectDuplicate(t *testing.T) {
	state := NewState()
	attest(t, state, 1, 11)

	record, ok := state.Get(testID(1))
	if !ok || record.Status != StatusActive {
		t.Fatal("expected an active credential record")
	}
	err := state.Attest(AttestRequest{
		CredentialRef: testID(1), IssuerID: "issuer",
		CredentialType: "DEGREE", EvidenceHash: testID(90),
		EventID: testID(12), Authorized: true,
	})
	if !errors.Is(err, ErrCredentialExists) {
		t.Fatalf("expected duplicate credential error, got %v", err)
	}
}

func TestUnauthorizedAttestationRejected(t *testing.T) {
	state := NewState()
	err := state.Attest(AttestRequest{
		CredentialRef: testID(1), IssuerID: "issuer",
		CredentialType: "DEGREE", EvidenceHash: testID(90),
		EventID: testID(11), Authorized: false,
	})
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("expected unauthorized error, got %v", err)
	}
}

func TestEventIDCannotBeReplayed(t *testing.T) {
	state := NewState()
	attest(t, state, 1, 11)
	err := state.Attest(AttestRequest{
		CredentialRef: testID(2), IssuerID: "issuer",
		CredentialType: "DEGREE", EvidenceHash: testID(90),
		EventID: testID(11), Authorized: true,
	})
	if !errors.Is(err, ErrDuplicateEvent) {
		t.Fatalf("expected replay rejection, got %v", err)
	}
}

func TestRevokePreservesRecord(t *testing.T) {
	state := NewState()
	attest(t, state, 1, 11)
	err := state.Revoke(RevokeRequest{
		CredentialRef: testID(1), EventID: testID(12),
		ReasonCode: 2, Authorized: true,
	})
	if err != nil {
		t.Fatalf("revoke failed: %v", err)
	}
	record, ok := state.Get(testID(1))
	if !ok || record.Status != StatusRevoked {
		t.Fatal("expected revoked record to remain in state")
	}
	if state.EventCount() != 2 {
		t.Fatal("expected attestation and revocation history to remain")
	}
}

func TestSupersedeKeepsBothRecords(t *testing.T) {
	state := NewState()
	attest(t, state, 1, 11)
	attest(t, state, 2, 12)

	err := state.Supersede(SupersedeRequest{
		OldReference: testID(1), ReplacementReference: testID(2),
		EventID: testID(13), Authorized: true,
	})
	if err != nil {
		t.Fatalf("supersede failed: %v", err)
	}
	oldRecord, oldOK := state.Get(testID(1))
	newRecord, newOK := state.Get(testID(2))
	if !oldOK || oldRecord.Status != StatusSuperseded || string(oldRecord.ReplacementRef) != string(testID(2)) {
		t.Fatal("old record was not correctly superseded")
	}
	if !newOK || newRecord.Status != StatusActive {
		t.Fatal("replacement record should remain active")
	}
	if state.EventCount() != 3 {
		t.Fatal("expected all lifecycle events to remain")
	}
}

func TestMalformedReferenceRejected(t *testing.T) {
	state := NewState()
	err := state.Attest(AttestRequest{
		CredentialRef: []byte("short"), IssuerID: "issuer",
		CredentialType: "DEGREE", EvidenceHash: testID(90),
		EventID: testID(11), Authorized: true,
	})
	if !errors.Is(err, ErrInvalidLength) {
		t.Fatalf("expected invalid length error, got %v", err)
	}
}
