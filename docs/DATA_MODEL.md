# GSC Data Model — Draft 0.1

This document defines a reviewable first data model. It is a design proposal, not a deployed database schema. No production credentials or personal documents belong in this repository.

## Design rules

- A public verification check must remain free and must not depend on a payment.
- A credential record describes evidence submitted for review; it is not proof that the claim is true until an authorized review process records a decision.
- GSC verifies the provenance and status of evidence. It does not judge theological truth, religious authority, or the correctness of a teaching.
- Keep identity documents, certificate scans, contact details, payment details, and private reviewer notes off-chain.
- Store uploaded evidence in private object storage. Database rows hold metadata and protected storage references, not public file URLs.
- Use immutable or append-only audit events for important status changes. Corrections should create new events rather than silently rewriting history.
- Use UUID primary keys, UTC timestamps, explicit status values, and least-privilege access.

## MVP entities

### 1. profiles

One application profile per authenticated account.

Suggested fields:
- `id` UUID, primary key and foreign key to the auth user
- `display_name` text
- `avatar_path` nullable text, private/public handling decided separately
- `account_type` enum: `learner`, `scholar`, `institution_representative`
- `public_bio` nullable text
- `created_at`, `updated_at` timestamptz

Do not store passwords in this table. Authentication credentials belong to the identity provider.

### 2. institutions

A registry of educational or credential-issuing institutions.

Suggested fields:
- `id` UUID primary key
- `official_name` text
- `country_code` text (ISO 3166-1 alpha-2)
- `website_url` nullable text
- `public_contact_url` nullable text
- `registry_status` enum: `unreviewed`, `listed`, `under_review`, `suspended`, `retired`
- `created_at`, `updated_at` timestamptz

Listing an institution must not imply blanket endorsement of every credential it issues.

### 3. scholar_credentials

A scholar-submitted credential claim and its evidence metadata.

Suggested fields:
- `id` UUID primary key
- `scholar_id` UUID references profiles
- `institution_id` nullable UUID references institutions
- `qualification_title` text
- `field_of_study` nullable text
- `award_date` nullable date
- `evidence_storage_path` protected text
- `public_reference` nullable text, only if safe and approved for public display
- `verification_status` enum: `draft`, `submitted`, `in_review`, `verified`, `unable_to_verify`, `rejected`, `revoked`
- `submitted_at`, `created_at`, `updated_at` timestamptz

A status of `unable_to_verify` means evidence could not be independently confirmed; it must not be presented as proof of fraud.

### 4. verification_reviews

A review decision made by an authorized reviewer or institution contact.

Suggested fields:
- `id` UUID primary key
- `credential_id` UUID references scholar_credentials
- `reviewer_id` UUID references profiles or a dedicated staff identity
- `review_outcome` enum: `verified`, `unable_to_verify`, `rejected`, `needs_more_information`
- `reason_code` text
- `private_notes` text, reviewer-only
- `decided_at` timestamptz

A review must record who made the decision and when. Public explanations should be separate from private notes.

### 5. audit_events

Append-only record of material changes.

Suggested fields:
- `id` UUID primary key
- `actor_id` nullable UUID
- `entity_type` text
- `entity_id` UUID
- `event_type` text
- `previous_status` nullable text
- `new_status` nullable text
- `reason_code` nullable text
- `created_at` timestamptz

Do not put certificate contents, identity data, private notes, or payment information in audit payloads. If tamper-evident hashes are later added, assess metadata leakage and linkability before publishing them.

## Access-control outline

| Data | Scholar | Public visitor | Reviewer | Institution contact |
|---|---|---|---|---|
| Own profile | Read/update allowed fields | Approved public fields only | As needed for review | As needed for assigned cases |
| Credential evidence files | Own submissions only | No access | Assigned cases only | Explicitly assigned cases only |
| Credential public status | Own records | Free read of approved public fields | Review access | Assigned institution scope |
| Private review notes | No | No | Assigned cases only | No, unless explicitly authorized |
| Audit history | Limited own history | Public-safe events only | Authorized scope | Authorized scope |

These are intended product rules. They must be enforced with database policies and private storage policies, not only hidden UI elements.

## Workflow

1. Scholar creates a draft credential and uploads evidence to private storage.
2. Scholar submits the credential; the record becomes `submitted`.
3. The system assigns an authorized reviewer and records the assignment.
4. Reviewer records an outcome and reason. More information may be requested.
5. The public directory exposes only approved, explicitly public fields and the current status.
6. A scholar may request an appeal or correction. A separate authorized reviewer handles the appeal.
7. Revocation or correction creates a new audit event with a reason and timestamp.

## Before writing SQL or enabling production access

- Confirm the legal entity and operational roles responsible for verification.
- Define reviewer appointment, conflict-of-interest, appeal, correction, and revocation procedures.
- Decide which credential fields are public and obtain informed consent.
- Define document retention and deletion schedules by jurisdiction.
- Implement and test row-level security for every table.
- Implement private storage policies and test access using separate scholar, reviewer, institution, and anonymous accounts.
- Add rate limits and abuse controls to public verification endpoints.
- Review the design for data-protection obligations in launch jurisdictions.

## Deliberately out of scope for this draft

This first model does not yet define courses, memberships, orders, payouts, donations, consultation bookings, crypto payments, or blockchain state. Those should be added after the verification workflow, privacy boundaries, and fiat payment provider are selected.
