# GSC Public Testnet Launch Runbook

## Current status

The repository has a CI-tested four-validator local development network. This is not a public testnet: the nodes run on one CI machine and their addresses are not reachable by independent internet operators.

Do not describe GSC as publicly launched until independent nodes on separate internet hosts are connected, share the same genesis and chain ID, and continuously commit blocks.

## Launch gates

Complete these gates in order:

1. **Protocol readiness**
   - Complete and test fee routing, community-fund accounting, emission limits, genesis validation, and transaction end-to-end tests.
   - Review the genesis supply and allocations. The current scaffold config contains development-only accounts, faucet settings, and placeholder `token` balances; it must not be used as public-testnet genesis.
   - Freeze a release commit and publish its source revision and binary checksums.
2. **Public testnet genesis**
   - Choose a unique testnet chain ID and a genesis time.
   - Create a single reviewed genesis file with the approved testnet parameters and initial balances.
   - Collect validator consensus **public keys only** before genesis is finalized.
   - Each validator operator generates and keeps their own consensus private key on their own machine. Never send private keys or mnemonics to the project founder or commit them to GitHub.
3. **Independent infrastructure**
   - Run at least four validators on separate, independently controlled internet hosts for the initial fault-tolerance target.
   - Each operator must control their own host, signing key, backups, and uptime.
   - Arrange at least one public seed node and public RPC endpoints. Publish node IDs and public P2P addresses after verification.
4. **P2P and service security**
   - Configure CometBFT P2P listening on the public interface and advertise the real public address.
   - Set seed and persistent-peer addresses using verified `nodeID@host:26656` values.
   - Keep CometBFT RPC, gRPC, REST, profiling, and admin endpoints private or behind properly secured reverse proxies; do not expose validator signing material.
   - Open only required ports. Use firewall rules, monitoring, disk alerts, time synchronization, and tested backups.
5. **Launch verification**
   - Verify every validator reports the same chain ID and genesis hash.
   - Verify peer connectivity and committed block height increases on independent hosts.
   - Test a funded testnet transfer, fee collection, validator rewards, and community-fund accounting.
   - Publish a status page, genesis download, binary checksums, chain ID, seed list, RPC endpoints, and operator instructions.

## CometBFT peer configuration template

Replace placeholders only with verified public values:

```toml
[p2p]
laddr = "tcp://0.0.0.0:26656"
external_address = "<PUBLIC_IP_OR_DNS>:26656"
seeds = "<SEED_NODE_ID>@<SEED_HOST>:26656"
persistent_peers = "<PEER_NODE_ID>@<PEER_HOST>:26656"
addr_book_strict = true
pex = true

[rpc]
# Keep RPC bound to localhost unless a secured reverse proxy is configured.
laddr = "tcp://127.0.0.1:26657"
```

Do not copy placeholder values into a live configuration. CometBFT peer addresses use node IDs and reachable host:port values; a local-only address such as 127.0.0.1 is not a public peer address.

## Infrastructure required from operators

- Public host/IP or DNS name and reachable P2P port (normally TCP 26656).
- Operator-generated consensus public key and node ID.
- Host availability, storage, bandwidth, firewall, and monitoring.
- A separate secured RPC provider for public clients.

## Safety boundary

This runbook does not deploy nodes, create validator keys, or launch a network. A public network requires real hosts and independent operators. Never request or share a validator private key, mnemonic, SSH private key, or cloud root password in chat or GitHub.
