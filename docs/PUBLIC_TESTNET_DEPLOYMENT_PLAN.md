# GSC Public Testnet Deployment Plan — v1

**Status:** Operational plan only. This document does not mean a public network is deployed or reachable. No mainnet, public token sale, exchange listing, or real-value coin is authorized.

## 1. Current verified project position

- The repository contains a Cosmos SDK application and a CometBFT-backed node executable at `chain/real/cmd/reald`.
- Earlier repository CI evidence recorded a successful local one-validator block-production test. This is development evidence, not proof of a currently running public network.
- The current application still includes the standard Cosmos SDK mint module and a default staking denomination/configuration. These are not yet reconciled with the approved GSC fixed-supply tokenomics. Do not launch a public token network using the current default genesis.
- No public validator fleet, public genesis, persistent production infrastructure, public RPC endpoint, or public testnet has been verified.

## 2. Public testnet architecture

The first internet-reachable testnet must be explicitly labelled **GSC Public Testnet** and use valueless test coins only.

Minimum topology:
- Four independently operated validator nodes, each on a separate host and under separate operator/key control. Four validators allow the network to continue with one Byzantine validator under the usual 3f+1 BFT assumption, provided the remaining validators can communicate and remain healthy.
- At least two additional non-validator full nodes for public query access, monitoring, and resilience.
- A separately hosted public RPC/API gateway. Do not expose validator signing nodes as the public RPC service.
- Independent backups, monitoring, alerting, and documented incident contacts.

A four-validator testnet is a minimum controlled test environment, not proof of broad decentralization. Publish the operator identities and disclose any shared ownership, hosting, or infrastructure dependencies.

## 3. Network services and exposure policy

| Service | Default port | Exposure |
|---|---:|---|
| CometBFT P2P | 26656/TCP | Publicly reachable on validator/full nodes |
| CometBFT RPC | 26657/TCP | Private on validator nodes; public only through a hardened read-only gateway |
| Cosmos REST API | 1317/TCP | Optional; expose through gateway with rate limits |
| Cosmos gRPC | 9090/TCP | Private by default; selectively expose through gateway if needed |
| Prometheus metrics | 26660/TCP (if configured) | Monitoring network only; never public without access control |

- Use HTTPS/TLS at the public gateway, request-size limits, rate limits, abuse protection, and health checks.
- Firewall validator hosts: allow P2P from the internet; restrict SSH to operator access; keep RPC, gRPC, metrics, and admin interfaces private.
- Do not place validator private keys, node operator keys, seed phrases, or signing secrets in GitHub, CI variables, public environment files, or shared chat.
- Use separate keys for validator consensus signing, node identity, and operator access. Prefer a remote signer or hardware-backed key custody where practical.
- Never run two active validator instances with the same consensus key. This can cause double-signing and slashing.

## 4. Deployment gates — complete in order

### Gate A — Application and economics safety
- Reconcile the default Cosmos SDK mint module with the GSC fixed-supply design. The default inflationary mint path must be disabled or replaced by reviewed GSC emission logic before any GSC coin genesis is created.
- Implement and test the 21,000,000 GSC hard cap, allocation accounting, integer-only emission, and approved 80/20 transaction fee routing.
- Finalize validator/delegator reward formula, commission bounds and update delay, validator minimum self-bond, unbonding, downtime, jail, slashing, and governance parameters.
- Replace template values such as `stake`, `token`, Alice/Bob accounts, and sample validators with an explicit testnet genesis configuration.
- Verify genesis supply accounting and ensure no real-value balances or private information are present.

### Gate B — Reproducible node release
- Pin Go, Cosmos SDK, CometBFT, protobuf, and build-tool versions.
- Build the node from a tagged commit in CI and publish checksums and reproducible build instructions.
- Run unit, integration, fuzz, deterministic replay, restart, upgrade, and multi-validator tests.
- Publish a versioned testnet binary/container image only after CI passes.

### Gate C — Four-operator testnet
- Recruit and verify at least four independent testnet operators.
- Generate each validator's keys independently on its own host; exchange only public consensus/node information.
- Create one canonical genesis file and verify its checksum out-of-band with every operator.
- Configure persistent peers/seeds, P2P firewall rules, time synchronization, monitoring, backups, and restart procedures.
- Start all validators at the agreed launch height and verify they commit the same block height and app hash.

### Gate D — Public internet access
- Publish chain ID, genesis download, binary checksum, seed/persistent-peer instructions, public RPC, REST/gRPC endpoints (if enabled), explorer/query instructions, faucet policy for valueless test coins, and status page.
- Run external connection tests from networks outside the validator hosts.
- Monitor peer count, block height, consensus health, disk, memory, CPU, RPC latency, and missed blocks.
- Test node loss, network partition, malicious transactions, validator key rotation, software upgrade, and recovery before inviting general users.

### Gate E — Mainnet decision
Mainnet is a separate decision requiring completed security audit, legal/regulatory review, independent validator operations, incident response, governance, public documentation, and explicit owner approval. Passing public testnet does not automatically authorize mainnet.

## 5. Launch acceptance checklist

- [ ] Four independent validators are online and producing blocks.
- [ ] At least two non-validator full nodes sync and catch up after restart.
- [ ] Public RPC works over HTTPS from an external network and does not expose admin methods.
- [ ] All operators report matching chain ID, height, and app hash.
- [ ] Genesis checksum matches the published value.
- [ ] No validator private key or mnemonic exists in repository history, logs, or public infrastructure.
- [ ] No default inflationary mint path can create GSC outside the reviewed fixed emission module.
- [ ] Public faucet distributes valueless test coins only.
- [ ] Monitoring, backups, incident response, and upgrade procedures have been exercised.
- [ ] Public status page clearly says testnet and coins have no monetary value.

## 6. Immediate next engineering tasks

1. Audit the current Cosmos SDK app configuration and remove unsafe template genesis defaults from the release path.
2. Implement the GSC fixed-supply coin module only after the outstanding economic parameters are approved.
3. Add a deterministic four-validator local integration test.
4. Add hardened testnet node configuration templates and automated genesis validation.
5. Prepare infrastructure-as-code and deployment automation for independent operators.

**Important:** A website or a hosted RPC URL alone is not a blockchain network. A real public testnet requires independently operated nodes reaching consensus and serving the same committed state.
