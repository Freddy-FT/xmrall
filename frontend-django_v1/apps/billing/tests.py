from unittest.mock import patch

from django.test import TestCase
from django.urls import reverse

from apps.accounts.models import User
from apps.organisations.models import Membership, Organisation
from core.go_client import GoServiceError


def make_user(email="test@example.com", password="pass"):
    return User.objects.create_user(email=email, password=password, first_name="A", last_name="B")


def make_org(name="Test Org"):
    return Organisation.objects.create(name=name)


def attach(user, org):
    return Membership.objects.create(user=user, organisation=org)


class WalletListViewTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="test@example.com", password="pass")

    @patch("apps.billing.views.list_wallets")
    def test_list_renders_wallets(self, mock_list):
        mock_list.return_value = [
            {"id": "wallet_abc", "address": "4Abc..."},
        ]
        resp = self.client.get(reverse("wallet_list"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "wallet_abc")
        self.assertContains(resp, "4Abc...")
        mock_list.assert_called_once_with(self.org.id)

    @patch("apps.billing.views.list_wallets")
    def test_list_shows_error_on_go_service_error(self, mock_list):
        mock_list.side_effect = GoServiceError("server_error", "Go unavailable")
        resp = self.client.get(reverse("wallet_list"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "Go unavailable")

    def test_list_requires_login(self):
        self.client.logout()
        resp = self.client.get(reverse("wallet_list"))
        self.assertNotEqual(resp.status_code, 200)

    def test_list_403_when_no_membership(self):
        user2 = make_user(email="nomembership@example.com")
        self.client.login(username="nomembership@example.com", password="pass")
        resp = self.client.get(reverse("wallet_list"))
        self.assertEqual(resp.status_code, 403)


class WalletCreateViewTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="test@example.com", password="pass")

    def test_get_renders_form(self):
        resp = self.client.get(reverse("wallet_create"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, 'type="password"')

    @patch("apps.billing.views.create_wallet")
    def test_post_success_redirects_to_list(self, mock_create):
        mock_create.return_value = {"id": "wallet_xyz"}
        resp = self.client.post(
            reverse("wallet_create"),
            {"address": "4XYZ...", "view_key": "secretkey"},
        )
        self.assertRedirects(resp, reverse("wallet_list"))
        mock_create.assert_called_once_with(self.org.id, "4XYZ...", "secretkey")

    @patch("apps.billing.views.create_wallet")
    def test_post_go_error_rerenders_form_with_message(self, mock_create):
        mock_create.side_effect = GoServiceError("invalid_address", "Bad address")
        resp = self.client.post(
            reverse("wallet_create"),
            {"address": "bad", "view_key": "key"},
        )
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "Bad address")

    @patch("apps.billing.views.create_wallet")
    def test_post_view_key_not_echoed(self, mock_create):
        mock_create.side_effect = GoServiceError("err", "fail")
        resp = self.client.post(
            reverse("wallet_create"),
            {"address": "4abc", "view_key": "supersecret"},
        )
        self.assertNotContains(resp, "supersecret")

    def test_post_requires_login(self):
        self.client.logout()
        resp = self.client.post(
            reverse("wallet_create"),
            {"address": "4abc", "view_key": "key"},
        )
        self.assertNotEqual(resp.status_code, 200)


class ApiKeyListViewTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="test@example.com", password="pass")

    @patch("apps.billing.views.list_api_keys")
    def test_list_renders_keys(self, mock_list):
        mock_list.return_value = [
            {"id": "key_abc", "display_prefix": "xmr_live_ab12", "created_at": "2024-01-01", "revoked_at": None},
        ]
        resp = self.client.get(reverse("api_key_list"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "xmr_live_ab12")
        mock_list.assert_called_once_with(self.org.id)

    @patch("apps.billing.views.list_api_keys")
    def test_list_no_full_token(self, mock_list):
        mock_list.return_value = [
            {"id": "key_abc", "display_prefix": "xmr_live_ab12", "created_at": "2024-01-01", "revoked_at": None},
        ]
        resp = self.client.get(reverse("api_key_list"))
        self.assertNotContains(resp, "xmr_live_ab12345678fulltoken")

    @patch("apps.billing.views.list_api_keys")
    def test_list_shows_revoked_badge(self, mock_list):
        mock_list.return_value = [
            {"id": "key_abc", "display_prefix": "xmr_live_ab12", "created_at": "2024-01-01", "revoked_at": "2024-02-01"},
        ]
        resp = self.client.get(reverse("api_key_list"))
        self.assertContains(resp, "Revoked")

    @patch("apps.billing.views.list_api_keys")
    def test_list_shows_error_on_go_service_error(self, mock_list):
        mock_list.side_effect = GoServiceError("server_error", "Go unavailable")
        resp = self.client.get(reverse("api_key_list"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "Go unavailable")

    def test_list_requires_login(self):
        self.client.logout()
        resp = self.client.get(reverse("api_key_list"))
        self.assertNotEqual(resp.status_code, 200)

    def test_list_403_when_no_membership(self):
        user2 = make_user(email="nomembership@example.com")
        self.client.login(username="nomembership@example.com", password="pass")
        resp = self.client.get(reverse("api_key_list"))
        self.assertEqual(resp.status_code, 403)


class ApiKeyCreateViewTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="test@example.com", password="pass")

    @patch("apps.billing.views.create_api_key")
    def test_post_success_renders_token(self, mock_create):
        mock_create.return_value = {"id": "key_xyz", "token": "xmr_live_fullsecrettoken"}
        resp = self.client.post(reverse("api_key_create"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "xmr_live_fullsecrettoken")
        mock_create.assert_called_once_with(self.org.id)

    @patch("apps.billing.views.create_api_key")
    def test_post_success_shows_copy_warning(self, mock_create):
        mock_create.return_value = {"id": "key_xyz", "token": "xmr_live_abc"}
        resp = self.client.post(reverse("api_key_create"))
        self.assertContains(resp, "not be shown again")

    @patch("apps.billing.views.list_api_keys")
    @patch("apps.billing.views.create_api_key")
    def test_post_go_error_shows_error(self, mock_create, mock_list):
        mock_create.side_effect = GoServiceError("server_error", "Key creation failed")
        mock_list.return_value = []
        resp = self.client.post(reverse("api_key_create"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "Key creation failed")

    def test_post_requires_login(self):
        self.client.logout()
        resp = self.client.post(reverse("api_key_create"))
        self.assertNotEqual(resp.status_code, 200)


class ApiKeyRevokeViewTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="test@example.com", password="pass")

    @patch("apps.billing.views.revoke_api_key")
    def test_post_success_redirects_to_list(self, mock_revoke):
        mock_revoke.return_value = None
        resp = self.client.post(reverse("api_key_revoke", args=["key_abc"]))
        self.assertRedirects(resp, reverse("api_key_list"))
        mock_revoke.assert_called_once_with("key_abc")

    @patch("apps.billing.views.list_api_keys")
    @patch("apps.billing.views.revoke_api_key")
    def test_post_go_error_shows_error(self, mock_revoke, mock_list):
        mock_revoke.side_effect = GoServiceError("not_found", "Key not found")
        mock_list.return_value = []
        resp = self.client.post(reverse("api_key_revoke", args=["key_abc"]))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "Key not found")

    def test_get_not_allowed(self):
        resp = self.client.get(reverse("api_key_revoke", args=["key_abc"]))
        self.assertEqual(resp.status_code, 405)

    def test_post_requires_login(self):
        self.client.logout()
        resp = self.client.post(reverse("api_key_revoke", args=["key_abc"]))
        self.assertNotEqual(resp.status_code, 200)

class InvoiceListViewTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="test@example.com", password="pass")

    @patch("apps.billing.views.list_invoices")
    def test_list_renders_invoices(self, mock_list):
        mock_list.return_value = {
            "invoices": [
                {"id": "inv_abc", "amount_pico": 1000000000000, "status": "paid", "created_at": "2024-01-01"},
            ],
            "next_cursor": None,
        }
        resp = self.client.get(reverse("invoice_list"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "inv_abc")
        mock_list.assert_called_once_with(self.org.id, cursor="")

    @patch("apps.billing.views.list_invoices")
    def test_amount_displayed_as_xmr(self, mock_list):
        mock_list.return_value = {
            "invoices": [
                {"id": "inv_xmr", "amount_pico": 2500000000000, "status": "pending", "created_at": "2024-01-01"},
            ],
            "next_cursor": None,
        }
        resp = self.client.get(reverse("invoice_list"))
        self.assertContains(resp, "2.5")
        self.assertNotContains(resp, "2500000000000")

    @patch("apps.billing.views.list_invoices")
    def test_next_page_link_shown_when_cursor_present(self, mock_list):
        mock_list.return_value = {
            "invoices": [
                {"id": "inv_1", "amount_pico": 1000000000000, "status": "paid", "created_at": "2024-01-01"},
            ],
            "next_cursor": "cursor_xyz",
        }
        resp = self.client.get(reverse("invoice_list"))
        self.assertContains(resp, "cursor_xyz")
        self.assertContains(resp, "Next page")

    @patch("apps.billing.views.list_invoices")
    def test_no_next_page_link_when_no_cursor(self, mock_list):
        mock_list.return_value = {
            "invoices": [
                {"id": "inv_1", "amount_pico": 1000000000000, "status": "paid", "created_at": "2024-01-01"},
            ],
            "next_cursor": None,
        }
        resp = self.client.get(reverse("invoice_list"))
        self.assertNotContains(resp, "Next page")

    @patch("apps.billing.views.list_invoices")
    def test_passes_cursor_query_param(self, mock_list):
        mock_list.return_value = {"invoices": [], "next_cursor": None}
        self.client.get(reverse("invoice_list") + "?cursor=tok_abc")
        mock_list.assert_called_once_with(self.org.id, cursor="tok_abc")

    @patch("apps.billing.views.list_invoices")
    def test_status_badge_paid(self, mock_list):
        mock_list.return_value = {
            "invoices": [{"id": "i1", "amount_pico": 0, "status": "paid", "created_at": "2024-01-01"}],
            "next_cursor": None,
        }
        resp = self.client.get(reverse("invoice_list"))
        self.assertContains(resp, "badge--success")

    @patch("apps.billing.views.list_invoices")
    def test_status_badge_pending(self, mock_list):
        mock_list.return_value = {
            "invoices": [{"id": "i1", "amount_pico": 0, "status": "pending", "created_at": "2024-01-01"}],
            "next_cursor": None,
        }
        resp = self.client.get(reverse("invoice_list"))
        self.assertContains(resp, "badge--neutral")

    @patch("apps.billing.views.list_invoices")
    def test_status_badge_underpaid(self, mock_list):
        mock_list.return_value = {
            "invoices": [{"id": "i1", "amount_pico": 0, "status": "underpaid", "created_at": "2024-01-01"}],
            "next_cursor": None,
        }
        resp = self.client.get(reverse("invoice_list"))
        self.assertContains(resp, "badge--warning")

    @patch("apps.billing.views.list_invoices")
    def test_status_badge_overpaid(self, mock_list):
        mock_list.return_value = {
            "invoices": [{"id": "i1", "amount_pico": 0, "status": "overpaid", "created_at": "2024-01-01"}],
            "next_cursor": None,
        }
        resp = self.client.get(reverse("invoice_list"))
        self.assertContains(resp, "badge--info")

    @patch("apps.billing.views.list_invoices")
    def test_status_badge_expired(self, mock_list):
        mock_list.return_value = {
            "invoices": [{"id": "i1", "amount_pico": 0, "status": "expired", "created_at": "2024-01-01"}],
            "next_cursor": None,
        }
        resp = self.client.get(reverse("invoice_list"))
        self.assertContains(resp, "badge--muted")

    @patch("apps.billing.views.list_invoices")
    def test_go_error_shows_error(self, mock_list):
        mock_list.side_effect = GoServiceError("server_error", "Go unavailable")
        resp = self.client.get(reverse("invoice_list"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "Go unavailable")

    def test_requires_login(self):
        self.client.logout()
        resp = self.client.get(reverse("invoice_list"))
        self.assertNotEqual(resp.status_code, 200)

    def test_403_when_no_membership(self):
        user2 = make_user(email="nomembership2@example.com")
        self.client.login(username="nomembership2@example.com", password="pass")
        resp = self.client.get(reverse("invoice_list"))
        self.assertEqual(resp.status_code, 403)


class InvoiceDetailViewTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="test@example.com", password="pass")

    @patch("apps.billing.views.get_invoice")
    def test_detail_renders_invoice(self, mock_get):
        mock_get.return_value = {
            "id": "inv_detail",
            "amount_pico": 1500000000000,
            "status": "paid",
            "memo": "Test memo",
            "wallet_id": "wallet_abc",
            "created_at": "2024-01-01",
        }
        resp = self.client.get(reverse("invoice_detail", args=["inv_detail"]))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "inv_detail")
        self.assertContains(resp, "1.5")
        self.assertContains(resp, "Test memo")
        self.assertContains(resp, "wallet_abc")
        mock_get.assert_called_once_with("inv_detail", self.org.id)

    @patch("apps.billing.views.get_invoice")
    def test_amount_displayed_as_xmr(self, mock_get):
        mock_get.return_value = {
            "id": "inv_x", "amount_pico": 500000000000, "status": "pending",
            "created_at": "2024-01-01",
        }
        resp = self.client.get(reverse("invoice_detail", args=["inv_x"]))
        self.assertContains(resp, "0.5")
        self.assertNotContains(resp, "500000000000")

    @patch("apps.billing.views.get_invoice")
    def test_go_error_shows_error(self, mock_get):
        mock_get.side_effect = GoServiceError("not_found", "Invoice not found")
        resp = self.client.get(reverse("invoice_detail", args=["inv_missing"]))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "Invoice not found")

    def test_requires_login(self):
        self.client.logout()
        resp = self.client.get(reverse("invoice_detail", args=["inv_abc"]))
        self.assertNotEqual(resp.status_code, 200)


class DashboardHomeViewTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="test@example.com", password="pass")

    def _go_ok(self, mock_wallets, mock_keys, mock_webhook, mock_invoices, *, wallet_count=1, key_count=1, webhook=True, invoices=None):
        mock_wallets.return_value = [{"id": f"wallet_{i}"} for i in range(wallet_count)]
        mock_keys.return_value = [{"id": f"key_{i}"} for i in range(key_count)]
        mock_webhook.return_value = {"configured": webhook}
        if invoices is None:
            invoices = []
        mock_invoices.return_value = {"invoices": invoices, "next_cursor": None}

    @patch("apps.billing.views.list_invoices")
    @patch("apps.billing.views.get_webhook_config")
    @patch("apps.billing.views.list_api_keys")
    @patch("apps.billing.views.list_wallets")
    def test_renders_for_logged_in_merchant(self, mock_wallets, mock_keys, mock_webhook, mock_invoices):
        self._go_ok(mock_wallets, mock_keys, mock_webhook, mock_invoices)
        resp = self.client.get(reverse("dashboard_home"))
        self.assertEqual(resp.status_code, 200)

    @patch("apps.billing.views.list_invoices")
    @patch("apps.billing.views.get_webhook_config")
    @patch("apps.billing.views.list_api_keys")
    @patch("apps.billing.views.list_wallets")
    def test_no_setup_banner_when_fully_configured(self, mock_wallets, mock_keys, mock_webhook, mock_invoices):
        self._go_ok(mock_wallets, mock_keys, mock_webhook, mock_invoices, wallet_count=1, key_count=1, webhook=True)
        resp = self.client.get(reverse("dashboard_home"))
        self.assertNotContains(resp, "Complete your setup")

    @patch("apps.billing.views.list_invoices")
    @patch("apps.billing.views.get_webhook_config")
    @patch("apps.billing.views.list_api_keys")
    @patch("apps.billing.views.list_wallets")
    def test_setup_banner_shown_when_wallet_missing(self, mock_wallets, mock_keys, mock_webhook, mock_invoices):
        self._go_ok(mock_wallets, mock_keys, mock_webhook, mock_invoices, wallet_count=0, key_count=1, webhook=True)
        resp = self.client.get(reverse("dashboard_home"))
        self.assertContains(resp, "Complete your setup")
        self.assertContains(resp, "Add a wallet")

    @patch("apps.billing.views.list_invoices")
    @patch("apps.billing.views.get_webhook_config")
    @patch("apps.billing.views.list_api_keys")
    @patch("apps.billing.views.list_wallets")
    def test_setup_banner_shown_when_api_key_missing(self, mock_wallets, mock_keys, mock_webhook, mock_invoices):
        self._go_ok(mock_wallets, mock_keys, mock_webhook, mock_invoices, wallet_count=1, key_count=0, webhook=True)
        resp = self.client.get(reverse("dashboard_home"))
        self.assertContains(resp, "Complete your setup")
        self.assertContains(resp, "Create an API key")

    @patch("apps.billing.views.list_invoices")
    @patch("apps.billing.views.get_webhook_config")
    @patch("apps.billing.views.list_api_keys")
    @patch("apps.billing.views.list_wallets")
    def test_setup_banner_shown_when_webhook_missing(self, mock_wallets, mock_keys, mock_webhook, mock_invoices):
        self._go_ok(mock_wallets, mock_keys, mock_webhook, mock_invoices, wallet_count=1, key_count=1, webhook=False)
        resp = self.client.get(reverse("dashboard_home"))
        self.assertContains(resp, "Complete your setup")
        self.assertContains(resp, "Configure a webhook URL")

    @patch("apps.billing.views.list_invoices")
    @patch("apps.billing.views.get_webhook_config")
    @patch("apps.billing.views.list_api_keys")
    @patch("apps.billing.views.list_wallets")
    def test_setup_banner_links_to_correct_pages(self, mock_wallets, mock_keys, mock_webhook, mock_invoices):
        self._go_ok(mock_wallets, mock_keys, mock_webhook, mock_invoices, wallet_count=0, key_count=0, webhook=False)
        resp = self.client.get(reverse("dashboard_home"))
        self.assertContains(resp, reverse("wallet_create"))
        self.assertContains(resp, reverse("api_key_list"))
        self.assertContains(resp, reverse("webhook_config"))

    @patch("apps.billing.views.list_invoices")
    @patch("apps.billing.views.get_webhook_config")
    @patch("apps.billing.views.list_api_keys")
    @patch("apps.billing.views.list_wallets")
    def test_recent_invoices_table_shows_last_5(self, mock_wallets, mock_keys, mock_webhook, mock_invoices):
        invoices = [
            {"id": f"inv_{i}", "amount_pico": 1000000000000, "status": "pending", "created_at": "2024-01-01"}
            for i in range(5)
        ]
        self._go_ok(mock_wallets, mock_keys, mock_webhook, mock_invoices, invoices=invoices)
        resp = self.client.get(reverse("dashboard_home"))
        for i in range(5):
            self.assertContains(resp, f"inv_{i}")

    @patch("apps.billing.views.list_invoices")
    @patch("apps.billing.views.get_webhook_config")
    @patch("apps.billing.views.list_api_keys")
    @patch("apps.billing.views.list_wallets")
    def test_empty_state_when_no_invoices(self, mock_wallets, mock_keys, mock_webhook, mock_invoices):
        self._go_ok(mock_wallets, mock_keys, mock_webhook, mock_invoices, invoices=[])
        resp = self.client.get(reverse("dashboard_home"))
        self.assertContains(resp, "No invoices yet")

    @patch("apps.billing.views.list_invoices")
    @patch("apps.billing.views.get_webhook_config")
    @patch("apps.billing.views.list_api_keys")
    @patch("apps.billing.views.list_wallets")
    def test_go_unreachable_shows_dashes_and_inline_error(self, mock_wallets, mock_keys, mock_webhook, mock_invoices):
        mock_wallets.return_value = [{"id": "wallet_1"}]
        mock_keys.return_value = [{"id": "key_1"}]
        mock_webhook.return_value = {"configured": True}
        mock_invoices.side_effect = GoServiceError("network_error", "Go unreachable")
        resp = self.client.get(reverse("dashboard_home"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "Go unreachable")
        self.assertContains(resp, "—")

    @patch("apps.billing.views.list_invoices")
    @patch("apps.billing.views.get_webhook_config")
    @patch("apps.billing.views.list_api_keys")
    @patch("apps.billing.views.list_wallets")
    def test_setup_banner_still_renders_when_invoices_unreachable(self, mock_wallets, mock_keys, mock_webhook, mock_invoices):
        mock_wallets.return_value = []
        mock_keys.return_value = []
        mock_webhook.return_value = {"configured": False}
        mock_invoices.side_effect = GoServiceError("network_error", "Go unreachable")
        resp = self.client.get(reverse("dashboard_home"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "Complete your setup")

    def test_requires_login(self):
        self.client.logout()
        resp = self.client.get(reverse("dashboard_home"))
        self.assertNotEqual(resp.status_code, 200)

    def test_403_when_no_membership(self):
        user2 = make_user(email="nomembership3@example.com")
        self.client.login(username="nomembership3@example.com", password="pass")
        resp = self.client.get(reverse("dashboard_home"))
        self.assertEqual(resp.status_code, 403)
