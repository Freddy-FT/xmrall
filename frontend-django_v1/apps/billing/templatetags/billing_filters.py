from django import template

register = template.Library()

_PICO_PER_XMR = 10**12


@register.filter
def pico_to_xmr(value):
    """Convert piconeroes (integer) to a human-readable XMR string."""
    try:
        return f"{int(value) / _PICO_PER_XMR:.12f}".rstrip("0").rstrip(".")
    except (TypeError, ValueError):
        return value
