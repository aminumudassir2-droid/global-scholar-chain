# GSC Internet Testnet Starter Kit

**Status: preparation only — NOT a live network.** This bundle consolidates the first internet-testnet work into one operator-facing guide. It uses valueless test coins only. It does not authorize a public token launch, mainnet, sale, or real-value balances.

## Current baseline

The `foundation/phase-1-starter` codebase contains a Cosmos SDK application and CometBFT node. Local block-production tests are development evidence only. No public validator fleet, public genesis, persistent production hosting, or public RPC endpoint has been verified.

The current application wiring registers the GSC emission module as a BeginBlocker, routes its reward through the fee collector, sets `ugsc` as the staking denomination, and overrides the standard Cosmos SDK mint hook with a no-op. The emission module also checks the native `ugsc` supply before each positive scheduled mint. These are meaningful implementation steps, but they are not yet proof of complete supply safety: genesis/import supply validation, every possible mint path, full application-level tests, and an independent review must pass before public genesis.

## Target topology

The first controlled testnet should have:

- 4 independent validators, each on a different always-on host and controlled by a different operator.
- 2 non-validator full nodes for redundancy and query access.
- 1 separate public RPC/API gateway, not hosted on a validator signing node.
- Public CometBFT P2P on TCP 26656.
- Validator RPC 26657, gRPC 9090, and metrics 26660 kept private; expose read-only query access only through the hardened gateway.
- REST 1317 only if needed, behind TLS, rate limits, request-size limits, and abuse protection.

Four validators are a minimum controlled BFT test environment, not proof of decentralization. If the four operators share one owner, cloud account, network, or physical host, disclose that dependency and do not call them fully independent.

## Free-first hosting reality

GitHub Actions is suitable for repeatable builds and temporary integration tests. Its hosted runners stop when a job ends and are not persistent validator servers. Do not use Actions as a 24/7 validator host.

A no-budget first testnet therefore depends on volunteers running nodes on their own always-on computers or servers. Each operator needs stable internet, sufficient storage/RAM/CPU, and a way to keep the node running. A free cloud trial or sleeping free web host is not a reliable consensus host. The project must not promise uninterrupted uptime until operators and infrastructure are confirmed.

## Operator key safety

1. Each validator operator generates its own consensus key and node identity locally on its own host. The repository's `reald multi-node` helper is for local integration testing only: it creates all validator directories and keys on one machine, so do not use its output as the key-generation process for independent public operators.
2. Operators share only public node IDs, public peer addresses, and public consensus addresses as required.
3. Never send mnemonics, private validator keys, SSH private keys, or signing secrets to the project founder, GitHub, CI logs, chat, or a shared drive. The multi-node helper was hardened to stop writing generated account mnemonics into plaintext `key_seed.json` files; still treat its local keyring and node directories as sensitive.
4. Never copy one validator's private key to another host or run the same consensus key on two active nodes.
5. Back up keys securely offline. Agree an incident and key-rotation process before launch.

## Ordered readiness gates

### Gate 1 — application and economics safety

- Integrate and test the GSC emission keeper with the actual application lifecycle.
- Prove the 21,000,000 GSC maximum supply cannot be exceeded through any mint path, genesis import, upgrade, or governance action.
- Finalize and test allocations, block rewards, fee routing, validator/delegator rewards, commission bounds, self-bond, unbonding, downtime, jail, slashing, and governance.
- Remove template genesis accounts and sample balances such as Alice, Bob, `stake`, and `token`.
- Use a clearly labelled testnet chain ID and valueless test balances only.
- Test state export/import, restart, deterministic replay, and four-validator consensus.

### Gate 2 — reproducible release

- Pin Go, Cosmos SDK, CometBFT, protobuf, and code-generation tool versions.
- Build from a tagged commit in CI; publish binary checksums and build instructions.
- Require unit, integration, race, fuzz, and multi-validator tests to pass.
- Publish a versioned release only after the checks pass.

### Gate 3 — volunteer operator onboarding

- Recruit four genuinely independent testnet operators and at least two full-node operators.
- Agree on software version, chain ID, genesis checksum, launch height, seeds/persistent peers, and incident contacts.
- Each operator validates the genesis checksum independently before starting.
- Confirm all nodes report matching chain ID, block height, and app hash.

### Gate 4 — public read access

- Place a hardened read-only RPC/API gateway on a separate host.
- Enable HTTPS/TLS, rate limits, request-size limits, health checks, and abuse protection.
- Keep validator RPC, gRPC, metrics, admin, and SSH interfaces private.
- Test from an external network; publish endpoint, genesis, checksums, peer instructions, faucet rules for valueless test coins, and status information only after verification.

### Gate 5 — resilience drills

Test validator outage, node restart, network partition, malformed/malicious transactions, key rotation, software upgrade, backup restore, and recovery. Record results before inviting general users.

### Gate 6 — separate mainnet approval

Mainnet requires a completed security audit, legal/regulatory review, independent operations, governance, incident response, public documentation, and explicit approval. Passing a testnet does not authorize mainnet.

## GitHub workflow and internet boundary

Use GitHub Actions to:
- compile and test the node;
- run the local multi-validator integration test;
- produce checksums for tagged releases;
- validate configuration and genesis files.

Do not:
- store validator signing keys or mnemonics in repository secrets;
- treat a green CI run as proof that a public network is online;
- expose validator RPC or admin endpoints directly to the internet;
- use temporary CI runners as persistent validators.

## Launch acceptance checklist

- [ ] Application-level fixed-supply and emission tests pass.
- [ ] No unintended mint path exists.
- [ ] Four independent validators run on separate always-on hosts.
- [ ] Two full nodes sync and recover after restart.
- [ ] Every operator confirms the same chain ID, genesis checksum, height, and app hash.
- [ ] Public read-only RPC works over HTTPS from an external network.
- [ ] Validator private keys and mnemonics are absent from repository, history, logs, and shared infrastructure.
- [ ] Resilience drills pass and results are documented.
- [ ] Public communications clearly label this as a valueless testnet.

**Until every required item is verified, GSC must be described as a development project preparing a testnet, not as an active public blockchain.**
