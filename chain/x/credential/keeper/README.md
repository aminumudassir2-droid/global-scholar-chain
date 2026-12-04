# Persistent credential keeper prototype

This package is the first persistent-state keeper layer for GSC credentials. It uses Cosmos SDK `collections` backed by the module's `KVStoreService`.

## State collections

- `credential_records`: one current status record per opaque 32-byte credential reference.
- `credential_events`: append-only event records keyed by opaque 32-byte event ID; prevents transaction replay.
- `issuer_authorized_signers`: issuer ID + signer address authorization map.

## Keeper operations

- `SetIssuerSigner`: changes an issuer's authorized signer set, gated by the immutable module authority passed to `NewKeeper`.
- `Attest`: checks issuer authorization, reference/hash lengths, credential uniqueness, and event replay before recording an attestation.
- `Revoke`: checks issuer authorization and active state, then records a revocation without deleting the credential.
- `Supersede`: checks issuer authorization and requires an active replacement from the same issuer; retains both credential records.
- `GetRecord`: retrieves public proof metadata by opaque reference.

## Tests

`keeper_test.go` exercises:
- rejection of a signer not authorized for the issuer;
- successful attestation and persistent record retrieval;
- revocation while preserving the original attestation event reference;
- supersession while retaining the replacement credential as active.

Run all chain package tests from `chain/` with:

    go test ./...

The CI workflow runs this command for chain changes. A green CI result must be observed before treating these tests as passing.

## Important implementation boundaries

- This is a keeper prototype, not yet a registered Cosmos SDK module or running chain.
- Generated protobuf messages and the gRPC Msg server are not wired to these methods yet.
- The Msg server must use the authenticated signer extracted from the SDK message context and pass that signer to the keeper. Never trust a client-provided signer string without SDK signature verification.
- The keeper's issuer signer map must be administered only through governance or a tightly controlled module-authority message; production key rotation and recovery policy remain to be designed.
- The keeper's record codec currently uses JSON as a temporary bridge. Before a public testnet or state compatibility commitment, replace it with generated protobuf value types and define explicit state migration/versioning.
- SDK transaction execution uses a cached context; if any later store write fails, the enclosing transaction must fail so partial writes are not committed.
- Only opaque references and reviewed proof metadata belong on-chain. Never store private evidence, personal data, raw Supabase paths, or secrets.
