// Package credential contains the deterministic domain model for GSC
// credential lifecycle events. SDK message authentication, persistent
// collections, and generated protobuf wiring are added in later steps.
package credential

import (
	"bytes"
	"errors"
)

const ReferenceSize = 32

type Status string

const (
	StatusActive     Status = "ACTIVE"
	StatusRevoked    Status = "REVOKED"
	StatusSuperseded Status = "SUPERSEDED"
)

var (
	ErrUnauthorized       = errors.New("signer is not authorized")
	ErrInvalidLength      = errors.New("reference, event ID, and evidence hash must be 32 bytes")
	ErrDuplicateEvent     = errors.New("event ID has already been processed")
	ErrCredentialExists   = errors.New("credential already has an attestation")
	ErrCredentialNotFound = errors.New("credential not found")
	ErrInvalidState       = errors.New("credential is not active")
	ErrInvalidReplacement = errors.New("replacement credential must be active and different")
	ErrInvalidReason      = errors.New("revocation reason is invalid")
)

type Record struct {
	Reference       []byte
	IssuerID        string
	CredentialType  string
	EvidenceHash    []byte
	Status          Status
	ReplacementRef  []byte
	AttestedEventID []byte
}

type Event struct {
	ID              []byte
	Kind            string
	CredentialRef   []byte
	ReplacementRef  []byte
	ReasonCode      uint32
}

type State struct {
	records map[string]Record
	events  map[string]Event
}

func NewState() *State {
	return &State{
		records: make(map[string]Record),
		events:  make(map[string]Event),
	}
}

type AttestRequest struct {
	CredentialRef []byte
	IssuerID      string
	CredentialType string
	EvidenceHash  []byte
	EventID       []byte
	Authorized    bool // Test-harness placeholder; replace with SDK authority checks.
}

type RevokeRequest struct {
	CredentialRef []byte
	EventID       []byte
	ReasonCode    uint32
	Authorized    bool // Test-harness placeholder; replace with SDK authority checks.
}

type SupersedeRequest struct {
	OldReference         []byte
	ReplacementReference []byte
	EventID              []byte
	Authorized           bool // Test-harness placeholder; replace with SDK authority checks.
}

func valid32(value []byte) bool { return len(value) == ReferenceSize }

func cloneBytes(value []byte) []byte { return append([]byte(nil), value...) }

func (s *State) eventUsed(id []byte) bool {
	_, exists := s.events[string(id)]
	return exists
}

func (s *State) Attest(req AttestRequest) error {
	if !req.Authorized {
		return ErrUnauthorized
	}
	if !valid32(req.CredentialRef) || !valid32(req.EvidenceHash) || !valid32(req.EventID) {
		return ErrInvalidLength
	}
	if req.IssuerID == "" || req.CredentialType == "" {
		return errors.New("issuer ID and credential type are required")
	}
	if s.eventUsed(req.EventID) {
		return ErrDuplicateEvent
	}
	key := string(req.CredentialRef)
	if _, exists := s.records[key]; exists {
		return ErrCredentialExists
	}

	s.records[key] = Record{
		Reference:       cloneBytes(req.CredentialRef),
		IssuerID:        req.IssuerID,
		CredentialType:  req.CredentialType,
		EvidenceHash:    cloneBytes(req.EvidenceHash),
		Status:          StatusActive,
		AttestedEventID: cloneBytes(req.EventID),
	}
	s.events[string(req.EventID)] = Event{
		ID: cloneBytes(req.EventID), Kind: "ATTEST",
		CredentialRef: cloneBytes(req.CredentialRef),
	}
	return nil
}

func (s *State) Revoke(req RevokeRequest) error {
	if !req.Authorized {
		return ErrUnauthorized
	}
	if !valid32(req.CredentialRef) || !valid32(req.EventID) {
		return ErrInvalidLength
	}
	if req.ReasonCode < 1 || req.ReasonCode > 5 {
		return ErrInvalidReason
	}
	if s.eventUsed(req.EventID) {
		return ErrDuplicateEvent
	}
	key := string(req.CredentialRef)
	record, exists := s.records[key]
	if !exists {
		return ErrCredentialNotFound
	}
	if record.Status != StatusActive {
		return ErrInvalidState
	}

	record.Status = StatusRevoked
	s.records[key] = record
	s.events[string(req.EventID)] = Event{
		ID: cloneBytes(req.EventID), Kind: "REVOKE",
		CredentialRef: cloneBytes(req.CredentialRef),
		ReasonCode: req.ReasonCode,
	}
	return nil
}

func (s *State) Supersede(req SupersedeRequest) error {
	if !req.Authorized {
		return ErrUnauthorized
	}
	if !valid32(req.OldReference) || !valid32(req.ReplacementReference) || !valid32(req.EventID) {
		return ErrInvalidLength
	}
	if bytes.Equal(req.OldReference, req.ReplacementReference) {
		return ErrInvalidReplacement
	}
	if s.eventUsed(req.EventID) {
		return ErrDuplicateEvent
	}

	oldKey, replacementKey := string(req.OldReference), string(req.ReplacementReference)
	oldRecord, oldExists := s.records[oldKey]
	replacement, replacementExists := s.records[replacementKey]
	if !oldExists || !replacementExists {
		return ErrCredentialNotFound
	}
	if oldRecord.Status != StatusActive {
		return ErrInvalidState
	}
	if replacement.Status != StatusActive {
		return ErrInvalidReplacement
	}

	oldRecord.Status = StatusSuperseded
	oldRecord.ReplacementRef = cloneBytes(req.ReplacementReference)
	s.records[oldKey] = oldRecord
	s.events[string(req.EventID)] = Event{
		ID: cloneBytes(req.EventID), Kind: "SUPERSEDE",
		CredentialRef: cloneBytes(req.OldReference),
		ReplacementRef: cloneBytes(req.ReplacementReference),
	}
	return nil
}

func (s *State) Get(reference []byte) (Record, bool) {
	record, ok := s.records[string(reference)]
	if !ok {
		return Record{}, false
	}
	record.Reference = cloneBytes(record.Reference)
	record.EvidenceHash = cloneBytes(record.EvidenceHash)
	record.ReplacementRef = cloneBytes(record.ReplacementRef)
	record.AttestedEventID = cloneBytes(record.AttestedEventID)
	return record, true
}

func (s *State) EventCount() int { return len(s.events) }
