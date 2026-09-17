import secrets

from django import forms
from django.shortcuts import render
from django.views import View

from common.mixins import OrgRequiredMixin
from core.go_client import GoServiceError, get_webhook_config, push_webhook_config


class WebhookConfigForm(forms.Form):
    url = forms.URLField(
        label="Endpoint URL",
        max_length=500,
        widget=forms.URLInput(
            attrs={
                "class": "form-input",
                "autocomplete": "off",
                "placeholder": "https://example.com/webhooks/xmrall",
            }
        ),
    )
    regenerate_secret = forms.BooleanField(
        label="Regenerate signing secret",
        required=False,
        widget=forms.CheckboxInput(attrs={"class": "form-checkbox"}),
    )


class WebhookConfigView(OrgRequiredMixin, View):
    def get(self, request):
        try:
            config = get_webhook_config(self.org.id)
        except GoServiceError as exc:
            return render(
                request,
                "organisations/webhook/config.html",
                {"form": WebhookConfigForm(), "error": exc.message or str(exc)},
            )
        form = WebhookConfigForm(initial={"url": config.get("url", "")})
        return render(
            request,
            "organisations/webhook/config.html",
            {
                "form": form,
                "webhook_url": config.get("url", ""),
                "secret_prefix": config.get("secret_prefix", ""),
            },
        )

    def post(self, request):
        form = WebhookConfigForm(request.POST)
        if not form.is_valid():
            return render(request, "organisations/webhook/config.html", {"form": form})

        url = form.cleaned_data["url"]
        regenerate = form.cleaned_data["regenerate_secret"]

        if regenerate:
            new_secret = secrets.token_hex(32)
            try:
                push_webhook_config(self.org.id, url, new_secret)
            except GoServiceError as exc:
                form.add_error(None, exc.message or str(exc))
                return render(request, "organisations/webhook/config.html", {"form": form})
            return render(
                request,
                "organisations/webhook/saved.html",
                {"webhook_url": url, "new_secret": new_secret},
            )

        # URL-only update path: fetch current config to check whether a secret
        # already exists. On first save there is no existing secret so Django
        # generates one and surfaces it once. When a secret already exists,
        # Django generates a new one (Go's PUT requires a secret value), and
        # shows it once so the merchant can update their receiver.
        try:
            config = get_webhook_config(self.org.id)
        except GoServiceError as exc:
            form.add_error(None, exc.message or str(exc))
            return render(request, "organisations/webhook/config.html", {"form": form})

        new_secret = secrets.token_hex(32)
        try:
            push_webhook_config(self.org.id, url, new_secret)
        except GoServiceError as exc:
            form.add_error(None, exc.message or str(exc))
            return render(request, "organisations/webhook/config.html", {"form": form})
        return render(
            request,
            "organisations/webhook/saved.html",
            {"webhook_url": url, "new_secret": new_secret},
        )
