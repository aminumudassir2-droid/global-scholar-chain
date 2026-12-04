# GLOBAL SCHOLAR CHAIN (GSC)

**Trust in Knowledge. Verified Across the World.**

GSC is an early-stage project exploring a neutral global platform for reviewing evidence of scholars' qualifications and helping educators share knowledge through sustainable digital opportunities.

## Project status

This repository currently contains the first public website scaffold and product/security foundation documents. It is not yet a production verification authority, payment platform, blockchain network, or registered company.

## Product principles

- Public credential checks are free.
- Verification status cannot be purchased.
- GSC does not decide theological truth or rank religions.
- Private identity documents, bank details and learner data stay off-chain.
- Creator fees and payouts must be transparent.
- Appeals, corrections and revocations must have due process.

## Technology direction

- Next.js and TypeScript for the web application
- Supabase PostgreSQL, Auth and private Storage for application data
- Vercel for web hosting
- Cosmos SDK and CometBFT as a candidate foundation for a later dedicated GSC blockchain prototype

The blockchain is a later engineering workstream. The first product stages use a conventional database and append-only audit events while the privacy, governance and credential model are validated.

## Local development

Requirements: Node.js 20.9 or later and npm.

```bash
npm install
npm run dev
```

Open http://localhost:3000.

## Documentation

- [Product foundation](docs/PRODUCT_FOUNDATION.md)
- [Security and privacy baseline](docs/SECURITY_AND_PRIVACY.md)
- [GSC blockchain architecture and phased plan](docs/GSC_BLOCKCHAIN_ARCHITECTURE.md)
- [GSC chain prototype workspace](chain/README.md)

## Contributions

The project is at an early foundation stage. Please open an issue before proposing major architectural or governance changes.
