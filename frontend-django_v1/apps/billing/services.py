"""Billing services — business logic lives here, never in views or admin.

Rate-limit sync: Django owns Plan rpm values; Go enforces them. These
helpers push the effective rpm to Go via the deep module
(core.go_client); callers only ever see success or GoServiceError.
"""

from core import go_client


def sync_org_rate_limit(organisation) -> None:
    """Push one org's effective rpm ceiling to Go.

    Resolves the org's plan via its Subscription. Orgs with no
    subscription clear the override (rpm=None) so Go falls back to the
    global RATE_LIMIT_RPM default.
    """
    from .models import Subscription

    try:
        sub = Subscription.objects.select_related("plan").get(organisation=organisation)
        rpm: int | None = sub.plan.rpm
    except Subscription.DoesNotExist:
        rpm = None
    go_client.set_rate_limit_rpm(organisation.id, rpm)


def sync_plan_rate_limit(plan) -> None:
    """Push plan.rpm to Go for every org subscribed to this plan.

    Called after a Plan's rpm changes (e.g. from Django admin) so the
    new ceiling takes effect without a Go redeploy.
    """
    from .models import Subscription

    org_ids = Subscription.objects.filter(plan=plan).values_list("organisation_id", flat=True)
    for org_id in org_ids:
        go_client.set_rate_limit_rpm(org_id, plan.rpm)
