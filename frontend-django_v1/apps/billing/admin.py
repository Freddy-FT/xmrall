from django.contrib import admin, messages

from core.go_client import GoServiceError

from . import services
from .models import Plan, Subscription


@admin.register(Plan)
class PlanAdmin(admin.ModelAdmin):
    list_display = ("name", "rpm", "created_at")
    search_fields = ("name",)

    def save_model(self, request, obj, form, change):
        super().save_model(request, obj, form, change)
        try:
            services.sync_plan_rate_limit(obj)
        except GoServiceError as exc:
            self.message_user(
                request,
                f"Plan saved, but Go rate-limit sync failed: {exc.message or exc.code}",
                level=messages.ERROR,
            )


@admin.register(Subscription)
class SubscriptionAdmin(admin.ModelAdmin):
    list_display = ("organisation", "plan", "created_at")
    list_select_related = ("organisation", "plan")

    def save_model(self, request, obj, form, change):
        super().save_model(request, obj, form, change)
        try:
            services.sync_org_rate_limit(obj.organisation)
        except GoServiceError as exc:
            self.message_user(
                request,
                f"Subscription saved, but Go rate-limit sync failed: {exc.message or exc.code}",
                level=messages.ERROR,
            )

    def delete_model(self, request, obj):
        org = obj.organisation
        super().delete_model(request, obj)
        # Org falls back to the global RATE_LIMIT_RPM default.
        from core import go_client

        try:
            go_client.set_rate_limit_rpm(org.id, None)
        except GoServiceError as exc:
            self.message_user(
                request,
                f"Subscription deleted, but Go rate-limit sync failed: {exc.message or exc.code}",
                level=messages.ERROR,
            )

    def delete_queryset(self, request, queryset):
        org_ids = list(queryset.values_list("organisation_id", flat=True))
        super().delete_queryset(request, queryset)
        from core import go_client

        for org_id in org_ids:
            try:
                go_client.set_rate_limit_rpm(org_id, None)
            except GoServiceError as exc:
                self.message_user(
                    request,
                    f"Go rate-limit sync failed for {org_id}: {exc.message or exc.code}",
                    level=messages.ERROR,
                )
                break
