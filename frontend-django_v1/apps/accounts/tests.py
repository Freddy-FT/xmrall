import pytest
from django.core import mail
from django.contrib.auth import get_user_model
from django.urls import reverse

User = get_user_model()


@pytest.fixture
def user(db):
    return User.objects.create_user(
        email="test@example.com",
        password="securepass123!",
        first_name="Test",
        last_name="User",
    )


@pytest.mark.django_db
def test_password_reset_sends_email_for_known_address(user, client):
    response = client.post(reverse("password_reset"), {"email": user.email})

    assert response.status_code == 302
    assert response["Location"].endswith(reverse("password_reset_done"))
    assert len(mail.outbox) == 1
    assert user.email in mail.outbox[0].to


@pytest.mark.django_db
def test_password_reset_done_page_shown_for_unknown_address(client):
    response = client.post(reverse("password_reset"), {"email": "nobody@example.com"})

    assert response.status_code == 302
    assert response["Location"].endswith(reverse("password_reset_done"))
    assert len(mail.outbox) == 0


@pytest.mark.django_db
def test_password_reset_confirm_sets_new_password(user, client):
    from django.contrib.auth.tokens import default_token_generator
    from django.utils.http import urlsafe_base64_encode
    from django.utils.encoding import force_bytes

    uid = urlsafe_base64_encode(force_bytes(user.pk))
    token = default_token_generator.make_token(user)

    url = reverse("password_reset_confirm", kwargs={"uidb64": uid, "token": token})
    response = client.get(url)
    assert response.status_code == 302

    redirect_url = response["Location"]
    new_password = "newsecurepass456!"
    response = client.post(redirect_url, {
        "new_password1": new_password,
        "new_password2": new_password,
    })

    assert response.status_code == 302
    assert response["Location"].endswith(reverse("password_reset_complete"))

    user.refresh_from_db()
    assert user.check_password(new_password)
