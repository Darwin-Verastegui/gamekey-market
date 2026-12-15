# Design tokens

> **Status:** placeholder scaffold. The real values are extracted from
> eneba.com in a dedicated Day-1 task (SPEC §11) and replace every `TODO`
> in `frontend/src/shared/styles/tokens.css`.

## Rules

- Feature CSS uses tokens only: `var(--color-accent)`, `var(--space-4)`, etc.
- No hardcoded colors, font sizes, spacing, radii or shadows in feature code.
- Token names are stable; only their values change when the real extraction
  happens.

## Token groups

| Group | Variables | Notes |
|-------|-----------|-------|
| Colors | `--color-bg`, `--color-surface`, `--color-primary`, `--color-accent`, `--color-text`, `--color-muted`, `--color-success`, `--color-error`, `--color-border` | TODO: extracted values |
| Typography | `--font-family-base`, `--font-size-*`, `--font-weight-*` | TODO: extracted values |
| Spacing | `--space-1` … `--space-6` | TODO: extracted scale |
| Radii / shadows | `--radius-sm`, `--radius-md`, `--shadow-sm` | TODO: extracted values |
| Breakpoints | `--breakpoint-sm`, `--breakpoint-md`, `--breakpoint-lg` | Reference only; media queries must use literal px |

## Extraction checklist (Day 1)

1. Inspect eneba.com header, product cards, filter sidebar and product page.
2. Record colors (including hover/focus states), type scale, spacing, radii,
   shadows and breakpoints.
3. Fill the table above and `tokens.css`.
4. Confirm contrast ratios for text on background/surface are acceptable.
