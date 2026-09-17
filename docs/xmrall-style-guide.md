# xmrall Style Guide

Paste this at the start of any session where you need something styled in the xmrall visual system — a webpage, a slide, a document, a diagram, an image prompt, whatever. It's medium-agnostic: apply the same underlying rules whether you're writing CSS, laying out a PDF, or generating an image.

## What this is

Visual identity for xmrall, a non-custodial Monero payment processing SaaS. The system is a **neobrutalist / comic** aesthetic: raw, confident, hand-built-looking — the opposite of soft SaaS-template design.

## Core visual rule

**It must not look AI-generated or template-generated.** Actively avoid the defaults every AI/template reaches for: centered symmetric layouts, purple/blue gradients, glassmorphism, soft glowing shadows, evenly-spaced 3-column grids, rounded pill badges, system-ui/Inter-style fonts, emoji used as icons, scroll-fade-in-everything, stock photography, or generic "empowering / seamless / revolutionize" language. If a choice feels like the safe, expected option, it's probably wrong for this system.

## Color

| Name | Hex | Role |
|---|---|---|
| Cream | `#f7f2e7` | Background (dominant, not white) |
| Ink | `#17140f` | Text, borders, shadows (near-black, not pure black) |
| Monero Orange | `#ff6600` | Single accent color — used deliberately, not sprinkled everywhere |

Only these three colors. No gradients. No secondary palette. Orange is the one moment of color in an otherwise ink-on-cream world — use it for the accent glyph, key CTAs, or filled emphasis blocks, not decoratively.

## Typography

- **Headlines:** Space Grotesk, Bold (weight 700) only. Letter-spacing tightened, roughly **-1px to -2px**. Headings only — never body text.
- **Body / UI text:** JetBrains Mono, weights 400 / 500 / 700 as needed. Used for everything that isn't a headline: paragraphs, labels, buttons, captions.
- **Labels/eyebrow text:** small size, letter-spacing opened up (~1–2px), uppercase, often at reduced opacity (~0.6).
- If self-hosting or embedding isn't possible, fall back to a geometric sans (headlines) + a genuine monospace (body) — never substitute a generic humanist sans like Inter for either role.

## Borders & shadows — the signature move

- **Borders:** solid, thick, ink-colored, **4–5px**. Every distinct visual block gets one.
- **Shadows:** **hard offset only** — a flat, solid-color rectangle offset from the element, e.g. `6px 6px 0 ink` or `8px 8px 0 ink`. **Never blur, never glow, never soft drop-shadow.** This is the single most important rule in the whole system — if a shadow has any blur radius, it's wrong.
- Together, border + hard offset shadow is what gives every element its "printed sticker" / comic-panel feel.

## Tilt / asymmetry

- Elements can be rotated for a hand-placed feel, but **constrained to a range of -3° to +6°** — never freeform random rotation, never anything more extreme.
- **Never rotate anything important.** Rotation is decor-only: badges, background blocks, duplicate/ghost labels. Anything the user must read or act on to complete a task — body copy, forms, inputs, buttons, errors, amounts, addresses, key data — stays at 0°.
- Layouts should be **aggressively but deliberately asymmetric**: varied element sizes, off-grid placement, elements that don't line up into neat evenly-spaced columns. This asymmetry is load-bearing to the aesthetic — don't soften it into a mostly-symmetric layout with one crooked accent.
- No centered-hero, no evenly-spaced 3-column grid, no nav-bar-style horizontal symmetry.

## Imagery

**Zero photography, illustration, stock art, or AI-generated images.** All visual weight comes from typography, solid color blocks, borders, and hard shadows. The one exception is a small typographic glyph (the Monero ɱ symbol) used near a wordmark or key CTA — treat it as a type element, not decoration, and don't overuse it.

## Motion (when the medium supports it)

- Interactive elements (buttons, etc.) should behave like a pressed physical button: on activation, the element shifts down/right and its hard shadow visually collapses toward zero, then springs back on release. Short duration, linear or ease-out — **no bounce, no overshoot**.
- Keep animation minimal elsewhere. Don't add scroll-triggered fade-ins, hover-glows, or ambient motion outside of that one "press" interaction and any single, deliberate structural transition (e.g., a CTA element becoming a fixed element on scroll). Motion budget is small and spent on purpose, not sprinkled everywhere.
- Respect reduced-motion preferences where the medium has that concept; degrade to an instant state change rather than removing the interaction.

## Copy voice

- Short, direct sentences. No hedging, no adjective stacking, no generic crypto-industry language ("empowering," "revolutionize," "seamless," "the future of finance").
- Name concrete things — Monero, wallet keys, custody, actual mechanics — instead of abstractions.
- Never imply a live/production product if the context is pre-launch; use honest, provisional language ("Join," "early access") rather than "start accepting payments today."
- First-person voice reads as more credible than corporate "we" for mission/story content — use it when the content is a genuine account, not a generic mission statement.

## Quick checklist before calling something "on-brand"

- [ ] Only cream / ink / orange used, no gradients
- [ ] Headlines in a bold geometric sans with tight tracking; body in a real monospace
- [ ] Every distinct block has a thick ink border + a flat, non-blurred offset shadow
- [ ] Layout is asymmetric, not centered or evenly gridded
- [ ] Any rotation is within -3°/+6°, decor-only, never on important content
- [ ] No photos, illustrations, stock art, or AI-generated imagery
- [ ] No soft shadows, glows, or gradients anywhere
- [ ] Copy is short, concrete, and free of generic SaaS/crypto phrasing
