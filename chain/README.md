# GSC Chain Prototype

This directory is reserved for the future GLOBAL SCHOLAR CHAIN application built in Go with CometBFT.

**Current status: design stage. There is no running GSC blockchain, validator network, token, or mainnet here.**

Read these design documents before implementing consensus or transaction logic:

- ../docs/GSC_BLOCKCHAIN_ARCHITECTURE.md
- ../docs/CREDENTIAL_TRANSACTION_SPEC.md
- proto/gsc/credential/v1/tx.proto

## Planned components

- Go ABCI application: deterministic credential-attestation state machine.
- CometBFT: consensus and replicated block production.
- Local development network: one local node first, then a permissioned multi-operator testnet.
- Off-chain integration: private documents and personal information remain in Supabase; only privacy-reviewed commitments and opaque references may be committed on-chain.

## Development rule

Do not add real credentials, personal data, private keys, API secrets, production validator configuration, or a token. Never describe a local prototype as a decentralized production blockchain.
