package types

import "cosmossdk.io/errors"

// x/credential module sentinel errors.
var (
	ErrInvalidSigner = errors.Register(ModuleName, 1100, "expected governance authority as signer")
	ErrInvalidIssuerID = errors.Register(ModuleName, 1101, "invalid issuer identifier")
	ErrUnauthorizedIssuer = errors.Register(ModuleName, 1102, "signer is not authorized for this issuer")
	ErrInvalidCredentialRef = errors.Register(ModuleName, 1103, "credential reference must be 32-byte hexadecimal")
	ErrInvalidEvidenceHash = errors.Register(ModuleName, 1104, "evidence hash must be 32-byte hexadecimal")
	ErrCredentialExists = errors.Register(ModuleName, 1105, "credential reference has already been attested")
	ErrIssuerAlreadyRegistered = errors.Register(ModuleName, 1106, "issuer identifier is already registered")
)
