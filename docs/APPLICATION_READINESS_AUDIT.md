# GSC Application Readiness Audit

**Audit scope:** source inspection of `foundation/phase-1-starter` at the time this report was prepared, plus merged hardening changes for local key handling, genesis supply validation, and testnet generator input validation.

**Conclusion:** GSC has a real Cosmos SDK/CometBFT application prototype with emission lifecycle wiring. It is not yet cleared for an internet-facing public testnet or mainnet. This is a source review, not a completed security audit or proof of runtime behavior.

## Verified implementation

- `chain/real/app/config.go` sets `sdk.DefaultBondDenom = "ugsc"` and the `gsc` address prefixes.
- `chain/real/app/app.go` supplies a no-op `mintkeeper.MintFn` for the standard Cosmos SDK mint module. Its custom InitChainer calls `applyGSCGenesisDefaults` before the SDK's normal module InitChain sequence, so the GSC genesis supply checks are on the application initialization path.
- `chain/real/app/app_config.go` registers the GSC emission module in BeginBlockers before distribution, and registers it for genesis initialization.
- `chain/real/x/gscemission/module/module.go` processes each block sequentially, checks the current native `ugsc` supply against the 21,000,000 GSC ceiling before a positive reward mint, mints to the GSC emission module account, and transfers the reward to the fee collector.
- `chain/real/x/gscemission/keeper/keeper.go` stores the emission schedule, cumulative emitted amount, and last processed height together in one collection item; it rejects duplicate and non-sequential block heights.
- The module's current approved testnet reward reserve is 10,500,000 GSC, not the entire 21,000,000 GSC ceiling.

## Security hardening made on this branch

The local `reald multi-node` generator previously wrote each generated account mnemonic/seed phrase into a plaintext `key_seed.json` file. It now discards the returned mnemonic and keeps the generated account key in its node-local keyring only. The generator also validates validator count, rejects path-traversal directory prefixes, requires a unique valid RPC port for every validator, and rejects malformed or non-positive explicit stake amounts before creating node files. Unit tests cover these cases.

This reduces accidental exposure; it does not make generated local testnet keys suitable for public validator operations. The helper still creates all validator directories and keys on one machine and is intended for local integration testing. Independent public operators must generate their own keys on their own hosts.

## Remaining blockers before any public testnet

1. **Genesis supply invariant:** the application InitChain path now rejects declared native `ugsc` bank supply above the 21,000,000 GSC ceiling and rejects a missing bank `supply` field. Tests cover above-cap rejection, exact-cap acceptance, malformed amounts, and missing supply metadata. The Cosmos SDK bank module remains responsible for checking that declared supply matches genesis account balances. Imported-state, upgrade, and export/restart scenarios still need dedicated end-to-end tests.
2. **Mint-path audit:** trace all modules, module-account permissions, IBC flows, upgrade handlers, and any custom keeper that could mint or alter native `ugsc`; prove no path can bypass the cap.
3. **End-to-end emission tests:** test the actual App through block execution, including minting, fee-collector transfer, distribution, reserve exhaustion, replay/restart, export/import, and failed-block rollback. Existing helper/module unit tests are not a substitute.
4. **Economics finalization:** document genesis allocations, validator/delegator share, fees, commission limits, unbonding, downtime, jail/slashing, and governance. Do not infer that the 21m ceiling defines the allocation schedule.
5. **Local testnet generator validation:** invalid validator counts, path-traversal prefixes, missing/invalid/duplicate RPC ports, and malformed/non-positive explicit stake amounts are now rejected and covered by passing unit tests. Remaining work: validate peer/network address syntax and range, prove generated genesis and app configuration are deterministic, and ensure all generated allocations are clearly valueless testnet allocations.
6. **Reproducible CI:** formatting, protobuf generation, dependency verification, `go test ./...`, and daemon build passed on the supply-guard PR. The bootstrap workflow also passed its local four-validator test: validators 0–3 each reported committed block 1. This was a temporary GitHub Actions simulation on one runner, not four independent internet hosts. Race tests and long-running resilience tests remain outstanding.
7. **External operator readiness:** recruit independent operators, exchange only public node information, verify a canonical genesis checksum, and prove matching chain ID, height, and app hash across separate hosts.
8. **Gateway hardening:** deploy a separate read-only RPC/API gateway with TLS, rate limits, request limits, monitoring, and external reachability tests. Keep validator RPC, gRPC, metrics, and admin interfaces private.

## Recent CI evidence

- Local testnet generator validation PR #4 was merged after both chain prototype tests and full Cosmos SDK application tests passed, including daemon build.
- Strict genesis bank-supply PR #5 was merged after both chain prototype tests and full Cosmos SDK application tests passed, including daemon build.
- These checks establish code/test success in CI, not independent validator hosting or a public network.

## Explicit non-claims

- No public validator fleet or always-on validator hosting has been verified.
- A GitHub Actions run is a temporary test, not a persistent validator.
- A successful local four-validator simulation is not an internet testnet.
- No real-value token, public sale, exchange listing, or mainnet is authorized by this work.


## Zero-height export guard (4 December 2026)

The application now explicitly rejects `ExportAppStateAndValidators(forZeroHeight=true)` with a clear error until a reviewed emission-schedule migration exists. Height-preserving exports remain available through the existing path. A unit test covers both accepted height-preserving mode and rejected zero-height mode. This is a fail-closed safety guard, not a complete export/import or restart certification; those end-to-end tests remain required.
