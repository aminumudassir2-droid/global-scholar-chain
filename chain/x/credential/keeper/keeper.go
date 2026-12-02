// Package keeper implements the first persistent GSC credential keeper
// prototype using Cosmos SDK collections. Message-service wiring and generated
// protobuf types are intentionally separate follow-up work.
package keeper

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"cosmossdk.io/collections"
	"cosmossdk.io/core/store"
)

const referenceSize = 32

var (
	recordsPrefix       = collections.NewPrefix(0)
	eventsPrefix        = collections.NewPrefix(1)
	issuerSignersPrefix = collections.NewPrefix(2)

	ErrUnauthorized       = errors.New("credential signer is not authorized for this issuer")
	ErrInvalidLength      = errors.New("credential reference, event ID, and evidence hash must be 32 bytes")
	ErrDuplicateEvent     = errors.New("event ID has already been processed")
	ErrCredentialExists   = errors.New("credential already exists")
	ErrCredentialNotFound = errors.New("credential not found")
	ErrInvalidState       = errors.New("credential is not active")
	ErrInvalidReplacement = errors.New("replacement credential must be active, different, and from the same issuer")
	ErrInvalidReason      = errors.New("revocation reason is invalid")
	ErrInvalidAuthority   = errors.New("invalid module authority")
)

type Status string

const (
	StatusActive     Status = "ACTIVE"
	StatusRevoked    Status = "REVOKED"
	StatusSuperseded Status = "SUPERSEDED"
)

// CredentialRecord contains public proof metadata only. It must never contain
// names, contact details, document bytes, private storage paths, or raw PII.
type CredentialRecord struct {
	Reference       []byte `json:"reference"`
	IssuerID        string `json:"issuer_id"`
	CredentialType  string `json:"credential_type"`
	EvidenceHash    []byte `json:"evidence_hash"`
	Status          Status `json:"status"`
	ReplacementRef  []byte `json:"replacement_ref,omitempty"`
	AttestedEventID []byte `json:"attested_event_id"`
}

type EventRecord struct {
	ID              []byte `json:"id"`
	Kind            string `json:"kind"`
	CredentialRef   []byte `json:"credential_ref"`
	ReplacementRef  []byte `json:"replacement_ref,omitempty"`
	ReasonCode      uint32 `json:"reason_code,omitempty"`
	Signer          string `json:"signer"`
}

type Keeper struct {
	Schema          collections.Schema
	Records         collections.Map[string, []byte]
	Events          collections.Map[string, []byte]
	IssuerSigners   collections.Map[collections.Pair[string, string], bool]
	authority       string
}

func NewKeeper(storeService store.KVStoreService, authority string) (Keeper, error) {
	if authority == "" {
		return Keeper{}, ErrInvalidAuthority
	}

	sb := collections.NewSchemaBuilder(storeService)
	k := Keeper{
		Records: collections.NewMap(sb, recordsPrefix, "credential_records", collections.StringKey, collections.BytesValue),
		Events: collections.NewMap(sb, eventsPrefix, "credential_events", collections.StringKey, collections.BytesValue),
		IssuerSigners: collections.NewMap(
			sb, issuerSignersPrefix, "issuer_authorized_signers",
			collections.PairKeyCodec(collections.StringKey, collections.StringKey), collections.BoolValue,
		),
		authority: authority,
	}

	schema, err := sb.Build()
	if err != nil {
		return Keeper{}, fmt.Errorf("build credential collection schema: %w", err)
	}
	k.Schema = schema
	return k, nil
}

func refKey(value []byte) string { return hex.EncodeToString(value) }

func valid32(value []byte) bool { return len(value) == referenceSize }

func encode(value any) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode credential state: %w", err)
	}
	return data, nil
}

func decodeRecord(data []byte) (CredentialRecord, error) {
	var record CredentialRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return CredentialRecord{}, fmt.Errorf("decode credential record: %w", err)
	}
	return record, nil
}

func (k Keeper) SetIssuerSigner(ctx context.Context, authority, issuerID, signer string, allowed bool) error {
	if authority == "" || authority != k.authority {
		return ErrInvalidAuthority
	}
	if issuerID == "" || signer == "" {
		return errors.New("issuer ID and signer are required")
	}
	return k.IssuerSigners.Set(ctx, collections.Join(issuerID, signer), allowed)
}

func (k Keeper) isAuthorized(ctx context.Context, issuerID, signer string) (bool, error) {
	if issuerID == "" || signer == "" {
		return false, ErrUnauthorized
	}
	allowed, err := k.IssuerSigners.Get(ctx, collections.Join(issuerID, signer))
	if errors.Is(err, collections.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return allowed, nil
}

func (k Keeper) eventExists(ctx context.Context, eventID []byte) (bool, error) {
	return k.Events.Has(ctx, refKey(eventID))
}

func (k Keeper) Attest(
	ctx context.Context,
	credentialRef []byte,
	issuerID, credentialType string,
	evidenceHash, eventID []byte,
	signer string,
) error {
	if !valid32(credentialRef) || !valid32(evidenceHash) || !valid32(eventID) {
		return ErrInvalidLength
	}
	if issuerID == "" || credentialType == "" {
		return errors.New("issuer ID and credential type are required")
	}
	authorized, err := k.isAuthorized(ctx, issuerID, signer)
	if err != nil {
		return err
	}
	if !authorized {
		return ErrUnauthorized
	}
	used, err := k.eventExists(ctx, eventID)
	if err != nil {
		return err
	}
	if used {
		return ErrDuplicateEvent
	}

	key := refKey(credentialRef)
	exists, err := k.Records.Has(ctx, key)
	if err != nil {
		return err
	}
	if exists {
		return ErrCredentialExists
	}

	record := CredentialRecord{
		Reference: append([]byte(nil), credentialRef...),
		IssuerID: issuerID,
		CredentialType: credentialType,
		EvidenceHash: append([]byte(nil), evidenceHash...),
		Status: StatusActive,
		AttestedEventID: append([]byte(nil), eventID...),
	}
	event := EventRecord{
		ID: append([]byte(nil), eventID...),
		Kind: "ATTEST",
		CredentialRef: append([]byte(nil), credentialRef...),
		Signer: signer,
	}
	recordBytes, err := encode(record)
	if err != nil {
		return err
	}
	eventBytes, err := encode(event)
	if err != nil {
		return err
	}
	if err := k.Records.Set(ctx, key, recordBytes); err != nil {
		return err
	}
	return k.Events.Set(ctx, refKey(eventID), eventBytes)
}

func (k Keeper) Revoke(ctx context.Context, credentialRef, eventID []byte, reasonCode uint32, signer string) error {
	if !valid32(credentialRef) || !valid32(eventID) {
		return ErrInvalidLength
	}
	if reasonCode < 1 || reasonCode > 5 {
		return ErrInvalidReason
	}
	key := refKey(credentialRef)
	data, err := k.Records.Get(ctx, key)
	if errors.Is(err, collections.ErrNotFound) {
		return ErrCredentialNotFound
	}
	if err != nil {
		return err
	}
	record, err := decodeRecord(data)
	if err != nil {
		return err
	}
	if record.Status != StatusActive {
		return ErrInvalidState
	}
	authorized, err := k.isAuthorized(ctx, record.IssuerID, signer)
	if err != nil {
		return err
	}
	if !authorized {
		return ErrUnauthorized
	}
	used, err := k.eventExists(ctx, eventID)
	if err != nil {
		return err
	}
	if used {
		return ErrDuplicateEvent
	}

	record.Status = StatusRevoked
	event := EventRecord{
		ID: append([]byte(nil), eventID...),
		Kind: "REVOKE",
		CredentialRef: append([]byte(nil), credentialRef...),
		ReasonCode: reasonCode,
		Signer: signer,
	}
	recordBytes, err := encode(record)
	if err != nil {
		return err
	}
	eventBytes, err := encode(event)
	if err != nil {
		return err
	}
	if err := k.Records.Set(ctx, key, recordBytes); err != nil {
		return err
	}
	return k.Events.Set(ctx, refKey(eventID), eventBytes)
}

func (k Keeper) Supersede(ctx context.Context, oldRef, replacementRef, eventID []byte, signer string) error {
	if !valid32(oldRef) || !valid32(replacementRef) || !valid32(eventID) {
		return ErrInvalidLength
	}
	if refKey(oldRef) == refKey(replacementRef) {
		return ErrInvalidReplacement
	}
	oldKey, replacementKey := refKey(oldRef), refKey(replacementRef)
	oldData, err := k.Records.Get(ctx, oldKey)
	if errors.Is(err, collections.ErrNotFound) {
		return ErrCredentialNotFound
	}
	if err != nil {
		return err
	}
	replacementData, err := k.Records.Get(ctx, replacementKey)
	if errors.Is(err, collections.ErrNotFound) {
		return ErrCredentialNotFound
	}
	if err != nil {
		return err
	}
	oldRecord, err := decodeRecord(oldData)
	if err != nil {
		return err
	}
	replacement, err := decodeRecord(replacementData)
	if err != nil {
		return err
	}
	if oldRecord.Status != StatusActive {
		return ErrInvalidState
	}
	if replacement.Status != StatusActive || replacement.IssuerID != oldRecord.IssuerID {
		return ErrInvalidReplacement
	}
	authorized, err := k.isAuthorized(ctx, oldRecord.IssuerID, signer)
	if err != nil {
		return err
	}
	if !authorized {
		return ErrUnauthorized
	}
	used, err := k.eventExists(ctx, eventID)
	if err != nil {
		return err
	}
	if used {
		return ErrDuplicateEvent
	}

	oldRecord.Status = StatusSuperseded
	oldRecord.ReplacementRef = append([]byte(nil), replacementRef...)
	event := EventRecord{
		ID: append([]byte(nil), eventID...),
		Kind: "SUPERSEDE",
		CredentialRef: append([]byte(nil), oldRef...),
		ReplacementRef: append([]byte(nil), replacementRef...),
		Signer: signer,
	}
	recordBytes, err := encode(oldRecord)
	if err != nil {
		return err
	}
	eventBytes, err := encode(event)
	if err != nil {
		return err
	}
	if err := k.Records.Set(ctx, oldKey, recordBytes); err != nil {
		return err
	}
	return k.Events.Set(ctx, refKey(eventID), eventBytes)
}

func (k Keeper) GetRecord(ctx context.Context, credentialRef []byte) (CredentialRecord, error) {
	if !valid32(credentialRef) {
		return CredentialRecord{}, ErrInvalidLength
	}
	data, err := k.Records.Get(ctx, refKey(credentialRef))
	if errors.Is(err, collections.ErrNotFound) {
		return CredentialRecord{}, ErrCredentialNotFound
	}
	if err != nil {
		return CredentialRecord{}, err
	}
	return decodeRecord(data)
}
