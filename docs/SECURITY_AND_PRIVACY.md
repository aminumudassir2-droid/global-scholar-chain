# GSC Security and Privacy Baseline

This document is a starting engineering policy, not a completed security audit.

## Data classification

- Public: scholar display name, public biography, public credentials selected for publication, verification status and public audit references.
- Private: email, phone, identity evidence, private correspondence, unpublished course drafts and reviewer notes.
- Restricted: identity documents, bank and payout details, authentication secrets, payment-provider credentials and security logs.

## Storage rules

- Never store passwords, API keys, payment secrets, bank details or raw identity documents on-chain.
- Keep private files in private object storage; use short-lived signed access URLs and least-privilege policies.
- Store only the minimum necessary public proof on a blockchain, after privacy review.
- Hashing personal data does not automatically make it anonymous. Do not publish hashes of predictable personal information without a threat assessment.
- Define retention, deletion, correction and legal-hold procedures before collecting sensitive data.

## Application security

- Enforce authorization on the server and in database row-level security policies.
- Use least privilege for service keys and never expose service-role secrets in browser code.
- Validate and normalize all user input on the server.
- Rate-limit authentication, credential submission, search and payment-related endpoints.
- Use secure session handling, CSRF protections where applicable, and strict security headers.
- Record security-relevant actions in tamper-evident audit logs without copying sensitive payloads into logs.
- Require multi-factor authentication for privileged reviewers and administrators when supported.

## Payments

- Use a reputable, appropriately licensed payment provider.
- Do not store raw card data.
- Verify payment webhooks using provider signatures and idempotency keys.
- Keep an auditable internal ledger; reconcile provider settlements and refunds.
- Separate donations, sales, refunds, chargebacks, fees and payouts.
- Do not enable crypto custody or token issuance in the MVP.

## Verification integrity

- Record who reviewed evidence, what policy was applied, the decision, timestamp and appeal outcome.
- Use multiple reviewers for high-impact or disputed cases.
- Provide correction, appeal, suspension and revocation processes.
- Never allow payment to influence credential decisions.

## Release gates

No production handling of identity documents or payouts until threat modelling, access-control tests, privacy review, payment reconciliation tests and an independent security review have been completed.
