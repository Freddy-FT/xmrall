from django.urls import path

from .views import WebhookConfigView

urlpatterns = [
    path("settings/webhook/", WebhookConfigView.as_view(), name="webhook_config"),
]
