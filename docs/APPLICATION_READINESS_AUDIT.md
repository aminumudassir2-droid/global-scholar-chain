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


## Additional source-review findings (4 December 2026)

### Emission and mint authority

- The standard Cosmos SDK mint module is configured with a no-op mint function, and its BeginBlocker is retained only for compatibility.
- The GSC emission module account has the Minter permission; the standard mint module also retains its standard minter/burner permissions. The emission module is therefore intended to be the only active native-coin reward minter, but this must be verified with end-to-end tests against the exact pinned SDK version.
- The IBC transfer module account also has Minter and Burner permissions. ICS-20 normally mints voucher denominations (trace-hash denoms) rather than the source chain's native ugsc; nevertheless, native-denomination minting through IBC must be explicitly ruled out with integration tests before claiming that the GSC emission module is the only possible native ugsc mint path.
- The configured BeginBlock order runs GSC emission before the distribution module, so the scheduled reward is transferred to the fee collector before distribution processes collected fees. This ordering is intentional, but the actual validator/delegator reward split still needs economic review and tests.
- The supply check in the emission module checks current ugsc bank supply plus the proposed reward against MaximumSupply. It does not, by itself, prove all other possible supply mutation routes are closed.

### Export and zero-height restart hazard

The custom emission module exports LastProcessedBlock and HasProcessedBlock as genesis state. The app's zero-height export path calls the generic module export after resetting standard staking/distribution state, but the inspected prepForZeroHeightGenesis path does not reset the GSC emission module's stored processed-block height. Therefore a zero-height export of an already-running chain can carry (for example) LastProcessedBlock > 0 into a new chain that starts at block 1. The emission keeper requires the next processed height to be exactly the previous height plus one, so that exported chain may fail at its first BeginBlock. **Treat zero-height export/restart as unsupported until a dedicated, reviewed migration/reset design and regression test are implemented.** Do not use zero-height export to launch or restart a public network.

A normal height-preserving export/import is a separate path and still requires an end-to-end restart test proving that bank supply, emission Emitted, and the last processed height remain consistent.

### Testnet key and network configuration observations

The local multi-node generator stores account signing keys in each node's local keyring and no longer writes the returned mnemonic to a plaintext seed file. This is a useful local test improvement, but the generator creates all nodes on one host and must not be presented as a secure public operator onboarding workflow. Public validator operators must create and protect their own consensus keys independently; never distribute a generated validator private key or account mnemonic through GitHub, chat, or a shared archive.
