from django import forms
from django.shortcuts import redirect, render
from django.views import View

from common.mixins import OrgRequiredMixin
from core.go_client import GoServiceError, create_api_key, create_wallet, get_invoice, get_webhook_config, list_api_keys, list_invoices, list_wallets, revoke_api_key


class DashboardHomeView(OrgRequiredMixin, View):
    def get(self, request):
        org_id = self.org.id

        # --- setup checklist (separate from Go invoice data) ---
        setup_error = None
        wallet_count = 0
        api_key_count = 0
        webhook_configured = False

        try:
            wallets = list_wallets(org_id)
            wallet_count = len(wallets)
        except GoServiceError as exc:
            setup_error = exc.message or str(exc)

        try:
            api_keys = list_api_keys(org_id)
            api_key_count = len(api_keys)
        except GoServiceError as exc:
            if not setup_error:
                setup_error = exc.message or str(exc)

        try:
            webhook_data = get_webhook_config(org_id)
            webhook_configured = bool(webhook_data.get("configured"))
        except GoServiceError as exc:
            if not setup_error:
                setup_error = exc.message or str(exc)

        show_setup_banner = (wallet_count == 0 or api_key_count == 0 or not webhook_configured)
        setup_items = []
        if wallet_count == 0:
            setup_items.append({"label": "Add a wallet", "url_name": "wallet_create"})
        if api_key_count == 0:
            setup_items.append({"label": "Create an API key", "url_name": "api_key_list"})
        if not webhook_configured:
            setup_items.append({"label": "Configure a webhook URL", "url_name": "webhook_config"})

        # --- payment activity (independent error handling) ---
        invoices_error = None
        total_count = None
        paid_count = None
        pending_count = None
        recent_invoices = []

        try:
            data = list_invoices(org_id, limit=5)
            all_invoices = data.get("invoices") or []
            recent_invoices = all_invoices[:5]
            total_count = data.get("total") if data.get("total") is not None else len(all_invoices)
            paid_count = sum(1 for inv in all_invoices if inv.get("status") == "paid")
            pending_count = sum(1 for inv in all_invoices if inv.get("status") == "pending")
        except GoServiceError as exc:
            invoices_error = exc.message or str(exc)

        return render(
            request,
            "billing/dashboard_home.html",
            {
                "show_setup_banner": show_setup_banner,
                "setup_items": setup_items,
                "total_count": total_count,
                "paid_count": paid_count,
                "pending_count": pending_count,
                "recent_invoices": recent_invoices,
                "invoices_error": invoices_error,
            },
        )


class WalletCreateForm(forms.Form):
    address = forms.CharField(
        label="Monero Address",
        max_length=200,
        widget=forms.TextInput(attrs={"class": "form-input", "autocomplete": "off"}),
    )
    view_key = forms.CharField(
        label="Private View Key",
        max_length=200,
        widget=forms.PasswordInput(attrs={"class": "form-input", "autocomplete": "off"}),
    )


class WalletListView(OrgRequiredMixin, View):
    def get(self, request):
        try:
            wallets = list_wallets(self.org.id)
        except GoServiceError as exc:
            wallets = []
            return render(
                request,
                "billing/wallets/list.html",
                {"wallets": wallets, "error": exc.message or str(exc)},
            )
        return render(request, "billing/wallets/list.html", {"wallets": wallets})


class WalletCreateView(OrgRequiredMixin, View):
    def get(self, request):
        return render(request, "billing/wallets/create.html", {"form": WalletCreateForm()})

    def post(self, request):
        form = WalletCreateForm(request.POST)
        if not form.is_valid():
            return render(request, "billing/wallets/create.html", {"form": form})
        try:
            create_wallet(
                self.org.id,
                form.cleaned_data["address"],
                form.cleaned_data["view_key"],
            )
        except GoServiceError as exc:
            form.add_error(None, exc.message or str(exc))
            return render(request, "billing/wallets/create.html", {"form": form})
        return redirect("wallet_list")


class ApiKeyListView(OrgRequiredMixin, View):
    def get(self, request):
        try:
            api_keys = list_api_keys(self.org.id)
        except GoServiceError as exc:
            return render(
                request,
                "billing/api_keys/list.html",
                {"api_keys": [], "error": exc.message or str(exc)},
            )
        return render(request, "billing/api_keys/list.html", {"api_keys": api_keys})


class ApiKeyCreateView(OrgRequiredMixin, View):
    def post(self, request):
        try:
            key = create_api_key(self.org.id)
        except GoServiceError as exc:
            try:
                api_keys = list_api_keys(self.org.id)
            except GoServiceError:
                api_keys = []
            return render(
                request,
                "billing/api_keys/list.html",
                {"api_keys": api_keys, "error": exc.message or str(exc)},
            )
        token = key.get("token") or key.get("key") or key.get("api_key") or ""
        return render(
            request,
            "billing/api_keys/created.html",
            {"token": token, "key": key},
        )


class ApiKeyRevokeView(OrgRequiredMixin, View):
    def post(self, request, key_id):
        try:
            revoke_api_key(key_id)
        except GoServiceError as exc:
            try:
                api_keys = list_api_keys(self.org.id)
            except GoServiceError:
                api_keys = []
            return render(
                request,
                "billing/api_keys/list.html",
                {"api_keys": api_keys, "error": exc.message or str(exc)},
            )
        return redirect("api_key_list")


class InvoiceListView(OrgRequiredMixin, View):
    def get(self, request):
        cursor = request.GET.get("cursor", "")
        try:
            data = list_invoices(self.org.id, cursor=cursor)
        except GoServiceError as exc:
            return render(
                request,
                "billing/invoices/list.html",
                {"invoices": [], "error": exc.message or str(exc)},
            )
        invoices = data.get("invoices") or []
        next_cursor = data.get("next_cursor") or ""
        return render(
            request,
            "billing/invoices/list.html",
            {"invoices": invoices, "next_cursor": next_cursor},
        )


class InvoiceDetailView(OrgRequiredMixin, View):
    def get(self, request, invoice_id):
        try:
            invoice = get_invoice(invoice_id, self.org.id)
        except GoServiceError as exc:
            return render(
                request,
                "billing/invoices/detail.html",
                {"invoice": None, "error": exc.message or str(exc)},
            )
        return render(request, "billing/invoices/detail.html", {"invoice": invoice})
