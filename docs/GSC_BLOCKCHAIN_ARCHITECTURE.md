# GSC Blockchain Architecture — Phase 1

**Status:** Architecture decision and prototype plan. This is not a live blockchain or production network.

## 1. Purpose

GLOBAL SCHOLAR CHAIN (GSC) will use a dedicated, permissioned validator network to publish tamper-evident events about credential verification. The chain records attestations and revocations, not the underlying private evidence.

The network must remain neutral across religions, denominations, countries, and academic traditions. It verifies the provenance and status of evidence; it does not decide whether a belief or doctrine is true.

## 2. Proposed technology

- Consensus engine: CometBFT, providing Byzantine-fault-tolerant consensus and replicated transaction ordering.
- Application framework: Cosmos SDK, with GSC-specific Go modules and deterministic state transitions.
- Application state: Cosmos SDK modules for credential attestations, institution identities, validator governance, and revocations, exposed to CometBFT through ABCI.
- Web/API: Existing Next.js application and Supabase remain the user-facing and private-data layer.
- Initial network: Local development network, followed by a multi-operator testnet. No public mainnet until independent security, governance, legal, and operational reviews are complete.

CometBFT is a consensus engine, not a complete Proof-of-Stake economic system. Validator admission, voting power, governance, key rotation, and any staking design must be implemented and reviewed separately. GSC will not launch a token as part of this initial plan.

## 3. On-chain data

The chain may contain:
- Random GSC credential reference (not an email, name, student number, or database ID).
- Issuer/institution chain identifier.
- Credential type/category.
- Hash commitment to a canonicalized credential statement and evidence manifest.
- Attestation status and verification event.
- Issuing validator/institution signatures or authorization references.
- Revocation/supersession events and block timestamps.

The chain must never contain:
- Certificate scans, passports, identity documents, dates of birth, contact details, addresses, or bank/payment data.
- Raw learner records or private application data.
- Supabase credentials, API keys, signing private keys, or secrets.

A hash is not anonymization. Predictable or low-entropy personal information must not be hashed directly. Use random opaque references and a carefully specified canonical payload with privacy review.

## 4. Credential lifecycle

1. Scholar submits evidence through the authenticated GSC web application.
2. Evidence is stored privately in Supabase Storage with strict access controls.
3. Authorized reviewers verify the issuer and supporting evidence using documented procedures.
4. An authorized institution/reviewer signs an attestation request.
5. The GSC chain application validates authorization, schema, replay protection, and status transition.
6. CometBFT orders and commits the transaction across validators.
7. The public verification page reads the committed attestation and displays its status and proof reference without exposing private documents.
8. Corrections are represented by superseding or revocation events; historical events are not silently edited.

A chain transaction is not itself proof that an institution is genuine. Trust depends on institution onboarding, reviewer authorization, key custody, audits, and appeal processes.

## 5. Initial state machine

Planned credential states:
- PENDING_REVIEW — stored off-chain only; not yet attested on-chain.
- VERIFIED — authorized attestation committed.
- REVOKED — a valid revocation event committed.
- SUPERSEDED — a newer attestation replaces an earlier one.

Only authorized institution/reviewer identities may attest or revoke. Public users may query proofs but cannot change credential state. State transitions must be deterministic and reject duplicate/replayed event IDs.

## 6. Validator and governance design

The first testnet should use a small, explicitly permissioned group of independent operators. Do not place all validator keys on one server or under one administrator. Define:
- Eligibility and due diligence for validators.
- A documented validator admission/removal process.
- Thresholds for governance and emergency response.
- Key generation, hardware-backed storage where feasible, rotation, backup, and revocation.
- Monitoring, backups, incident response, software upgrade policy, and public change logs.

Do not claim decentralization while one party controls every validator or signing key. Do not add a token or promise rewards without a separate legal and economic design.

## 7. Phased implementation

### Phase A — Design and threat model
Finalize transaction schemas, privacy model, authorization roles, institution governance, validator operations, and failure handling.

### Phase B — Local prototype
Build a minimal Cosmos SDK application in Go and run it with a local CometBFT-backed node. Test deterministic state transitions, duplicate rejection, revocation, and restart/replay behavior.

### Phase C — Private testnet
Run validators on independently operated environments. Test outages, partitions, malicious/invalid transactions, upgrades, key rotation, and recovery.

### Phase D — Independent review
Security audit, privacy/legal review, institutional pilot, public verification design, and documented incident/appeal processes.

### Phase E — Production decision
Only after successful review and a real multi-operator governance model. Mainnet launch is a separate explicit decision.

## 8. Acceptance criteria for the first prototype

- A local CometBFT node can start and persist blocks.
- A valid credential-attestation transaction is committed and queryable.
- Unauthorized, malformed, duplicate, and replayed transactions are rejected.
- Revocation is append-only and preserves the earlier event history.
- No private document or personal data is written to the chain.
- Restarting the node preserves state and produces deterministic results.
- Tests cover valid and invalid transitions.

## 9. Explicit non-goals

The first prototype does not provide a public mainnet, token, staking rewards, crypto wallet, cryptocurrency payments, public certificate file storage, or a claim of global institutional trust. These require separate design and authorization.
