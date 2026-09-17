// Package testutil provides shared test helpers for the Go backend.
//
// FakeQuerier is a no-op implementation of db.Querier. Embed it in a
// package-local struct and override only the methods your test exercises.
// This means new db.Querier methods from sqlc regeneration require one
// change here, not N changes across all test packages.
//
// Usage:
//
//	type fakeQuerier struct {
//	    testutil.FakeQuerier
//	    wallets map[string]db.Wallet
//	}
//
//	func (f *fakeQuerier) CreateWallet(_ context.Context, arg db.CreateWalletParams) (db.Wallet, error) {
//	    // real implementation for this test package
//	}
package testutil

import (
	"context"

	"server_v1/db"
)

// FakeQuerier is a no-op base that satisfies db.Querier. Every method
// returns a zero value and nil error. Embed it and override only what
// the package under test actually calls.
type FakeQuerier struct{}

func (FakeQuerier) CreateAPIKey(_ context.Context, _ db.CreateAPIKeyParams) (db.ApiKey, error) {
	return db.ApiKey{}, nil
}

func (FakeQuerier) CreateIdempotencyKey(_ context.Context, _ db.CreateIdempotencyKeyParams) (db.IdempotencyKey, error) {
	return db.IdempotencyKey{}, nil
}

func (FakeQuerier) CreateInvoice(_ context.Context, _ db.CreateInvoiceParams) (db.Invoice, error) {
	return db.Invoice{}, nil
}

func (FakeQuerier) CreateOrganisation(_ context.Context, _ db.CreateOrganisationParams) (db.Organisation, error) {
	return db.Organisation{}, nil
}

func (FakeQuerier) DeleteOrganisation(_ context.Context, _ string) error {
	return nil
}

func (FakeQuerier) CreatePayment(_ context.Context, _ db.CreatePaymentParams) (db.Payment, error) {
	return db.Payment{}, nil
}

func (FakeQuerier) CreateWallet(_ context.Context, _ db.CreateWalletParams) (db.Wallet, error) {
	return db.Wallet{}, nil
}

func (FakeQuerier) GetAPIKeyByHash(_ context.Context, _ string) (db.ApiKey, error) {
	return db.ApiKey{}, nil
}

func (FakeQuerier) GetIdempotencyKey(_ context.Context, _ db.GetIdempotencyKeyParams) (db.IdempotencyKey, error) {
	return db.IdempotencyKey{}, nil
}

func (FakeQuerier) GetInvoice(_ context.Context, _ string) (db.Invoice, error) {
	return db.Invoice{}, nil
}

func (FakeQuerier) GetWallet(_ context.Context, _ string) (db.Wallet, error) {
	return db.Wallet{}, nil
}

func (FakeQuerier) ListAPIKeysByOrg(_ context.Context, _ string) ([]db.ApiKey, error) {
	return nil, nil
}

func (FakeQuerier) ListPaymentsForInvoice(_ context.Context, _ string) ([]db.Payment, error) {
	return nil, nil
}

func (FakeQuerier) ListWalletsByOrg(_ context.Context, _ string) ([]db.Wallet, error) {
	return nil, nil
}

func (FakeQuerier) RevokeAPIKey(_ context.Context, _ string) (db.ApiKey, error) {
	return db.ApiKey{}, nil
}

func (FakeQuerier) SumPaymentsForInvoice(_ context.Context, _ string) (int64, error) {
	return 0, nil
}

func (FakeQuerier) ListInvoicesByOrg(_ context.Context, _ db.ListInvoicesByOrgParams) ([]db.Invoice, error) {
	return nil, nil
}

func (FakeQuerier) CreateWebhook(_ context.Context, _ db.CreateWebhookParams) (db.Webhook, error) {
	return db.Webhook{}, nil
}

func (FakeQuerier) GetWebhook(_ context.Context, _ int64) (db.Webhook, error) {
	return db.Webhook{}, nil
}

func (FakeQuerier) UpdateWebhookAttempt(_ context.Context, _ db.UpdateWebhookAttemptParams) (db.Webhook, error) {
	return db.Webhook{}, nil
}

func (FakeQuerier) GetOrganisation(_ context.Context, _ string) (db.Organisation, error) {
	return db.Organisation{}, nil
}

func (FakeQuerier) SetWebhookConfig(_ context.Context, _ db.SetWebhookConfigParams) (db.Organisation, error) {
	return db.Organisation{}, nil
}

func (FakeQuerier) ListAllWallets(_ context.Context) ([]db.Wallet, error) {
	return []db.Wallet{}, nil
}

func (FakeQuerier) ListInvoicesByWallet(_ context.Context, _ string) ([]db.Invoice, error) {
	return []db.Invoice{}, nil
}

func (FakeQuerier) SetRateLimitRPM(_ context.Context, _ db.SetRateLimitRPMParams) (db.Organisation, error) {
	return db.Organisation{}, nil
}

func (FakeQuerier) GetAPIKeyWithOrgRPM(_ context.Context, _ string) (db.GetAPIKeyWithOrgRPMRow, error) {
	return db.GetAPIKeyWithOrgRPMRow{}, nil
}
