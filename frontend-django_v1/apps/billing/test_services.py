from unittest.mock import patch

from django.core.exceptions import ValidationError
from django.db import IntegrityError
from django.test import TestCase

from apps.billing import services
from apps.billing.models import Plan, Subscription
from apps.organisations.models import Organisation


def make_org(name="Rate Org"):
    return Organisation.objects.create(name=name)


class SyncOrgRateLimitTests(TestCase):
    @patch("apps.billing.services.go_client.set_rate_limit_rpm")
    def test_pushes_plan_rpm(self, mock_set):
        org = make_org()
        plan = Plan.objects.create(name="pro", rpm=120)
        Subscription.objects.create(organisation=org, plan=plan)

        services.sync_org_rate_limit(org)

        mock_set.assert_called_once_with(org.id, 120)

    @patch("apps.billing.services.go_client.set_rate_limit_rpm")
    def test_no_subscription_clears_override(self, mock_set):
        org = make_org()

        services.sync_org_rate_limit(org)

        mock_set.assert_called_once_with(org.id, None)


class SyncPlanRateLimitTests(TestCase):
    @patch("apps.billing.services.go_client.set_rate_limit_rpm")
    def test_pushes_to_all_subscribed_orgs(self, mock_set):
        plan = Plan.objects.create(name="pro", rpm=200)
        other = Plan.objects.create(name="basic", rpm=60)
        org_a = make_org(name="Org A")
        org_b = make_org(name="Org B")
        org_other = make_org(name="Org Other")
        Subscription.objects.create(organisation=org_a, plan=plan)
        Subscription.objects.create(organisation=org_b, plan=plan)
        Subscription.objects.create(organisation=org_other, plan=other)

        services.sync_plan_rate_limit(plan)

        pushed = {c.args[0]: c.args[1] for c in mock_set.call_args_list}
        assert pushed == {org_a.id: 200, org_b.id: 200}

    @patch("apps.billing.services.go_client.set_rate_limit_rpm")
    def test_plan_with_no_subscribers_pushes_nothing(self, mock_set):
        plan = Plan.objects.create(name="empty", rpm=500)

        services.sync_plan_rate_limit(plan)

        mock_set.assert_not_called()


class PlanModelTests(TestCase):
    def test_rpm_must_be_positive(self):
        plan = Plan(name="bad", rpm=0)
        with self.assertRaises(ValidationError):
            plan.full_clean()

    def test_one_subscription_per_org(self):
        org = make_org()
        plan = Plan.objects.create(name="pro", rpm=120)
        Subscription.objects.create(organisation=org, plan=plan)
        with self.assertRaises(IntegrityError):
            Subscription.objects.create(organisation=org, plan=plan)
