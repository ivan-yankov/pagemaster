# 001. Spike: Typst environment, fonts, diagnostics

**Depends on:** none  
**Read (design docs):** `docs/design/08-typst-backend.md`, `docs/design/10-fonts-and-i18n.md`  
**Agents:** spike-researcher -> doc-keeper

## Goal

Choose the Typst version to pin; learn how fonts are found on Linux and macOS; check Bulgarian letter forms; capture the format of Typst error messages.

## Scope

- `spike/001-environment/` with `.typ` samples and `run.sh`
- Results below; update design docs 08 and 10 through doc-keeper

## Out of scope

No Go code.

## Acceptance (each item is a test or a verifiable result)

- [ ] Pinned Typst version chosen and written in Results (exact version string, install command for Linux and macOS)
- [ ] `--font-path` and `--ignore-system-fonts` behaviour confirmed with a sample
- [ ] A PDF with Bulgarian text and `lang: bg` is produced; letter forms checked by eye (v, g, d, zh, i, k, l, p, t, ts, ch, sh, sht, yu) and the font used is named
- [ ] Candidate open-licensed Cyrillic fonts listed with licence
- [ ] Three real Typst error outputs saved in `spike/001-environment/errors/`; the pattern giving file, line, column, message is documented

## Done when

All acceptance items pass and the results are recorded, and the status in `README.md` is set to `done`.
Questions: S0.1 (version, fonts, `locl`), S0.9 (diagnostic format).
## Results (fill in during the task)

| Question | Result and evidence | Decision |
|---|---|---|
| S0.1 | | |
| S0.9 | | |

