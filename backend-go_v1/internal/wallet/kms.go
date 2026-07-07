package wallet

import "context"

// KMSClient abstracts envelope-encryption of view keys. The concrete provider
// (cloud KMS, HashiCorp Vault, etc.) is not yet chosen — see docs/DECISIONS.md
// D6. All wallet code that needs encryption/decryption must depend on this
// interface, never on a concrete provider, so the provider can be swapped in
// without touching callers.
type KMSClient interface {
	// Encrypt encrypts plaintext and returns the ciphertext envelope. The
	// keyID identifies which KMS key to use for wrapping.
	Encrypt(ctx context.Context, keyID string, plaintext []byte) (ciphertext []byte, err error)

	// Decrypt decrypts a ciphertext envelope produced by Encrypt and returns
	// the original plaintext.
	Decrypt(ctx context.Context, keyID string, ciphertext []byte) (plaintext []byte, err error)
}
