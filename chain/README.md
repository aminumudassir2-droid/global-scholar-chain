# GSC Chain Prototype

This directory contains the early Go credential-domain prototype and the initial Cosmos SDK transaction API for GLOBAL SCHOLAR CHAIN.

**Current status: prototype/design stage. There is no running GSC blockchain, validator network, token, or mainnet here.**

## Current components

- `go.mod`: pins Cosmos SDK v0.55.1 and CometBFT v0.40.0 for the planned application.
- `credential/`: deterministic in-memory credential lifecycle model and unit tests. Its `Authorized` boolean is test-only scaffolding, not production authentication.
- `proto/gsc/credential/v1/tx.proto`: signed Msg service contract for credential attestation, revocation, and supersession. Generated Go code and keeper authorization are not implemented yet.

## Architecture and transaction rules

- ../docs/GSC_BLOCKCHAIN_ARCHITECTURE.md
- ../docs/CREDENTIAL_TRANSACTION_SPEC.md

The transaction signer must be checked against an authorized issuer/operator identity by the future keeper. A valid Cosmos account signature alone does not prove that the signer may attest a credential for a particular institution.

## Planned next implementation steps

1. Generate and validate the protobuf Go and gRPC code using pinned, reproducible tooling.
2. Implement a Cosmos SDK keeper with persistent `collections` storage and explicit authority checks.
3. Implement Msg handlers and module registration; remove the in-memory `Authorized` placeholder from the production path.
4. Add SDK integration tests for authorization, replay protection, lifecycle transitions, and deterministic state updates.
5. Wire the module into a minimal GSC application and run a local single-node development chain before any multi-operator testnet.

## Privacy and development rules

- Private documents and personal information remain off-chain in Supabase.
- Only privacy-reviewed commitments, opaque references, and public proof metadata may be committed on-chain.
- Do not add real credentials, personal data, private keys, API secrets, production validator configuration, or a token.
- Never describe a local prototype as a decentralized production blockchain.
