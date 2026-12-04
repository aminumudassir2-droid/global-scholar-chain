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


## IBC and module-account mint-permission review (4 December 2026)

A source review of `chain/real/app/app_config.go`, `chain/real/app/app.go`, `chain/real/app/ibc.go`, and `chain/real/x/gscemission/module/module.go` found:

- Three module accounts currently have `Minter`: the GSC emission module, the standard Cosmos SDK mint module, and the IBC transfer module. A regression test now allow-lists exactly these three accounts so a future module cannot silently gain mint authority.
- The standard SDK mint module's injected `MintFn` is a no-op. Its Minter permission remains configured for module compatibility; this is not equivalent to proving every future upgrade or code path is harmless.
- The GSC emission module checks the bank keeper's current native `ugsc` supply plus the proposed block reward against the 21,000,000 GSC maximum before minting. Its emission reserve is separately capped at 10,500,000 GSC.
- IBC transfer retains Minter/Burner permissions. This is expected for ICS-20 voucher-token handling, but source inspection alone does **not** prove that native `ugsc` cannot be minted through every IBC v1/v2 receive, return, middleware, or upgrade path. Do not remove these permissions blindly: doing so can break IBC transfers. Dedicated end-to-end tests must exercise native `ugsc` leaving and returning, foreign voucher receipt, and denomination-trace handling, and assert native `ugsc` supply is unchanged except for the authorized GSC emission path.
- The app's custom IBC keeper is constructed with the bank keeper and the transfer v1 and v2 routes are registered. These are additional reasons to test both IBC versions rather than rely on a unit test of the permission list.

### New regression coverage

`chain/real/app/module_minter_permissions_test.go` asserts that only the reviewed emission, SDK mint, and IBC transfer module accounts have Minter permission; it also checks the expected IBC Minter/Burner and GSC emission Minter permissions. This is a configuration regression guard, **not** an end-to-end IBC/native-supply proof.

### Outstanding supply-safety proof

1. Add app-level tests that run actual block execution and verify a reward at the cap is rejected without committing either emission state or bank supply.
2. Add IBC v1 and v2 transfer tests for native `ugsc` return/unescrow and foreign voucher mint/burn; compare native `ugsc` supply before and after each operation.
3. Audit governance/upgrade handlers and every direct bank keeper `MintCoins` call. Verify no module account other than the reviewed emission path can mint native `ugsc`.
4. Exercise export/import and restart at non-zero height, including the persisted emission state.

### CI evidence correction

PR #7's observed commit status was Vercel deployment success only. No GitHub Actions Go test run was present for that PR head at the time of this audit. A Vercel success must not be described as a successful Go test or Cosmos chain test. Keep PR #7 unmerged until the relevant Go tests run and pass.
