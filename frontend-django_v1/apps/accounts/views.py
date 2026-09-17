from django.shortcuts import render, redirect
from django.contrib import messages
from django.contrib.auth import login
from django.core.exceptions import ValidationError
from django.views import View
from django import forms
from .services import register_user_and_org, login_user, update_profile_name, initiate_email_change, confirm_email_change
from common.mixins import OrgRequiredMixin
from apps.organisations.services import update_org_name


class OrgNameForm(forms.Form):
    org_name = forms.CharField(
        label="Organisation name",
        max_length=255,
        widget=forms.TextInput(attrs={"class": "form-input"}),
    )


class ProfileForm(forms.Form):
    first_name = forms.CharField(
        label="First name",
        max_length=50,
        widget=forms.TextInput(attrs={"class": "form-input"}),
    )
    last_name = forms.CharField(
        label="Last name",
        max_length=50,
        widget=forms.TextInput(attrs={"class": "form-input"}),
    )
    email = forms.EmailField(
        label="Email address",
        widget=forms.EmailInput(attrs={"class": "form-input"}),
    )


class SettingsView(OrgRequiredMixin, View):
    def get(self, request):
        org_form = OrgNameForm(initial={"org_name": self.org.name})
        profile_form = ProfileForm(initial={
            "first_name": request.user.first_name,
            "last_name": request.user.last_name,
            "email": request.user.email,
        })
        return render(request, "accounts/settings.html", {
            "org_form": org_form,
            "profile_form": profile_form,
        })

    def post(self, request):
        action = request.POST.get("action")

        if action == "org":
            return self._handle_org(request)
        if action == "profile":
            return self._handle_profile(request)

        return redirect("settings")

    def _handle_org(self, request):
        org_form = OrgNameForm(request.POST)
        profile_form = ProfileForm(initial={
            "first_name": request.user.first_name,
            "last_name": request.user.last_name,
            "email": request.user.email,
        })
        if not org_form.is_valid():
            return render(request, "accounts/settings.html", {
                "org_form": org_form,
                "profile_form": profile_form,
            })
        try:
            update_org_name(self.org, org_form.cleaned_data["org_name"])
        except ValidationError as e:
            org_form.add_error("org_name", e)
            return render(request, "accounts/settings.html", {
                "org_form": org_form,
                "profile_form": profile_form,
            })
        messages.success(request, "Organisation name updated.")
        return redirect("settings")

    def _handle_profile(self, request):
        profile_form = ProfileForm(request.POST)
        org_form = OrgNameForm(initial={"org_name": self.org.name})
        if not profile_form.is_valid():
            return render(request, "accounts/settings.html", {
                "org_form": org_form,
                "profile_form": profile_form,
            })

        new_email = profile_form.cleaned_data["email"]
        email_changing = new_email != request.user.email

        try:
            update_profile_name(
                request.user,
                profile_form.cleaned_data["first_name"],
                profile_form.cleaned_data["last_name"],
            )
        except ValidationError as e:
            profile_form.add_error(None, e)
            return render(request, "accounts/settings.html", {
                "org_form": org_form,
                "profile_form": profile_form,
            })

        if email_changing:
            try:
                initiate_email_change(request.user, new_email, request)
            except ValidationError as e:
                profile_form.add_error("email", e)
                return render(request, "accounts/settings.html", {
                    "org_form": org_form,
                    "profile_form": profile_form,
                })
            messages.info(request, "Check your email to confirm your new address.")
        else:
            messages.success(request, "Profile updated.")

        return redirect("settings")


class EmailConfirmView(View):
    def get(self, request, token):
        try:
            confirm_email_change(token)
        except ValidationError as e:
            return render(request, "accounts/email_confirm_error.html", {"error": e.message})
        messages.success(request, "Email address confirmed successfully.")
        return redirect("settings")


def home(request):
    return render(request, 'home.html')


def login_page(request):
    if request.user.is_authenticated:
        return redirect('/home/')

    if request.method == "POST":
        email = request.POST.get('email')
        password = request.POST.get('password')
        try:
            user = login_user(request, email, password)
            login(request, user)
            return redirect('/home')
        except ValidationError as e:
            messages.error(request, e.messages)
            return redirect('/login/')

    return render(request, 'login.html')


def register_page(request):
    if request.user.is_authenticated:
        return redirect('/home/')

    if request.method == 'POST':
        first_name = request.POST.get('first_name')
        last_name = request.POST.get('last_name')
        email = request.POST.get('email')
        organisation_name = request.POST.get('organisation_name')
        password = request.POST.get('password')
        try:
            register_user_and_org(last_name, first_name, email, organisation_name, password)
            messages.info(request, "Account created Successfully!")
            return redirect('/login/')
        except ValidationError as e:
            messages.error(request, e.messages)
            return redirect('/register/')

    return render(request, 'register.html')

