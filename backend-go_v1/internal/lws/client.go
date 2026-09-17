package lws

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// Client is the LWS admin HTTP client. It exposes the stable
// /add_account, /remove_account, /rescan_account admin endpoints, and the
// wallet /get_address_txs polling endpoint.
// Draft subaddress endpoints (provision_subaddrs, upsert_subaddrs,
// get_subaddrs) are intentionally absent — see docs/DECISIONS.md D2.
type Client struct {
	baseURL    string
	httpClient *http.Client
}

// Tx is one detected on-chain transaction returned by /get_address_txs.
// Fields match the LWS wallet API "transaction" schema.
type Tx struct {
	// ID is the blockchain-assigned monotone index for this transaction.
	ID            uint64 `json:"id"`
	// Hash is the 32-byte tx hash as lowercase hex.
	Hash          string `json:"hash"`
	// TotalReceived is the total XMR received in this tx, in piconero, encoded
	// as a decimal string (LWS uint64-string format).
	TotalReceived string `json:"total_received"`
	// Mempool is true when the tx has been seen but not yet confirmed.
	Mempool bool `json:"mempool"`
	// Height is the block height; zero and unreliable when Mempool is true.
	Height uint64 `json:"height"`
}

// NewClient creates an LWS admin client targeting baseURL
// (e.g. "http://lws:8443").
func NewClient(baseURL string) *Client {
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

type addAccountRequest struct {
	Address string `json:"address"`
}

type removeAccountRequest struct {
	Address string `json:"address"`
}

type rescanAccountRequest struct {
	Address    string `json:"address"`
	ScanHeight uint64 `json:"scan_height"`
}

// RegisterAccount POSTs to /add_account to register a Monero address for
// chain scanning.
func (c *Client) RegisterAccount(ctx context.Context, address string) error {
	return c.post(ctx, "/add_account", addAccountRequest{Address: address})
}

// RemoveAccount POSTs to /remove_account to stop scanning a Monero address.
func (c *Client) RemoveAccount(ctx context.Context, address string) error {
	return c.post(ctx, "/remove_account", removeAccountRequest{Address: address})
}

// RescanAccount POSTs to /rescan_account to rewind scanning to height for
// an already-registered address.
func (c *Client) RescanAccount(ctx context.Context, address string, height uint64) error {
	return c.post(ctx, "/rescan_account", rescanAccountRequest{Address: address, ScanHeight: height})
}

type getAddressTxsRequest struct {
	Address string `json:"address"`
	ViewKey string `json:"view_key"`
}

type getAddressTxsResponse struct {
	Transactions []Tx `json:"transactions"`
}

// GetAddressTxs calls /get_address_txs (LWS wallet API) to retrieve all
// detected transactions for address. viewKeyHex is the 64-char hex-encoded
// view key. The returned slice is empty (not nil) when no transactions exist.
func (c *Client) GetAddressTxs(ctx context.Context, address, viewKeyHex string) ([]Tx, error) {
	b, err := json.Marshal(getAddressTxsRequest{Address: address, ViewKey: viewKeyHex})
	if err != nil {
		return nil, fmt.Errorf("lws.Client: GetAddressTxs: marshal: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/get_address_txs", bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("lws.Client: GetAddressTxs: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("lws.Client: GetAddressTxs: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("lws.Client: GetAddressTxs returned %d", resp.StatusCode)
	}

	var out getAddressTxsResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("lws.Client: GetAddressTxs: decode: %w", err)
	}
	if out.Transactions == nil {
		out.Transactions = []Tx{}
	}
	return out.Transactions, nil
}

func (c *Client) post(ctx context.Context, path string, body any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("lws.Client: marshal: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return fmt.Errorf("lws.Client: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("lws.Client: %s: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("lws.Client: %s returned %d", path, resp.StatusCode)
	}
	return nil
}
