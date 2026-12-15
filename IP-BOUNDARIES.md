# GSC Hybrid Architecture & Intellectual-Property Boundaries

## Purpose

GSC uses a hybrid publication model: public materials support transparency, independent verification, interoperability, and community review; confidential implementation and operational materials remain in access-controlled private repositories and systems.

This document describes the intended boundary. It does not claim that any code already published in a public Git history has become secret.

## Public by design

Publish only after review and removal of secrets and personal data:

- Protocol specifications, transaction formats, public API documentation, and public network parameters.
- Public explorer and read-only verification interfaces.
- Reproducible build instructions and security advisories.
- Validator onboarding documentation and the minimum client code required for independent network participation.
- Public token supply, issuance, governance, and consensus rules needed for independent verification.
- Audits, test results, release notes, and documented limitations.

A decentralized network must not depend on undisclosed consensus rules or a privileged hidden validator implementation. Validators must be able to independently verify the rules they enforce.

## Private by design

Keep in a separate private repository or restricted system, only where secrecy is technically and ethically appropriate:

- Unreleased product concepts, proprietary user-experience logic, private commercial integrations, and internal business workflows.
- Internal admin dashboards and operational automation that do not determine consensus validity.
- Private deployment manifests, infrastructure inventories, incident runbooks, and non-public service configuration.
- Unreleased research, internal test data, and confidential partner materials.
- Secrets, credentials, signing keys, seed phrases, private keys, access tokens, and recovery codes. These belong in a secrets manager or secure offline storage, never in Git—even a private repository.

Do not hide consensus-critical logic, validator rules, issuance rules, or security assumptions if doing so prevents users and validators from independently checking the chain.

## Repository separation

1. Keep this repository for reviewed public materials only.
2. Create a separate private repository for proprietary application services and internal tools.
3. Keep production secrets outside both repositories (cloud secret manager / encrypted offline backup).
4. Use separate credentials and least-privilege access for CI, deployment, validators, and developers.
5. Publish only reviewed interfaces or specifications between private services and public components.
6. Do not copy private files into this public repository or its release artifacts.

## Existing-public-history warning

This repository is currently public. Moving a file, deleting it, or adding it to .gitignore does not erase earlier copies from Git history, forks, clones, caches, releases, or backups. If a secret was ever committed, rotate/revoke it immediately; history rewriting alone is not a substitute. If proprietary source has already been published, treat it as disclosed and obtain legal advice before relying on confidentiality.

## Contribution and licensing policy

- No general open-source license is granted by this repository unless an explicit license file or file-level notice says otherwise.
- Do not add a permissive or copyleft license without the owner's deliberate decision.
- Before accepting outside contributions, use a written contributor agreement or a clearly defined inbound=outbound licensing policy reviewed for the relevant jurisdiction.
- Keep an authorship and contribution record.
- Do not claim exclusive ownership of third-party or contributor code where rights have not been assigned or licensed.

## Release gate

Before each public commit or release, check for:
- .env files, private keys, seed phrases, tokens, passwords, certificates, and cloud credentials.
- Personal data, private customer records, and confidential partner information.
- Proprietary modules or internal-only deployment files.
- Third-party code and assets without compatible permissions.
- Accurate license, attribution, and copyright notices.

A successful automated scan is not proof that a release is safe. A human review is still required.
