"""
Tests for core/go_client.py.

All HTTP calls are mocked via the `responses` library — no real Go service
is required.
"""

import os

import pytest
import responses as rsps_lib
from responses import matchers

import core.go_client as gc


BASE = "http://go-test:8080"


@pytest.fixture(autouse=True)
def set_go_url(monkeypatch):
    monkeypatch.setenv("GO_SERVICE_URL", BASE)


# ---------------------------------------------------------------------------
# GoServiceError raised when GO_SERVICE_URL unset
# ---------------------------------------------------------------------------

def test_raises_when_url_unset(monkeypatch):
    monkeypatch.delenv("GO_SERVICE_URL", raising=False)
    with pytest.raises(gc.GoServiceError) as exc_info:
        gc.sync_organisation("org_1", "Acme")
    assert exc_info.value.code == "go_service_unavailable"


# ---------------------------------------------------------------------------
# sync_organisation
# ---------------------------------------------------------------------------

@rsps_lib.activate
def test_sync_organisation_ok():
    rsps_lib.add(rsps_lib.POST, f"{BASE}/internal/v1/organisation", status=200, json={})
    gc.sync_organisation("org_1", "Acme")


@rsps_lib.activate
def test_sync_organisation_error_envelope():
    rsps_lib.add(
        rsps_lib.POST,
        f"{BASE}/internal/v1/organisation",
        status=409,
        json={"error": {"code": "already_exists", "message": "dup"}},
    )
    with pytest.raises(gc.GoServiceError) as exc_info:
        gc.sync_organisation("org_1", "Acme")
    assert exc_info.value.code == "already_exists"


# ---------------------------------------------------------------------------
# delete_organisation
# ---------------------------------------------------------------------------

@rsps_lib.activate
def test_delete_organisation_ok():
    rsps_lib.add(rsps_lib.DELETE, f"{BASE}/internal/v1/organisation/org_1", status=204)
    gc.delete_organisation("org_1")


# ---------------------------------------------------------------------------
# set_rate_limit_rpm
# ---------------------------------------------------------------------------

@rsps_lib.activate
def test_set_rate_limit_rpm_ok():
    rsps_lib.add(
        rsps_lib.PUT,
        f"{BASE}/internal/v1/organisation/org_1/rate-limit",
        status=200,
        json={},
    )
    gc.set_rate_limit_rpm("org_1", 100)


@rsps_lib.activate
def test_set_rate_limit_rpm_clear():
    rsps_lib.add(
        rsps_lib.PUT,
        f"{BASE}/internal/v1/organisation/org_1/rate-limit",
        status=200,
        json={},
    )
    gc.set_rate_limit_rpm("org_1", None)


# ---------------------------------------------------------------------------
# create_wallet
# ---------------------------------------------------------------------------

@rsps_lib.activate
def test_create_wallet_ok():
    rsps_lib.add(
        rsps_lib.POST,
        f"{BASE}/internal/v1/wallet",
        status=201,
        json={"id": "wlt_abc"},
    )
    result = gc.create_wallet("org_1", "4Addr...", "viewkey...")
    assert result["id"] == "wlt_abc"


# ---------------------------------------------------------------------------
# get_wallet
# ---------------------------------------------------------------------------

@rsps_lib.activate
def test_get_wallet_ok():
    rsps_lib.add(
        rsps_lib.GET,
        f"{BASE}/internal/v1/wallet/wlt_abc",
        status=200,
        json={"id": "wlt_abc", "org_id": "org_1"},
    )
    result = gc.get_wallet("wlt_abc", "org_1")
    assert result["id"] == "wlt_abc"


@rsps_lib.activate
def test_get_wallet_wrong_org_raises():
    rsps_lib.add(
        rsps_lib.GET,
        f"{BASE}/internal/v1/wallet/wlt_abc",
        status=404,
        json={"error": {"code": "not_found", "message": "not found"}},
    )
    with pytest.raises(gc.GoServiceError) as exc_info:
        gc.get_wallet("wlt_abc", "org_other")
    assert exc_info.value.code == "not_found"


# ---------------------------------------------------------------------------
# list_wallets
# ---------------------------------------------------------------------------

@rsps_lib.activate
def test_list_wallets_ok():
    rsps_lib.add(
        rsps_lib.GET,
        f"{BASE}/internal/v1/wallets/org_1",
        status=200,
        json=[{"id": "wlt_1"}, {"id": "wlt_2"}],
    )
    result = gc.list_wallets("org_1")
    assert len(result) == 2


# ---------------------------------------------------------------------------
# create_api_key
# ---------------------------------------------------------------------------

@rsps_lib.activate
def test_create_api_key_ok():
    rsps_lib.add(
        rsps_lib.POST,
        f"{BASE}/internal/v1/apikey",
        status=201,
        json={"id": "key_1", "token": "xmr_live_abc123"},
    )
    result = gc.create_api_key("org_1")
    assert result["token"] == "xmr_live_abc123"


# ---------------------------------------------------------------------------
# list_api_keys
# ---------------------------------------------------------------------------

@rsps_lib.activate
def test_list_api_keys_ok():
    rsps_lib.add(
        rsps_lib.GET,
        f"{BASE}/internal/v1/apikeys/org_1",
        status=200,
        json=[{"id": "key_1"}, {"id": "key_2"}],
    )
    result = gc.list_api_keys("org_1")
    assert len(result) == 2


# ---------------------------------------------------------------------------
# revoke_api_key
# ---------------------------------------------------------------------------

@rsps_lib.activate
def test_revoke_api_key_ok():
    rsps_lib.add(rsps_lib.DELETE, f"{BASE}/internal/v1/apikey/key_1", status=204)
    gc.revoke_api_key("key_1")


# ---------------------------------------------------------------------------
# list_invoices / get_invoice (uses create_api_key internally)
# ---------------------------------------------------------------------------

@rsps_lib.activate
def test_list_invoices_ok():
    rsps_lib.add(
        rsps_lib.POST,
        f"{BASE}/internal/v1/apikey",
        status=201,
        json={"id": "key_tmp", "token": "xmr_live_tok"},
    )
    rsps_lib.add(
        rsps_lib.GET,
        f"{BASE}/api/v1/invoices",
        status=200,
        json={"invoices": [], "next_cursor": ""},
    )
    result = gc.list_invoices("org_1")
    assert "invoices" in result


@rsps_lib.activate
def test_get_invoice_ok():
    rsps_lib.add(
        rsps_lib.POST,
        f"{BASE}/internal/v1/apikey",
        status=201,
        json={"id": "key_tmp", "token": "xmr_live_tok"},
    )
    rsps_lib.add(
        rsps_lib.GET,
        f"{BASE}/api/v1/invoices/inv_abc",
        status=200,
        json={"id": "inv_abc"},
    )
    result = gc.get_invoice("inv_abc", "org_1")
    assert result["id"] == "inv_abc"


# ---------------------------------------------------------------------------
# Retry behaviour: 5xx retried once, then GoServiceError
# ---------------------------------------------------------------------------

@rsps_lib.activate
def test_retry_on_5xx_then_fails():
    rsps_lib.add(
        rsps_lib.POST,
        f"{BASE}/internal/v1/organisation",
        status=503,
        json={"error": {"code": "server_error", "message": "down"}},
    )
    rsps_lib.add(
        rsps_lib.POST,
        f"{BASE}/internal/v1/organisation",
        status=503,
        json={"error": {"code": "server_error", "message": "down"}},
    )
    with pytest.raises(gc.GoServiceError) as exc_info:
        gc.sync_organisation("org_1", "Acme")
    assert exc_info.value.code == "server_error"
    assert len(rsps_lib.calls) == 2  # retried once


@rsps_lib.activate
def test_retry_on_5xx_succeeds_second_attempt():
    rsps_lib.add(
        rsps_lib.POST,
        f"{BASE}/internal/v1/organisation",
        status=503,
        json={"error": {"code": "server_error", "message": "down"}},
    )
    rsps_lib.add(
        rsps_lib.POST,
        f"{BASE}/internal/v1/organisation",
        status=200,
        json={},
    )
    gc.sync_organisation("org_1", "Acme")
    assert len(rsps_lib.calls) == 2


# ---------------------------------------------------------------------------
# Network error translated to GoServiceError
# ---------------------------------------------------------------------------

@rsps_lib.activate
def test_network_error_raises_go_service_error():
    rsps_lib.add(
        rsps_lib.POST,
        f"{BASE}/internal/v1/organisation",
        body=ConnectionError("refused"),
    )
    rsps_lib.add(
        rsps_lib.POST,
        f"{BASE}/internal/v1/organisation",
        body=ConnectionError("refused"),
    )
    with pytest.raises(gc.GoServiceError) as exc_info:
        gc.sync_organisation("org_1", "Acme")
    assert exc_info.value.code == "network_error"
