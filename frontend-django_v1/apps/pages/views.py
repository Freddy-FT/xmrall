from django.shortcuts import render


def index_page(request):
    return render(request, "index.html")


def about_page(request):
    return render(request, "about.html")


def pricing_page(request):
    return render(request, "pricing.html")


def contact_page(request):
    return render(request, "contact.html")


def privacy_page(request):
    return render(request, "privacy.html")


def terms_page(request):
    return render(request, "terms.html")


def blog_page(request):
    return render(request, "blog.html")


def support_page(request):
    return render(request, "support.html")


def status_page(request):
    return render(request, "status.html")


def changelog_page(request):
    return render(request, "changelog.html")


def roadmap_page(request):
    return render(request, "roadmap.html")


def docs_page(request):
    return render(request, "docs.html")


def api_reference_page(request):
    return render(request, "api_reference.html")


def webhook_events_page(request):
    return render(request, "webhook_events.html")
