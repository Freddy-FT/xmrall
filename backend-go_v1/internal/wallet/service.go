package wallet

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"server_v1/db"
)

// ErrNotFound is returned by Get when the wallet does not exist or belongs to
// a different org. See docs/DECISIONS.md D8: wrong-org access is always 404,
// never 403.
var ErrNotFound = errors.New("wallet not found")

// LWSClient is the narrow interface wallet.Service needs from the LWS client.
type LWSClient interface {
	RegisterAccount(ctx context.Context, address string) error
}

// Service handles Wallet business logic. Callers must go through Service; no
// handler or other package should call the DB query layer directly.
type Service struct {
	q   db.Querier
	kms KMSClient
	lws LWSClient
}

// NewService constructs a wallet.Service. kms must be a non-nil KMSClient
// (pass a stub in tests — the concrete provider is not yet chosen, see
// docs/DECISIONS.md D6).
func NewService(q db.Querier, kms KMSClient, lws LWSClient) *Service {
	return &Service{q: q, kms: kms, lws: lws}
}

// Create encrypts the view key, persists the wallet record, then registers the
// address with LWS for chain scanning. The plaintext view key is never stored.
func (s *Service) Create(ctx context.Context, orgID, address, viewKey string) (db.Wallet, error) {
	encrypted, err := s.kms.Encrypt(ctx, "wallet-view-key", []byte(viewKey))
	if err != nil {
		return db.Wallet{}, fmt.Errorf("wallet.Service.Create: encrypt: %w", err)
	}

	id := "wallet_" + uuid.New().String()
	w, err := s.q.CreateWallet(ctx, db.CreateWalletParams{
		ID:               id,
		OrgID:            orgID,
		Address:          address,
		EncryptedViewKey: string(encrypted),
	})
	if err != nil {
		return db.Wallet{}, fmt.Errorf("wallet.Service.Create: db: %w", err)
	}

	if err := s.lws.RegisterAccount(ctx, address); err != nil {
		return db.Wallet{}, fmt.Errorf("wallet.Service.Create: lws: %w", err)
	}

	return w, nil
}

// Get returns the wallet if it exists and belongs to orgID. Returns ErrNotFound
// for both missing wallets and wrong-org access (D8 — never returns 403).
func (s *Service) Get(ctx context.Context, orgID, walletID string) (db.Wallet, error) {
	w, err := s.q.GetWallet(ctx, walletID)
	if err != nil {
		return db.Wallet{}, ErrNotFound
	}
	if w.OrgID != orgID {
		return db.Wallet{}, ErrNotFound
	}
	return w, nil
}

// ListByOrg returns all wallets owned by orgID, newest first.
func (s *Service) ListByOrg(ctx context.Context, orgID string) ([]db.Wallet, error) {
	wallets, err := s.q.ListWalletsByOrg(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("wallet.Service.ListByOrg: %w", err)
	}
	return wallets, nil
}
