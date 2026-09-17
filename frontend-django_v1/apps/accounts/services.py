from django.shortcuts import redirect
from django.contrib.auth import authenticate, login
from django.contrib.auth.password_validation import validate_password
from django.contrib.auth import get_user_model
from django.core.validators import validate_email
from django.core.exceptions import ValidationError
from django.core.mail import send_mail
from django.db import transaction, IntegrityError
from django.urls import reverse
from apps.organisations.models import Organisation, Membership
from core import go_client

User = get_user_model()

def register_user_and_org(last_name, first_name, email, organisation_name, password):
    try:
        validate_email(email)
    except ValidationError:
        raise ValidationError("Please enter a valid email address")

    try:
        validate_password(password)
    except ValidationError as e:
        raise ValidationError(e.messages)

    with transaction.atomic():
    # Just some user creation with atomic
        try:
            user = User.objects.create_user(
                first_name=first_name,
                last_name=last_name,
                email=email,
                password=password
            )
        except IntegrityError as e:
            print(str(e))
            raise ValidationError("Email already exists")

        org = Organisation.objects.create(name=organisation_name)
        Membership.objects.create(
            user=user, 
            organisation=org,
            role=Membership.OWNER
        )
        transaction.on_commit(lambda: sync_org_to_go(org))
        
    return True

def sync_org_to_go(org):
    go_client.sync_organisation(org.id, org.name)

def login_user(request, email, password):
    if not User.objects.filter(email=email).exists():
        raise ValidationError('Invalid email')
    
    user = authenticate(request, email=email, password=password)
    
    if user is None:
        raise ValidationError("Invalid Password")
    return user
    

def update_profile_name(user, first_name: str, last_name: str) -> None:
    """Save first/last name changes for a User."""
    user.first_name = first_name.strip()
    user.last_name = last_name.strip()
    user.save(update_fields=["first_name", "last_name"])


def initiate_email_change(user, new_email: str, request) -> None:
    """
    Begin an email change flow. Creates (or replaces) an EmailVerificationToken
    and sends a confirmation link to new_email. The old email stays active until
    confirm_email_change is called.
    """
    from .models import EmailVerificationToken

    try:
        validate_email(new_email)
    except ValidationError:
        raise ValidationError("Please enter a valid email address.")

    if User.objects.exclude(pk=user.pk).filter(email=new_email).exists():
        raise ValidationError("That email address is already in use.")

    token_obj = EmailVerificationToken.create_for_user(user, new_email)

    confirm_url = request.build_absolute_uri(
        reverse("email_confirm", kwargs={"token": token_obj.token})
    )
    send_mail(
        subject="Confirm your new email address — XmrAll",
        message=f"Click the link below to confirm your new email address:\n\n{confirm_url}\n\nThis link expires in 24 hours.",
        from_email=None,
        recipient_list=[new_email],
    )


def confirm_email_change(token_str: str) -> User:
    """
    Confirm the email change identified by token_str. Updates the user's email,
    deletes the token, and returns the user. Raises ValidationError for missing or
    expired tokens.
    """
    from .models import EmailVerificationToken

    try:
        token_obj = EmailVerificationToken.objects.select_related("user").get(token=token_str)
    except EmailVerificationToken.DoesNotExist:
        raise ValidationError("This confirmation link is invalid.")

    if token_obj.is_expired():
        raise ValidationError("This confirmation link has expired.")

    user = token_obj.user
    user.email = token_obj.new_email
    user.save(update_fields=["email"])
    token_obj.delete()
    return user
