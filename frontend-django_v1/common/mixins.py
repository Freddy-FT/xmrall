from django.contrib.auth.mixins import LoginRequiredMixin
from django.core.exceptions import PermissionDenied

from apps.organisations.models import Membership


class OrgRequiredMixin(LoginRequiredMixin):
    """
    Ensures the request user is authenticated and has an Organisation via a
    Membership row. Sets self.org on the view. Raises PermissionDenied (403)
    when the user has no Membership, rather than letting DoesNotExist bubble
    to a 500.
    """

    org = None

    def dispatch(self, request, *args, **kwargs):
        if not request.user.is_authenticated:
            return super().dispatch(request, *args, **kwargs)
        try:
            membership = Membership.objects.select_related("organisation").get(
                user=request.user
            )
            self.org = membership.organisation
        except Membership.DoesNotExist:
            raise PermissionDenied("No organisation membership found for this account.")
        return super(LoginRequiredMixin, self).dispatch(request, *args, **kwargs)
