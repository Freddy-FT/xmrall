from django.urls import path
from .views import (
    index_page,
    about_page,
    pricing_page,
    contact_page,
    privacy_page,
    terms_page,
    blog_page,
    support_page,
    status_page,
    changelog_page,
    roadmap_page,
    docs_page,
    api_reference_page,
    webhook_events_page,
)

urlpatterns = [
    path("", index_page, name="index_page"),
    path("about/", about_page, name="about"),
    path("pricing/", pricing_page, name="pricing"),
    path("contact/", contact_page, name="contact"),
    path("privacy/", privacy_page, name="privacy"),
    path("terms/", terms_page, name="terms"),
    path("blog/", blog_page, name="blog"),
    path("support/", support_page, name="support"),
    path("status/", status_page, name="status"),
    path("changelog/", changelog_page, name="changelog"),
    path("roadmap/", roadmap_page, name="roadmap"),
    path("docs/", docs_page, name="docs"),
    path("docs/api/", api_reference_page, name="api_reference"),
    path("docs/webhooks/", webhook_events_page, name="webhook_events"),
]
