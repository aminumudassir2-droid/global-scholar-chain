# GSC real blockchain application bootstrap

This is the executable Cosmos SDK application workspace, separate from the earlier domain/keeper prototypes.

## Pinned stack

- Cosmos SDK: v0.55.x
- CometBFT: v0.40.x (the consensus engine used by the SDK)
- Ignite CLI: v30.0.0-rc.2
- Go: 1.26.7
- Account address prefix: `gsc`

Ignite CLI v30 is selected because its v30 line scaffolds Cosmos SDK v0.55.x applications. The application is generated in `chain/real` so the earlier design notes and prototype code remain intact.

## Bootstrap

The GitHub Actions workflow `.github/workflows/bootstrap-gsc-chain.yml` builds the pinned Ignite CLI v30.0.0-rc.2 from the official, existing release-candidate source tag using the documented `make install` procedure. It then scaffolds a clean application and the first `credential` module, checks that the generated module exists, builds and tests it, then commits the generated source to the feature branch. It refuses to overwrite an existing `chain/real` directory. The workflow also records Go and Ignite version diagnostics to make failures easier to identify.

## What this milestone means

When the generated app builds, GSC has a real Cosmos SDK application binary that can be connected to CometBFT and initialized as a local development chain. It does **not** mean a persistent node is already running, that validators are independently operated, or that a public testnet/mainnet exists.

## Next engineering milestones

1. Wire the existing GSC credential state machine into the generated `x/credential` keeper and Msg server.
2. Replace prototype JSON persistence with the module's canonical protobuf state encoding.
3. Add authorization, replay-protection, lifecycle and deterministic-state integration tests.
4. Initialize a local single-validator development chain and verify committed blocks and signed transactions.
5. Add independent validator operators, testnet monitoring, key custody/rotation, governance and security review before describing it as a public decentralized network.

## Safety boundary

Credential documents, personal identity details, emails, dates of birth, bank details, private keys and Supabase storage paths must remain off-chain. The chain stores only opaque references and reviewed proof metadata.
