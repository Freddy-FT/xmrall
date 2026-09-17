Status: resolved

# 03 — Settings page

**What to build:** The `/dashboard/settings/` page with two independently submittable forms. Org name saves immediately with no external sync. Profile (first name, last name, email) saves name changes immediately; an email change triggers a 24-hour token-based verification flow — a link is sent to the *new* address, the old email stays active until the merchant clicks it. Org-name logic lives in the organisations domain; user-profile logic lives in the accounts domain — the page composes them, but neither domain imports the other.

**Blocked by:** 01 (dashboard layout shell), 04 (password reset + email backend — needed so verification emails actually send)



- [x] `GET /dashboard/settings/` renders both forms pre-populated with current data
- [x] Submitting the org-name form updates `Organisation.name` and re-renders with a success message; no Go sync required
- [x] Submitting the profile form with name-only changes saves immediately and re-renders with a success message; old email unchanged
- [x] Submitting the profile form with a new email creates a verification token, sends a verification link to the new address, and shows "Check your email"; old email remains active
- [x] `GET /accounts/email-confirm/<token>/` confirms the new email, deletes the token, and redirects to settings with a success message
- [x] Expired token (> 24 h) shows a user-facing error page with a link back to settings — not a 500
- [x] A second pending-email submission replaces the previous token (delete old, create new)
- [x] Template extends `dashboard_base.html`; email confirmation page extends `base.html` (unauthenticated)
- [x] Tests cover: org-name update, name-only profile update, email change (token created, old email unchanged), email confirmation success, expired token error, second submission replaces token
