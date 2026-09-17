from django.urls import path

from .views import ApiKeyCreateView, ApiKeyListView, ApiKeyRevokeView, DashboardHomeView, InvoiceDetailView, InvoiceListView, WalletCreateView, WalletListView

urlpatterns = [
    path("", DashboardHomeView.as_view(), name="dashboard_home"),
    path("wallets/", WalletListView.as_view(), name="wallet_list"),
    path("wallets/create/", WalletCreateView.as_view(), name="wallet_create"),
    path("api-keys/", ApiKeyListView.as_view(), name="api_key_list"),
    path("api-keys/create/", ApiKeyCreateView.as_view(), name="api_key_create"),
    path("api-keys/<str:key_id>/revoke/", ApiKeyRevokeView.as_view(), name="api_key_revoke"),
    path("invoices/", InvoiceListView.as_view(), name="invoice_list"),
    path("invoices/<str:invoice_id>/", InvoiceDetailView.as_view(), name="invoice_detail"),
]
