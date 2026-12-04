# GSC Coin — Tokenomics & Security Specification v1.0 (Draft)

Status: Design draft only. This document does not authorize mainnet launch, public sale, exchange listing, or coin minting.

## 1. Confirmed design decisions

- Network: GLOBAL SCHOLAR CHAIN (GSC), based on Cosmos SDK and CometBFT.
- Native coin display name: GSC Coin (working name; ticker/brand availability not legally cleared).
- Maximum supply: 21,000,000 GSC.
- Display precision: 8 decimal places.
- Base denomination: `ugsc`.
- Conversion: 1 GSC = 100,000,000 ugsc.
- Consensus direction: Proof of Stake.
- Validator rewards: fixed-supply emission allocation, not uncapped inflation.
- Founder allocation: 10% (2,100,000 GSC), unlocked at genesis; no cliff and no vesting lock.
- Founder allocation is an ordinary balance and confers no special protocol, governance, minting, confiscation, validator, or upgrade authority.
- Target block time: 5 seconds. This is a consensus target, not a guarantee that every block will arrive exactly five seconds apart.
- Staking reward model: validator rewards are shared between the validator and its delegators according to stake and protocol rules; validator commission must be public and subject to protocol-enforced bounds. Exact split and bounds remain open.
- Treasury custody: 4-of-7 multisig approval, with a 48-hour timelock before an approved treasury transfer can execute. This is a confirmed design requirement; signer identities, independence checks, key rotation, recovery, and emergency procedures remain to be specified.
- Transaction fee split: 80% to the validator/delegator reward pool and 20% to the Community Fund. Fees are transfers of existing coins, not newly minted supply. The exact validator-versus-delegator fee distribution follows the staking reward rules and remains to be specified.

## 2. Confirmed allocation

The project owner approved this allocation table on 3 December 2026:

| Allocation | Share | Amount |
|---|---:|---:|
| Validator reward reserve | 50% | 10,500,000 GSC |
| Community | 20% | 4,200,000 GSC |
| Ecosystem development | 10% | 2,100,000 GSC |
| Treasury | 10% | 2,100,000 GSC |
| Founder genesis allocation | 10% | 2,100,000 GSC |
| Total | 100% | 21,000,000 GSC |

The percentages are allocations within the hard cap, not a requirement to mint the entire maximum supply at genesis. Unissued allocations must be tracked as explicit, non-spendable quotas by protocol state. No allocation may be reassigned without the published governance and upgrade process, and no governance action may raise the 21,000,000 GSC cap.

## 3. Emission design — parameters still under review

Confirmed validator reward reserve: 10,500,000 GSC.

A candidate Bitcoin-inspired schedule is 0.2625 GSC per block for each 20,000,000-block era, with the per-block reward halved at each era boundary. The candidate initial reward is 26,250,000 ugsc per block. At the confirmed five-second target block time, a 20,000,000-block era would take approximately 100,000,000 seconds, or 3.17 years, if blocks average the target time.

The initial reward and 20,000,000-block halving interval remain proposals and are NOT yet approved as final parameters. Before implementation, the project must decide:
- final initial reward and halving interval;
- whether the schedule's integer rounding dust is permanently unissued;
- whether missed/unused rewards remain in the validator reserve;
- exact reward formula among proposer, participating validators, and delegators;
- commission minimum/maximum, maximum change per update, and update delay;
- minimum/maximum validator parameters.

The reward schedule must be proven to stay within the 10,500,000 GSC validator reserve under integer arithmetic. Any remainder that cannot be emitted exactly must remain unissued; it must never cause the hard cap or validator allocation to be exceeded.

At every block, the minting module must enforce both the global cap and remaining validator allocation. Once the reserve is exhausted, block emission becomes zero. Transaction fees are transfers of existing coins and do not increase supply. Of each collected fee, 80% is assigned to the validator/delegator reward pool and 20% to the Community Fund, according to the approved fee split.

## 4. Founder genesis allocation

The 2,100,000 GSC founder allocation is unlocked at genesis and is not subject to vesting. The genesis file must identify the receiving address publicly. The founder controls the corresponding private key; loss or compromise of that key is the founder's responsibility.

This allocation:
- is included in, and never added on top of, the 21,000,000 GSC maximum;
- has no privileged transfer, mint, burn, freeze, confiscation, or upgrade powers;
- does not grant automatic validator voting power beyond ordinary GSC stake actually bonded;
- must be disclosed before public testnet/mainnet and before any public distribution.

## 5. Supply invariants and implementation requirements

All amounts use integer `ugsc`; floating-point arithmetic is prohibited.

The chain must enforce:
1. `total_supply <= 2_100_000_000_000_000 ugsc` (21 million × 10^8).
2. Every mint operation checks the remaining global supply before changing balances.
3. Every allocation mint checks its own remaining allocation.
4. No module, governance proposal, authority account, or upgrade path can bypass the cap during normal operation.
5. Burns reduce total supply and do not replenish an allocation unless a separately specified rule explicitly allows it. Default: burned coins do not restore mint allowance.
6. Genesis validation rejects balances or allocation accounting that exceed the cap or double-count the same coins.
7. No default Cosmos SDK inflationary mint configuration may run alongside GSC's fixed emission logic.
8. State transitions must be deterministic across all validators.

## 6. Wallet, treasury, and authority security

- No administrator can debit arbitrary user accounts or rewrite balances.
- No hidden master key or backdoor.
- User signing keys remain user-controlled.
- Treasury withdrawals must use a 4-of-7 multisig: at least four of seven authorized signers must approve a transaction.
- An approved treasury withdrawal must observe a 48-hour timelock before execution, allowing public monitoring and a defined cancellation response for a detected compromise or invalid transaction.
- The seven signers should be independent, with no single person controlling four keys. Signer selection, proof of independence, secure key storage, rotation, loss recovery, and the precise cancellation/emergency process must be designed and tested before treasury funds are deposited.
- The multisig and timelock must be enforced by the chain or a rigorously verified on-chain custody contract/module, not merely by an informal promise.
- Founder allocation is not a treasury and must not be stored under a protocol-controlled account.
- Emergency controls, if any, must not allow arbitrary coin seizure or cap increases.

## 7. Validator and staking security

- Validators operate with independent keys and infrastructure.
- Validator rewards are shared with delegators according to their eligible stake and the finalized protocol reward formula.
- Validator commission must be publicly visible, bounded by protocol-enforced minimum/maximum limits, and changes must follow a transparent delay/rate limit. Exact numeric limits are still open.
- Define minimum self-bond, unbonding period, redelegation rules, downtime window, jail duration, and slashing fractions before testnet.
- Prevent one operator from registering multiple identities to bypass concentration controls where feasible; disclose that identity/Sybil resistance cannot be guaranteed by protocol alone.
- Test validator key compromise, double-signing, downtime, chain halt, and recovery procedures.
- Staking rewards must be paid only from the defined validator reserve and/or existing transaction fees, never uncapped inflation.

## 8. Governance and upgrades

The planned 67% governance threshold is a genesis default already covered by application tests, but governance parameters, quorum, veto threshold, deposit requirements, voting period, and timelock still require a complete review.

Governance cannot:
- increase the hard cap;
- confiscate user balances;
- rewrite confirmed transactions;
- create privileged founder controls.

A software upgrade can technically change application rules if validators adopt it. Therefore, the cap's protection is a protocol commitment, not a magical guarantee against a coordinated consensus-breaking fork. Upgrade proposals require public review, reproducible builds, security review, and a documented activation height.

## 9. Required tests before coin implementation is accepted

- Maximum-supply boundary and one-unit-over-cap rejection.
- Allocation exhaustion and independent allocation accounting.
- Emission reward at each halving boundary.
- Integer rounding and long-run sum of all rewards.
- Burn behavior and proof that burn does not silently replenish allowance.
- Genesis over-allocation and duplicate-account rejection.
- No inflation module minting outside GSC emission.
- Founder genesis balance is unlocked and ordinary.
- No arbitrary user balance debit or privileged transfer.
- Treasury 4-of-7 approval enforcement, rejection with fewer than four signatures, and 48-hour timelock enforcement.
- Treasury signer rotation, recovery, and cancellation/emergency path tests.
- Validator slashing, jail, unbonding, redelegation, commission bounds/change delay, and reward distribution tests.
- Multi-validator deterministic state and restart/replay tests.
- Fuzz/property tests for all mint and supply transitions.

## 10. Items still open — do not hardcode yet

- Final initial validator reward and halving interval.
- Exact validator/delegator reward formula and numeric commission limits.
- Treasury signer identities, independence process, key rotation/recovery, and emergency cancellation procedure.
- Community Fund share of transaction fees: 20%; validator/delegator reward pool share: 80% (approved).
- Community and ecosystem release schedules.
- Validator minimum self-bond, unbonding, downtime, jail, and slashing parameters.
- Legal/regulatory review for Nigeria and any target jurisdictions.
- External security audit and public testnet results.

No GSC Coin module, denomination, genesis balances, or mainnet minting should be implemented until the open items are reviewed and the specification is explicitly approved.
