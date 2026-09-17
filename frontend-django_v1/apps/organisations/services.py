from django.core.exceptions import ValidationError

from .models import Organisation


def update_org_name(org, new_name: str) -> None:
    """Save a new name for the Organisation. Raises ValidationError on duplicates."""
    new_name = new_name.strip()
    if not new_name:
        raise ValidationError("Organisation name cannot be blank.")
    if Organisation.objects.exclude(pk=org.pk).filter(name=new_name).exists():
        raise ValidationError("That organisation name is already taken.")
    org.name = new_name
    org.save(update_fields=["name"])
