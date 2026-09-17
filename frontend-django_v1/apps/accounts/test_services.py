import pytest
from .services import register_user_and_org
from apps.organisations.models import Organisation
from django.contrib.auth import get_user_model

User = get_user_model()

@pytest.mark.django_db
def test_registration():    
    result = register_user_and_org("test", "test_name", "a@a.com", "test_name_org", "123apas/ajdc")
    assert result is True
    assert User.objects.filter(first_name="test_name").exists()
    assert Organisation.objects.filter(name="test_name_org").exists()

@pytest.mark.django_db
def test_organisation_id_has_org_prefix():
    register_user_and_org("doe", "jane", "jane@example.com", "jane_org", "123apas/ajdc")
    org = Organisation.objects.get(name="jane_org")
    assert org.id.startswith("org_")