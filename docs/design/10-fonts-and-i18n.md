# 10. Fonts and localisation

## Fonts

- Resolution order for the build: project `fonts/` (via `--font-path`), then system fonts unless `fonts.ignore_system: true` (recommended for reproducible builds, requires bundled fonts).
- Styles name font families; `font.fallback: [..]` list is supported. A family not found is a warning `W-FONT-MISSING` with the fallback actually used (from `pgm fonts`).
- PageMaster does not bundle fonts. Users put font files in the project `fonts/` directory. Recommended open-licensed families with Cyrillic coverage (candidates, to be confirmed in spike S0.1, backlog 001): Noto Serif/Sans/Sans Mono, PT Serif, Source Serif, DejaVu, Liberation. Check licence and Bulgarian `locl` forms before recommending.
- Monospace and proportional fonts both work because offsets are lengths (INV-NUM-6).
- Platform notes: Linux and macOS system font locations differ; the font discovery code lives only in `internal/fonts`. Windows best effort.
- INV-FONT-1: PDF embeds all used fonts (engine behaviour; checked in integration test).

## Language

- `language: bg` in `pgm.yml` is passed to the engine as `lang` so that Bulgarian letter forms (OpenType `locl`) are used when the font provides them. No PageMaster code is needed beyond passing it; documentation recommends suitable fonts.
- Hyphenation off (FW-01), straight quotes (FW-02).

## Locale files

`assets/locales/bg.yml` and `en.yml` embedded (loaded by `internal/i18n`); project `locales/<lang>.yml` overrides keys.

```yaml
names:
  chapter: "Глава"
  appendix: "Приложение"
  figure: "Фигура"
  table: "Таблица"
  scheme: "Схема"
  equation: "Формула"
  contents: "Съдържание"
  list_of_figures: "Списък на фигурите"
  list_of_tables: "Списък на таблиците"
  bibliography: "Литература"
  abstract: "Резюме"
  keywords: "Ключови думи"
```

- INV-I18N-1: No user-visible label is hard-coded in Go or Typst; everything comes from locale keys. Missing key = error with the key name.
