# 01: Self-host Space Grotesk and JetBrains Mono

**What to build:** Download Space Grotesk (weight 700) and JetBrains Mono (weights 400, 500, 700) as woff2 files and place them in `frontend-django_v1/static/fonts/`. No CSS or template changes in this ticket — the goal is simply to have the font assets present on disk so the next ticket's `@font-face` rules can reference them.

**Blocked by:** None (can start immediately)

**Status:** resolved

- [x] `static/fonts/SpaceGrotesk-Bold.woff2` exists (Space Grotesk weight 700)
- [x] `static/fonts/JetBrainsMono-Regular.woff2` exists (weight 400)
- [x] `static/fonts/JetBrainsMono-Medium.woff2` exists (weight 500)
- [x] `static/fonts/JetBrainsMono-Bold.woff2` exists (weight 700)
- [x] No external CDN links added to any template
- [x] Old Geist font files (`static/Geist/`) are removed
