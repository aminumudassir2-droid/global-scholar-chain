# GSC Security Policy

## Reporting a vulnerability

Please do not publish exploitable vulnerabilities, private keys, credentials, personal data, or detailed attack instructions in public issues or discussions.

Use GitHub's private vulnerability reporting feature for this repository if it is enabled. Otherwise, contact the repository owner through a verified private channel listed on the official GSC website. Include:
- A concise description and affected component/version.
- Reproduction steps in a test environment.
- Potential impact and any suggested mitigation.
- Your preferred public credit name, if you want attribution.

Do not include real user data, production secrets, or funds in a proof of concept.

## Scope and response

The project is currently under development. No response-time or remediation SLA is promised. Reports will be assessed for validity, severity, affected versions, and safe disclosure timing.

Do not test against systems you do not own or have explicit permission to assess. Do not disrupt the network, access other users' data, or attempt to move funds.

## Key management

Never send private keys, seed phrases, validator signing keys, passwords, API tokens, or recovery codes in a report, issue, pull request, email, or chat. If a credential may have been exposed, revoke or rotate it immediately and investigate its use.

## Security status

A public repository, passing unit tests, or a successful local testnet run is not a security audit. Mainnet readiness requires independent review, multi-validator testing, operational monitoring, and documented incident recovery.
