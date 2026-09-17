from django.db import models
import uuid
from ..accounts.models import User

def make_org_id():
    return f"org_{uuid.uuid4()}"

# Create your models here.
class Organisation(models.Model):
    id = models.CharField(primary_key=True, default=make_org_id, editable=False)
    name = models.CharField(max_length=255, unique=True)
    created_at = models.DateTimeField(auto_now_add=True)

class Membership(models.Model):
    ADMIN = 'ADMIN'
    OWNER = 'OWNER'
    MEMBER = 'MEMBER'
    MEMBERSHIP_ROLES = (
        (ADMIN, 'admin'),
        (OWNER, 'owner'),
        (MEMBER, 'member')
    )

    id = models.UUIDField(primary_key=True, default=uuid.uuid7, editable=False)
    role = models.CharField(max_length=200, choices=MEMBERSHIP_ROLES, default=MEMBER)
    user = models.ForeignKey(User, on_delete=models.CASCADE)

    organisation = models.ForeignKey(Organisation, on_delete=models.CASCADE)
    created_at = models.DateTimeField(auto_now_add=True)

    