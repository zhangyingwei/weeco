# Inter

The app ships Inter for Windows and Linux, where macOS's system font is not
available. macOS keeps the system font (SF) by design.

- Family: Inter, weights 400 (Regular), 500 (Medium), 600 (SemiBold).
- Source: the `inter-ui` npm package 3.19.3 (Inter 3.19), full web faces
  converted from WOFF2 to TTF with fontTools. Each face has 2,505 glyphs;
  CJK and a few symbols such as arrows are not in Inter and fall back to
  the system font.
- Copyright 2016 The Inter Project Authors, https://github.com/rsms/inter
- License: SIL Open Font License 1.1, see OFL.txt. The fonts are registered
  by desktop/internal/appfont at startup with ui.RegisterFont.
