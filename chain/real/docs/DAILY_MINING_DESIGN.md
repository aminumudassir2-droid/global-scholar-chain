# GSC Daily Mining — Consensus Module Design

Status: design foundation only. This file does not enable mining, alter genesis, or authorize issuance.

## Existing supply constraints
- Chain ID: gsc-testnet-1.
- Base denomination: ugsc (100,000,000 ugsc = 1 GSC).
- Maximum supply: 21,000,000 GSC.
- Existing gscemission module has an approved testnet validator schedule and a 10,500,000 GSC validator reserve.
- Daily mining rewards must not silently consume the validator reserve or bypass the emission supply cap.

## Required consensus behavior
- StartMining(address): create one active cycle per address; reject duplicate active cycles.
- ClaimMiningReward(address): only succeed after the protocol-defined 24-hour interval; atomically mark cycle claimed and pay from an explicitly authorized mining allocation.
- QueryMiningState(address): return active cycle, start/end time or height, claimability, total claimed and next eligible time.
- QueryMiningParams: return cycle duration, reward schedule, pool remaining and enabled status.
- Enforce all timing and replay rules in consensus state, never from client timestamps.
- Check the global bank supply cap before every payout.
- Keep a deterministic history or event trail sufficient for wallet activity display.

## Decisions required before implementation
1. Mining reward funding source and maximum allocation. The existing 10.5m GSC reserve is documented as validator reserve and is not assumed to be available for daily mining.
2. Reward formula: fixed amount, epoch-based schedule, or another approved emission rule. No amount is assumed.
3. Whether one cycle is exactly 24 hours by block time or a specified number of blocks, accounting for block-time variance.
4. Testnet activation and migration/genesis procedure.

## Security and test requirements
- Duplicate start and duplicate claim tests.
- Early claim and replay tests.
- Concurrent claim tests.
- Reserve exhaustion and maximum-supply tests.
- Export/import and deterministic state tests.
- Testnet-only rollout before any mainnet proposal.
