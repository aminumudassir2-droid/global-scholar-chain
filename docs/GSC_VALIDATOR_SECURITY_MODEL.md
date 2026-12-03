# GSC Validator Security Model

Status: design baseline for the GSC prototype. This document is not a claim that the public mainnet is deployed or independently audited.

## 1. Security goals

- No single validator can finalize an invalid state transition or rewrite a committed block by acting alone.
- A validator operator cannot spend a user's account funds merely because it operates a validator.
- Validator and account signing keys must be separate.
- Consensus power must be distributed across independent operators and organizations.
- Protocol upgrades and governance changes must follow explicit, publicly reviewable rules.
- The network must fail safely when consensus safety assumptions are not met.

## 2. Consensus model

The prototype uses Cosmos SDK with CometBFT. CometBFT is a Byzantine Fault Tolerant (BFT) consensus engine. Validators vote on proposed blocks using voting power.

The core safety assumptions must be stated accurately:

- A block is committed when more than two-thirds of the active validator voting power precommits it.
- CometBFT's safety guarantees rely on less than one-third of total voting power being Byzantine.
- If one-third or more of voting power is faulty or unavailable, the chain may halt or lose liveness.
- If an adversary controls more than two-thirds of voting power, the adversary may be able to control consensus. Decentralization and stake distribution are therefore essential; the protocol cannot promise safety against arbitrary supermajority collusion.

A validator is not one equal vote by default. In Proof of Stake, consensus voting power is derived from bonded stake and the chain's staking rules. GSC must monitor concentration by operator and by beneficial owner where that can be established.

## 3. Separation of keys and authority

Keep these credentials separate:

1. User account keys: authorize that user's transactions.
2. Validator consensus key: signs consensus votes for one validator.
3. Validator operator/account key: manages validator operations and staking actions.
4. Governance authority: submits or executes only the governance actions allowed by the on-chain governance rules.
5. Software release/upgrade keys: control publishing and coordinating software releases, not user funds.

A validator consensus key must never be treated as authority to spend user funds. Message handlers must enforce authorization, and the standard Cosmos SDK ante handler must verify transaction signatures before message execution.

No hidden founder-only mint, confiscation, arbitrary balance-editing, or unilateral upgrade key should be introduced.

## 4. Validator admission and decentralization

Before public mainnet:

- Publish validator requirements, commission rules, minimum self-delegation, unbonding period, and slashing conditions.
- Start with multiple independently operated validators; do not represent a single-machine local testnet as decentralized.
- Avoid concentrating most voting power with the founder, one organization, one hosting provider, or one geographic region.
- Publish validator identities, consensus public keys, voting power, uptime, and slashing events through a public explorer.
- Test validator onboarding, key rotation, downtime, double-sign evidence handling, and recovery procedures.

The initial validator count and stake thresholds must be selected only after load, security, governance, and operational testing. They should not be invented just to make the network appear decentralized.

## 5. Slashing and accountability

Use the Cosmos SDK staking/slashing mechanisms only with carefully reviewed chain parameters.

- Downtime penalties should be proportionate and documented.
- Double-sign evidence should be handled according to the chain's configured evidence rules.
- Slashing does not detect every form of malicious behavior and is not a substitute for consensus safety.
- Operators must have secure backups and documented key-rotation procedures.

## 6. Governance and upgrades

- Governance proposals, voting periods, quorum, thresholds, and deposit rules must be public.
- No single founder or validator should be able to pass a governance proposal alone.
- Software upgrades should have public release notes, reproducible builds where practical, independent review, and a coordinated upgrade plan.
- A multisig can protect off-chain release coordination, but it must not be an undisclosed backdoor that can move user funds or rewrite chain state.
- Emergency procedures must be documented and narrowly scoped; avoid hidden unilateral pause or confiscation powers.

## 7. User-fund protection

- A validator cannot spend a user's funds without the user's valid account authorization.
- Keep private identity documents, passwords, recovery secrets, and other sensitive personal data off-chain.
- Wallet software must protect seed phrases and private keys; a compromised user key can still result in loss of that user's funds.
- Review every module's message authorization, bank permissions, module-account permissions, and upgrade path before mainnet.

## 8. Required security tests before mainnet

1. A valid account signature is accepted.
2. A transaction with a missing, malformed, or invalid signature is rejected by the ante handler.
3. An unrelated account cannot register an issuer or attest for a registered issuer.
4. A registered issuer can attest only for its own issuer identity.
5. A validator consensus key cannot authorize an ordinary user's bank transfer.
6. A single validator cannot commit a block without the required voting power.
7. The network's behavior is tested when one-third or more voting power is unavailable or Byzantine.
8. Governance and upgrade permissions are tested against single-actor control.
9. Multi-validator testnets are exercised under node restarts, network partitions, and key rotation.

## 9. Current implementation status

The repository contains a Cosmos SDK application using CometBFT, a standard Cosmos SDK ante handler configured with the transaction sign-mode handler, and credential-module authorization checks with unit tests.

Those are useful foundations, but they do not yet prove that GSC is a secure decentralized public network. The next engineering work is to add end-to-end signed transaction tests through the actual ante handler, then test a multi-validator network and review staking, slashing, governance, genesis, and upgrade configuration.

A successful local single-validator test is a prototype milestone, not public-mainnet readiness.
