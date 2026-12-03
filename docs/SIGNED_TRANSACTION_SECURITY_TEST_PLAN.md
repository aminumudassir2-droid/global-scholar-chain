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
