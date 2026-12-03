# GSC Signed Transaction Security Test Plan

## Purpose

Prove that credential messages are authorized by the signer of a real Cosmos SDK transaction, not merely by fields supplied in a message body.

The keeper unit tests currently call the message server directly. Those tests verify business rules, but they bypass transaction decoding, signer extraction, signature verification, and the SDK ante handler. They are not proof that a signed transaction is secure.

## Required end-to-end cases

Run these against the real application transaction pipeline with ephemeral test-only keys and an isolated in-memory application. Never use a founder's wallet, mnemonic, validator key, or production secret in tests.

### Issuer registration

1. A transaction signed by the configured governance authority is accepted by the SDK authentication/authorization path, subject to the chain's governance execution model.
2. A transaction whose message says the authority is the governance module address but is signed by an unrelated account is rejected before the message handler can register an issuer.
3. A transaction with a malformed authority address is rejected.
4. A second registration for an existing issuer ID is rejected and cannot replace the first signer.

### Credential attestation

1. A transaction signed by the registered issuer account, with creator equal to that account, is accepted.
2. A transaction signed by another account while the message's creator names the registered issuer is rejected before state changes.
3. A transaction signed by the registered issuer while the message's creator names a different account is rejected.
4. An unregistered issuer is rejected.
5. A duplicate credential reference is rejected.
6. A malformed evidence hash is rejected.

## Signer metadata requirements

The protobuf schema declares:
- MsgRegisterIssuer signer field: authority
- MsgAttestCredential signer field: creator
- MsgUpdateParams signer field: authority

Any schema change to these annotations must regenerate the protobuf artifacts and rerun the generated-chain CI.

## Current verification status

- Keeper-level registration and attestation tests cover the business-rule cases.
- Generated Cosmos application compilation and local single-validator block production have passed in CI.
- The above signed-transaction integration matrix is NOT yet verified. Direct message-server unit tests do not exercise signatures or the ante handler.
- GSC must not be described as security-audited, production-ready, or ready for a public mainnet until the real transaction-pipeline tests and an independent security review are complete.

## Acceptance criteria

The integration suite must demonstrate that unauthorized signatures fail before keeper state changes, while correctly signed authorized transactions succeed. Tests must inspect state after every rejected transaction to prove that no issuer or credential record was written.

## Governance authority execution model

The configured governance authority is the governance module account by default. It is not an ordinary user wallet and must not be treated as a key that a founder can sign with.

Issuer registration must be exercised through the chain's supported governance execution path (for example, an approved governance proposal carrying MsgRegisterIssuer), if that is how the configured SDK version authorizes module-account authority messages. Do not create or distribute a private key for the governance module account.

The test suite must separately prove that an ordinary account cannot impersonate the governance module account by putting its address in MsgRegisterIssuer.authority. The message's declared signer metadata and SDK transaction authentication must reject that attempt before state changes.

Credential attestation is different: the registered institution signer is an ordinary account and must submit a normal transaction signed by its own test key.

## Cosmos SDK v0.55 governance behavior confirmed

The GSC application pins Cosmos SDK v0.55.0. In that SDK version, the governance keeper's proposal submission path checks every embedded proposal message with `GetMsgV1Signers` and requires the governance module account to be the **only** signer. It also requires a registered message-service handler for the message.

Therefore the intended issuer-registration flow is:

1. An ordinary proposer submits a governance proposal containing `MsgRegisterIssuer`. The proposer signs the outer proposal transaction with their own wallet.
2. The proposal message declares `authority` as its signer, and that address must resolve to the governance module account.
3. Governance processes the proposal and, if approved, executes the embedded message through the governance execution path. No private key is created for the governance module account.
4. A normal direct transaction attempting to submit `MsgRegisterIssuer` from an unrelated wallet must fail SDK signer authentication; merely placing the governance module address in the message body does not give that wallet governance authority.

The integration test must cover both sides of this boundary:
- **Direct transaction rejection:** ordinary ephemeral wallet signs a direct `MsgRegisterIssuer` transaction while the message names the governance module address. Assert transaction rejection and assert the issuer registry remains unchanged.
- **Governance proposal acceptance/execution:** ordinary ephemeral proposer signs a proposal containing the same `MsgRegisterIssuer` message; test the proposal approval/execution path using the SDK's governance keeper/module. Assert that the issuer registry changes only after successful governance execution.
- **Institution attestation:** after registration, the institution's ephemeral wallet signs a normal `MsgAttestCredential` transaction. Assert success. A different ephemeral wallet must fail even if it copies the institution address into the message body.

This SDK-specific behavior was checked against the pinned v0.55.0 governance keeper implementation. It is an implementation constraint for the tests, not evidence that GSC's end-to-end tests have already passed.


## Implemented SDK ante authentication checks (2026-12-03)

The GSC application now installs the Cosmos SDK standard ante handler during app construction, before the BaseApp is loaded/sealed. This ensures transaction authentication and signature verification run before credential message handlers can execute.

Added `chain/real/app/credential_tx_authentication_test.go` with ephemeral test-only secp256k1 keys and the SDK CheckTx ante pipeline:

- A transaction signed by the registered institution wallet passes SDK authentication.
- A different wallet cannot claim the institution's `creator` address; the ante pipeline rejects the mismatched public key.
- An ordinary wallet cannot submit `MsgRegisterIssuer` by claiming the governance module account as its signer.
- The test does not create or distribute any production private keys.

The tests use CheckTx because Cosmos SDK v0.55 deliberately skips cryptographic signature verification in simulation mode, and CheckTx runs ante authentication without executing message handlers. Credential state-transition behavior remains covered by keeper tests.

**Still outstanding:** a complete governance proposal lifecycle test proving that a proposer can submit a proposal containing `MsgRegisterIssuer`, validators can vote, and the issuer registration is executed only after proposal approval. These tests do not yet establish a public testnet or mainnet.
