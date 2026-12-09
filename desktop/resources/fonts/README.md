# Bundled fonts

The app uses only these bundled faces, on macOS, Windows and Linux. It
never asks the system for a UI or code font, so an installed App keeps the
same type after an OS font change. English and Chinese use separate faces,
combined into one family list in the theme.

- `Inter-Regular.ttf`, `Inter-Medium.ttf`, `Inter-SemiBold.ttf`: family
  `Inter`, the English and numeric face. Source: Inter 3.19, SIL Open Font
  License 1.1, see `OFL-Inter.txt`.
- `NotoSansSC-Variable.ttf`: family `Noto Sans SC`, variable weight
  100–900, the Simplified Chinese face. The theme puts it after Inter, so
  only Chinese glyphs cascade to it. Source: Google Fonts
  (`ofl/notosanssc`). Copyright 2014–2021 Adobe, SIL Open Font License 1.1,
  see `OFL-NotoSansSC.txt`.
- `JetBrainsMono-Regular.ttf`: family `JetBrains Mono`, used for paths,
  commands, and identifiers; the theme adds `Noto Sans SC` after it for
  Chinese in mono text. Copyright 2020 The JetBrains Mono Project Authors,
  SIL Open Font License 1.1, see `OFL-JetBrainsMono.txt`.

`desktop/internal/appfont.Register` registers all three families at startup
from `resources/fonts`; a missing or unreadable face stops the App instead
of falling back to a system font.
