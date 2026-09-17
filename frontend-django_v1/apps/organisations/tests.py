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


class WebhookConfigGetTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="test@example.com", password="pass")

    @patch("apps.organisations.views.get_webhook_config")
    def test_renders_config_page(self, mock_get):
        mock_get.return_value = {"url": "https://example.com/wh", "secret_prefix": "abcd1234"}
        resp = self.client.get(reverse("webhook_config"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "https://example.com/wh")
        self.assertContains(resp, "abcd1234")

    @patch("apps.organisations.views.get_webhook_config")
    def test_shows_not_configured_when_empty(self, mock_get):
        mock_get.return_value = {"url": "", "secret_prefix": ""}
        resp = self.client.get(reverse("webhook_config"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "No webhook configured yet")

    @patch("apps.organisations.views.get_webhook_config")
    def test_shows_error_on_go_service_error(self, mock_get):
        mock_get.side_effect = GoServiceError("server_error", "Go unavailable")
        resp = self.client.get(reverse("webhook_config"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "Go unavailable")

    def test_requires_login(self):
        self.client.logout()
        resp = self.client.get(reverse("webhook_config"))
        self.assertNotEqual(resp.status_code, 200)

    def test_403_when_no_membership(self):
        user2 = make_user(email="noorg@example.com")
        self.client.login(username="noorg@example.com", password="pass")
        resp = self.client.get(reverse("webhook_config"))
        self.assertEqual(resp.status_code, 403)


class WebhookConfigPostWithRegenerateTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="test@example.com", password="pass")

    @patch("apps.organisations.views.push_webhook_config")
    def test_post_regenerate_calls_push_and_shows_secret_once(self, mock_push):
        mock_push.return_value = None
        resp = self.client.post(
            reverse("webhook_config"),
            {"url": "https://example.com/wh", "regenerate_secret": "on"},
        )
        self.assertEqual(resp.status_code, 200)
        mock_push.assert_called_once()
        pushed_secret = mock_push.call_args[0][2]
        self.assertEqual(len(pushed_secret), 64)
        self.assertContains(resp, pushed_secret)

    @patch("apps.organisations.views.push_webhook_config")
    def test_post_regenerate_full_secret_not_in_subsequent_get(self, mock_push):
        mock_push.return_value = None
        self.client.post(
            reverse("webhook_config"),
            {"url": "https://example.com/wh", "regenerate_secret": "on"},
        )
        pushed_secret = mock_push.call_args[0][2]

        with patch("apps.organisations.views.get_webhook_config") as mock_get:
            mock_get.return_value = {"url": "https://example.com/wh", "secret_prefix": pushed_secret[:8]}
            get_resp = self.client.get(reverse("webhook_config"))

        self.assertNotContains(get_resp, pushed_secret)
        self.assertContains(get_resp, pushed_secret[:8])

    @patch("apps.organisations.views.push_webhook_config")
    def test_post_regenerate_go_error_shown_as_form_error(self, mock_push):
        mock_push.side_effect = GoServiceError("server_error", "push failed")
        resp = self.client.post(
            reverse("webhook_config"),
            {"url": "https://example.com/wh", "regenerate_secret": "on"},
        )
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "push failed")
        self.assertNotContains(resp, "Copy this signing secret now")


class WebhookConfigPostUrlOnlyTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="test@example.com", password="pass")

    @patch("apps.organisations.views.push_webhook_config")
    @patch("apps.organisations.views.get_webhook_config")
    def test_url_only_save_calls_push_and_shows_new_secret_once(self, mock_get, mock_push):
        mock_get.return_value = {"url": "https://old.example.com/wh", "secret_prefix": "oldsecr"}
        mock_push.return_value = None
        resp = self.client.post(
            reverse("webhook_config"),
            {"url": "https://new.example.com/wh"},
        )
        self.assertEqual(resp.status_code, 200)
        mock_push.assert_called_once()
        pushed_secret = mock_push.call_args[0][2]
        self.assertEqual(len(pushed_secret), 64)
        self.assertContains(resp, pushed_secret)

    @patch("apps.organisations.views.push_webhook_config")
    @patch("apps.organisations.views.get_webhook_config")
    def test_url_only_go_error_on_get_shown_as_form_error(self, mock_get, mock_push):
        mock_get.side_effect = GoServiceError("server_error", "get failed")
        resp = self.client.post(
            reverse("webhook_config"),
            {"url": "https://example.com/wh"},
        )
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "get failed")
        mock_push.assert_not_called()

    @patch("apps.organisations.views.push_webhook_config")
    @patch("apps.organisations.views.get_webhook_config")
    def test_url_only_go_error_on_push_shown_as_form_error(self, mock_get, mock_push):
        mock_get.return_value = {"url": "", "secret_prefix": ""}
        mock_push.side_effect = GoServiceError("server_error", "push failed")
        resp = self.client.post(
            reverse("webhook_config"),
            {"url": "https://example.com/wh"},
        )
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "push failed")
        self.assertNotContains(resp, "Copy this signing secret now")
