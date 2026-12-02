# Credential lifecycle domain model

This package is the first local, deterministic domain-model prototype for GSC credential lifecycle transitions.

It currently models attestation, revocation, supersession, duplicate event rejection, and read-only record retrieval. It uses in-memory state and a boolean authorization placeholder for unit tests.

**This is not yet a Cosmos SDK module and is not connected to CometBFT.** Before a network prototype, replace the authorization placeholder with authenticated SDK message signer and issuer-role checks, replace maps with SDK persistent collections, add generated protobuf/service wiring, and test determinism against the pinned SDK release.

Run tests from this directory with:

    go test ./...

No real scholar records or personal information belong in these tests.
