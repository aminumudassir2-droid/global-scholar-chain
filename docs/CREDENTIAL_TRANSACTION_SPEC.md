# GSC Credential Transaction Specification

**Status:** Design specification for the local prototype. This is not a deployed blockchain protocol.

## 1. Scope

The first GSC chain application will accept three credential lifecycle messages:

- MsgAttestCredential: an authorized institution/reviewer attests that an off-chain credential review passed.
- MsgRevokeCredential: an authorized issuer/reviewer revokes an active attestation.
- MsgSupersedeCredential: links an active credential attestation to a replacement attestation without deleting history.

These messages record evidence-review events. They do not prove that a teaching, belief, or academic claim is universally true.

## 2. Privacy boundary

The chain MUST NOT receive certificate scans, names, dates of birth, email addresses, phone numbers, postal addresses, student numbers, bank details, raw Supabase object paths, or private signing keys.

The chain receives only:
- a random 32-byte opaque credential reference generated independently of personal information;
- a stable public GSC issuer identifier;
- a controlled credential type code;
- a 32-byte SHA-256 commitment to a privacy-reviewed, canonically encoded evidence manifest;
- a random 32-byte event identifier for idempotency;
- a short controlled reason code for revocation, where applicable.

A hash of personal data is not automatically anonymous. The evidence manifest must be reviewed to ensure it contains no direct identifiers or guessable personal values before hashing. The private evidence and mapping from a credential reference to a person remain off-chain under access controls.

## 3. Message rules

### Attest

Required checks:
1. Credential reference, event ID and evidence commitment are exactly 32 bytes.
2. Issuer ID and credential type are non-empty and within configured length limits.
3. The signer is authorized to attest for the stated issuer.
4. The credential reference has no existing active attestation.
5. The event ID has not already been processed.
6. The transaction is signed through the chain's normal authenticated transaction mechanism.

On success, append an attestation event and set the credential state to ACTIVE.

### Revoke

Required checks:
1. The credential reference and event ID are exactly 32 bytes.
2. The credential exists and is currently ACTIVE.
3. The signer has revocation authority for the issuer/credential.
4. The reason code is from the approved enum; do not put free-text personal data on-chain.
5. The event ID has not already been processed.

On success, append a revocation event and set the current state to REVOKED. The original attestation remains in history.

### Supersede

Required checks:
1. Both references and the event ID are exactly 32 bytes.
2. The old credential exists and is ACTIVE.
3. The replacement credential has a valid active attestation.
4. The signer is authorized for the relevant issuer.
5. The event ID has not already been processed.
6. A credential cannot supersede itself or create a cycle.

On success, append a supersession event, mark the old credential SUPERSEDED, and link it to the replacement reference. Neither record is deleted.

## 4. Replay protection and determinism

- Cosmos SDK account sequence and chain transaction authentication protect signed transaction replay at the account level.
- The module additionally stores each 32-byte event ID and rejects duplicates, making application-level retries idempotent.
- All state transitions must be deterministic. Do not use local wall-clock time, network calls, random number generation, or external database reads inside message execution.
- Use consensus block height/time for chain event metadata where required.
- A repeated event ID with different message content must be rejected, not treated as a successful retry.

## 5. State model

Allowed current states:

- UNRECORDED: no attestation exists.
- ACTIVE: attestation accepted and not revoked/superseded.
- REVOKED: an append-only revocation event exists.
- SUPERSEDED: an append-only supersession event points to a replacement.

No transition may silently rewrite or erase historical events. Reactivation, if ever required, must be a separately designed and authorized event; it must not overwrite a revocation.

## 6. Public verification

A public verification endpoint may accept an opaque credential reference and return only public chain facts: current status, issuer public identifier, credential type, attestation/revocation/supersession event references, block height and evidence commitment. It must not reveal the person's identity or private evidence.

## 7. Roles and governance

The module must distinguish:
- institution administrators who manage issuer authorization;
- credential attesters;
- credential revokers;
- chain governance/validator operators.

Validator status alone does not grant authority to attest or revoke credentials. Authorization rules must be explicit and tested. Validator admission and voting-power governance are separate from credential message authorization.

## 8. Prototype acceptance tests

Before any public testnet:
- valid authorized attestation succeeds;
- unauthorized attestation fails;
- duplicate credential attestation fails;
- malformed reference/hash/event ID fails;
- duplicate event ID fails;
- valid revocation succeeds and preserves the attestation event;
- revoking an unknown, revoked, or superseded credential fails;
- unauthorized revocation fails;
- valid supersession succeeds and preserves both records;
- self-supersession and supersession cycles fail;
- same inputs produce the same state transition on every node;
- query responses contain no private personal data.

## 9. Explicit non-goals

This specification does not create a running node, validator network, token, wallet, public mainnet, or legal accreditation authority. SDK and CometBFT versions must be selected from a compatible, supported release set before Go implementation begins.
