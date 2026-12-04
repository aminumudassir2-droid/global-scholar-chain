# GSC Real Chain Status

The generated Cosmos SDK application is built with CometBFT and has passed a local
single-validator block-production smoke test.

## Credential attestation milestone

The credential module now has:
- persistent collections for opaque credential proof records and issuer signer registrations;
- governance-authority checks for registering an issuer signer;
- strict 32-byte hexadecimal validation for credential references and evidence hashes;
- issuer signer authorization before an attestation is accepted;
- duplicate credential-reference rejection;
- privacy-minimal proof records containing only the opaque reference, issuer ID, evidence hash, and status.

This is still a development milestone. The issuer-registration governance transaction,
public query API, multi-validator testnet, independent validator operators, and security
review are not yet complete. Do not use real personal records or production credentials
on this development chain.
