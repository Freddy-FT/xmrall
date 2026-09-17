from django.core import mail
from django.test import TestCase
from django.urls import reverse
from django.utils import timezone

from apps.accounts.models import User, EmailVerificationToken
from apps.organisations.models import Membership, Organisation


def make_user(email="user@example.com", password="pass123!"):
    return User.objects.create_user(
        email=email, password=password, first_name="Jane", last_name="Doe"
    )


def make_org(name="Acme Corp"):
    return Organisation.objects.create(name=name)


def attach(user, org):
    return Membership.objects.create(user=user, organisation=org)


class SettingsGetTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="user@example.com", password="pass123!")

    def test_renders_both_forms_prepopulated(self):
        resp = self.client.get(reverse("settings"))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, self.org.name)
        self.assertContains(resp, self.user.first_name)
        self.assertContains(resp, self.user.last_name)
        self.assertContains(resp, self.user.email)

    def test_requires_login(self):
        self.client.logout()
        resp = self.client.get(reverse("settings"))
        self.assertNotEqual(resp.status_code, 200)


class OrgNameUpdateTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="user@example.com", password="pass123!")

    def test_org_name_updates_and_redirects(self):
        resp = self.client.post(reverse("settings"), {
            "action": "org",
            "org_name": "New Name",
        })
        self.assertRedirects(resp, reverse("settings"))
        self.org.refresh_from_db()
        self.assertEqual(self.org.name, "New Name")

    def test_org_name_update_shows_success_message(self):
        resp = self.client.post(reverse("settings"), {
            "action": "org",
            "org_name": "New Name",
        }, follow=True)
        self.assertContains(resp, "Organisation name updated")


class ProfileNameOnlyUpdateTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="user@example.com", password="pass123!")

    def test_name_only_saves_and_email_unchanged(self):
        resp = self.client.post(reverse("settings"), {
            "action": "profile",
            "first_name": "John",
            "last_name": "Smith",
            "email": self.user.email,
        })
        self.assertRedirects(resp, reverse("settings"))
        self.user.refresh_from_db()
        self.assertEqual(self.user.first_name, "John")
        self.assertEqual(self.user.last_name, "Smith")
        self.assertEqual(self.user.email, "user@example.com")
        self.assertEqual(len(mail.outbox), 0)


class EmailChangeTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)
        self.client.login(username="user@example.com", password="pass123!")

    def test_email_change_creates_token_and_sends_email(self):
        resp = self.client.post(reverse("settings"), {
            "action": "profile",
            "first_name": self.user.first_name,
            "last_name": self.user.last_name,
            "email": "new@example.com",
        })
        self.assertRedirects(resp, reverse("settings"))
        self.user.refresh_from_db()
        self.assertEqual(self.user.email, "user@example.com")
        self.assertTrue(EmailVerificationToken.objects.filter(user=self.user, new_email="new@example.com").exists())
        self.assertEqual(len(mail.outbox), 1)
        self.assertIn("new@example.com", mail.outbox[0].to)

    def test_second_submission_replaces_old_token(self):
        self.client.post(reverse("settings"), {
            "action": "profile",
            "first_name": self.user.first_name,
            "last_name": self.user.last_name,
            "email": "first@example.com",
        })
        first_token = EmailVerificationToken.objects.get(user=self.user)
        self.client.post(reverse("settings"), {
            "action": "profile",
            "first_name": self.user.first_name,
            "last_name": self.user.last_name,
            "email": "second@example.com",
        })
        self.assertEqual(EmailVerificationToken.objects.filter(user=self.user).count(), 1)
        new_token = EmailVerificationToken.objects.get(user=self.user)
        self.assertNotEqual(first_token.token, new_token.token)
        self.assertEqual(new_token.new_email, "second@example.com")


class EmailConfirmTests(TestCase):
    def setUp(self):
        self.user = make_user()
        self.org = make_org()
        attach(self.user, self.org)

    def test_confirm_updates_email_and_deletes_token(self):
        token_obj = EmailVerificationToken.create_for_user(self.user, "confirmed@example.com")
        self.client.login(username="user@example.com", password="pass123!")
        resp = self.client.get(reverse("email_confirm", kwargs={"token": token_obj.token}))
        self.assertRedirects(resp, reverse("settings"))
        self.user.refresh_from_db()
        self.assertEqual(self.user.email, "confirmed@example.com")
        self.assertFalse(EmailVerificationToken.objects.filter(pk=token_obj.pk).exists())

    def test_expired_token_shows_error_page(self):
        token_obj = EmailVerificationToken.create_for_user(self.user, "confirmed@example.com")
        EmailVerificationToken.objects.filter(pk=token_obj.pk).update(
            created_at=timezone.now() - timezone.timedelta(hours=25)
        )
        resp = self.client.get(reverse("email_confirm", kwargs={"token": token_obj.token}))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "expired")

    def test_invalid_token_shows_error_page(self):
        resp = self.client.get(reverse("email_confirm", kwargs={"token": "invalid-token"}))
        self.assertEqual(resp.status_code, 200)
        self.assertContains(resp, "invalid")
