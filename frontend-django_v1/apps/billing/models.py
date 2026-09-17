from django.core.validators import MinValueValidator
from django.db import models

# No wallet model — Django holds no wallet state.
# All wallet data is proxied live through core.go_client.


class Plan(models.Model):
    """Rate-limit tier. rpm is the per-org requests/minute ceiling.

    Source of truth: Django. Synced to Go's organisations.rate_limit_rpm
    mirror column via core.go_client.set_rate_limit_rpm — editing rpm in
    Django admin takes effect without a Go redeploy.
    """

    name = models.CharField(max_length=100, unique=True)
    rpm = models.PositiveIntegerField(
        default=60,
        validators=[MinValueValidator(1)],
        help_text="Requests/minute ceiling for organisations on this plan.",
    )
    created_at = models.DateTimeField(auto_now_add=True)

    def __str__(self) -> str:
        return f"{self.name} ({self.rpm} rpm)"


class Subscription(models.Model):
    """Links an Organisation to its Plan. At most one active plan per org."""

    organisation = models.OneToOneField(
        "organisations.Organisation",
        on_delete=models.CASCADE,
        related_name="subscription",
    )
    plan = models.ForeignKey(Plan, on_delete=models.PROTECT, related_name="subscriptions")
    created_at = models.DateTimeField(auto_now_add=True)

    def __str__(self) -> str:
        return f"{self.organisation_id} -> {self.plan_id}"
