"""
Deep module (D4): the single gateway for all Django→Go HTTP traffic.

Callers import specific functions and get back plain dicts or raise
GoServiceError. No other Django file may import requests or call the Go
service directly.

Interface contract:
- All functions raise GoServiceError on failure; never raises
  requests.HTTPError, ConnectionError, or any other transport exception.
- GoServiceError.code mirrors the "error.code" field in Go's error
  envelope {"error":{"code":"...","message":"..."}}.
- Module is importable when GO_SERVICE_URL is unset; GoServiceError is
  raised at call time, not at import time.
"""

import os
import time

import requests

_TIMEOUT = 5  # seconds, connect + read
_RETRY_ATTEMPTS = 2
_RETRY_SLEEP = 0.5  # seconds between retries


class GoServiceError(Exception):
    """Raised for any Go service failure after retries are exhausted."""

    def __init__(self, code: str, message: str = ""):
        self.code = code
        self.message = message
        super().__init__(f"[{code}] {message}")


def _get_base_url() -> str:
    url = os.environ.get("GO_SERVICE_URL")
    if not url:
        raise GoServiceError("go_service_unavailable", "GO_SERVICE_URL is not set")
    return url.rstrip("/")


def _session() -> requests.Session:
    return requests.Session()


def _request(method: str, path: str, *, bearer: str | None = None, **kwargs) -> dict:
    """
    Execute an HTTP request against the Go service with retry on 5xx/network
    errors. Returns the parsed JSON body on success, raises GoServiceError
    otherwise.
    """
    url = _get_base_url() + path
    headers = kwargs.pop("headers", {})
    if bearer:
        headers["Authorization"] = f"Bearer {bearer}"

    last_exc: Exception | None = None
    for attempt in range(_RETRY_ATTEMPTS):
        try:
            with _session() as s:
                resp = s.request(
                    method, url, headers=headers, timeout=_TIMEOUT, **kwargs
                )
        except (requests.RequestException, ConnectionError, OSError) as exc:
            last_exc = exc
            if attempt < _RETRY_ATTEMPTS - 1:
                time.sleep(_RETRY_SLEEP)
            continue

        if resp.status_code >= 500 and attempt < _RETRY_ATTEMPTS - 1:
            last_exc = None
            time.sleep(_RETRY_SLEEP)
            continue

        if resp.status_code >= 400:
            _raise_from_response(resp)

        if resp.status_code == 204 or not resp.content:
            return {}
        return resp.json()

    if last_exc is not None:
        raise GoServiceError("network_error", str(last_exc))
    raise GoServiceError("server_error", "Go service returned 5xx after retries")


def _raise_from_response(resp: requests.Response) -> None:
    try:
        body = resp.json()
        code = body["error"]["code"]
        message = body["error"].get("message", "")
    except Exception:
        code = f"http_{resp.status_code}"
        message = resp.text[:200]
    raise GoServiceError(code, message)


# ---------------------------------------------------------------------------
# Organisation
# ---------------------------------------------------------------------------

def sync_organisation(org_id: str, name: str) -> None:
    """Create or update the org mirror row in Go."""
    _request("POST", "/internal/v1/organisation", json={"id": org_id, "name": name})


def delete_organisation(org_id: str) -> None:
    """Remove the org mirror row in Go (idempotent)."""
    _request("DELETE", f"/internal/v1/organisation/{org_id}")


def set_rate_limit_rpm(org_id: str, rpm: int | None) -> None:
    """
    Set a per-org rate-limit override. Pass rpm=None to clear the override
    and restore the global default.
    """
    _request(
        "PUT",
        f"/internal/v1/organisation/{org_id}/rate-limit",
        json={"rpm": rpm},
    )


# ---------------------------------------------------------------------------
# Wallets
# ---------------------------------------------------------------------------

def create_wallet(org_id: str, address: str, view_key: str) -> dict:
    """Register a wallet (address + view key) with the Go service."""
    return _request(
        "POST",
        "/internal/v1/wallet",
        json={"org_id": org_id, "address": address, "view_key": view_key},
    )


def get_wallet(wallet_id: str, org_id: str) -> dict:
    """Fetch a single wallet. Raises GoServiceError with code 'not_found' for wrong-org."""
    return _request("GET", f"/internal/v1/wallet/{wallet_id}", params={"org_id": org_id})


def list_wallets(org_id: str) -> list[dict]:
    result = _request("GET", f"/internal/v1/wallets/{org_id}")
    return result if isinstance(result, list) else result.get("wallets", [])


# ---------------------------------------------------------------------------
# API keys
# ---------------------------------------------------------------------------

def create_api_key(org_id: str) -> dict:
    """Create a new API key for the org. Returns the full token (shown once)."""
    return _request("POST", "/internal/v1/apikey", json={"org_id": org_id})


def list_api_keys(org_id: str) -> list[dict]:
    """List API keys for an org (no plaintext token in response)."""
    result = _request("GET", f"/internal/v1/apikeys/{org_id}")
    return result if isinstance(result, list) else result.get("api_keys", [])


def revoke_api_key(key_id: str) -> None:
    """Revoke an API key by ID."""
    _request("DELETE", f"/internal/v1/apikey/{key_id}")


# ---------------------------------------------------------------------------
# Webhook config
# ---------------------------------------------------------------------------

def push_webhook_config(org_id: str, url: str, secret: str) -> None:
    """
    Write the webhook endpoint URL and HMAC signing secret to Go.

    Django generates the secret before calling this function and shows it
    exactly once after a successful call; it is never persisted in Django.
    Raises GoServiceError on failure.
    """
    _request(
        "PUT",
        f"/internal/v1/organisation/{org_id}/webhook",
        json={"url": url, "secret": secret},
    )


def get_webhook_config(org_id: str) -> dict:
    """
    Retrieve the current webhook config from Go.

    Returns a dict with keys:
      - "url": the configured HTTPS endpoint, or "" if not set
      - "secret_prefix": first 8 chars of the signing secret, or "" if not set
    Raises GoServiceError on failure.
    """
    return _request("GET", f"/internal/v1/organisation/{org_id}/webhook")


# ---------------------------------------------------------------------------
# Invoices (public API — auth via Bearer API key)
# ---------------------------------------------------------------------------

def _pick_api_key_token(org_id: str) -> str:
    """
    Resolve a live Bearer token for invoices API calls.

    list_api_keys returns key metadata only (no plaintext token after
    creation). To call the public /api/v1/invoices endpoints we need a
    token; create a transient one, use it, then let the caller decide
    lifecycle. This is the only place that owns this detail.

    If an org has existing live keys but we can't retrieve the token
    (because Go never re-surfaces it) we must create a fresh one. See
    docs/DECISIONS.md D13.
    """
    key = create_api_key(org_id)
    token = key.get("token") or key.get("key") or key.get("api_key")
    if not token:
        raise GoServiceError("no_api_key_token", "create_api_key returned no token field")
    return token


def list_invoices(org_id: str, cursor: str = "", limit: int = 20) -> dict:
    """
    List invoices for an org using cursor-based pagination.

    Internally creates a transient API key to authenticate with the public
    invoices endpoint. org_id is resolved via the Bearer token server-side.
    """
    token = _pick_api_key_token(org_id)
    params: dict = {"limit": limit}
    if cursor:
        params["cursor"] = cursor
    return _request("GET", "/api/v1/invoices", bearer=token, params=params)


def get_invoice(invoice_id: str, org_id: str) -> dict:
    """Fetch a single invoice. org_id is used only to resolve a Bearer token."""
    token = _pick_api_key_token(org_id)
    return _request("GET", f"/api/v1/invoices/{invoice_id}", bearer=token)
