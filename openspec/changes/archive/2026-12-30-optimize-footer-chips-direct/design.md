# Design

- In `renderFooterChips`: `profile := lipgloss.ColorProfile().Name()`.  For
  each hint:
  - TrueColor: `writeStyledOpen(&sb, lavender, "", true); sb.WriteString("❮");
    sb.WriteString(h.key); sb.WriteString("❯"); sb.WriteString("\x1b[0m")`
    and `writeStyledOpen(&sb, overlay0, "", false); sb.WriteString(" ");
    sb.WriteString(h.label); sb.WriteString("  "); sb.WriteString("\x1b[0m")`.
  - Ascii: plain "❮" + key + "❯" + " " + label + "  ".
  - default: existing `writeStyled` calls.
