# 040. Spike: constant measured text edges per font

**Type:** feature  
**Depends on:** 039  
**Read (design docs):** `docs/design/00-overview.md` (D-18), `docs/design/04-config-and-styles.md` (Spacing model: text edges, `line_gap`, known limitation), `docs/design/08-typst-backend.md` (INV-BE-2, INV-BE-3), `docs/design/10-fonts-and-i18n.md`  
**Agents:** spike-researcher

## Goal

Find out whether constant text edges, measured once per font in Typst, make adjacent blocks overlap-free at a 0pt gap for any font, including fonts whose glyphs reach above the Typst ascender (DejaVu Sans Mono, backlog 039, FW-16).

Method (all in Typst, no font file parsing in Go):

1. Use one fixed probe string with Latin and Cyrillic capitals with diacritics, descender letters, digits, brackets and Greek letters with accents (for example `ÉÅÖŃŻ ЙЁ бвйф fgjpqy рдуцщ 0123456789 ()[]{} ΆΈΉΊΌΎΏ ΐΰ`; the final string is recorded in Results).
2. Per font, measure the probe twice at 100pt: once with `top-edge: "bounds"`, `bottom-edge: "baseline"` (gives the top extent) and once with `top-edge: "baseline"`, `bottom-edge: "bounds"` (gives the bottom extent).
3. Convert both to em ratios (divide by 100pt) and set `set text(top-edge: <ratio>em, bottom-edge: -<ratio>em)` as constant lengths for that font (sign as Typst requires; record it).

## Scope

- `spike/040-measured-edges/`: hand-written `.typ` files and a `run.sh` that reproduces every result (Typst 0.15.1, `--ignore-system-fonts`, explicit `--font-path` for each font that is not built in; record provenance and sha256 of every font file used, as in backlog 039)
- The same 49-pair zero-gap harness as backlog 039 (`spike/039-text-edges/e1-pairs.typ`, `pm-edges.typ`, ink measurement per block with the other block hidden), copied or referenced, with the measured edges as a new edge mode; borders inside the frame and `code` padding 2pt as in doc 04
- Exactly one contact-sheet PNG in `spike/040-measured-edges/out/`
- Results section of this file

## Out of scope

- No Go code, and no font file parsing in Go.
- No change to any design document (`docs/design/`) or requirement. The spike only proposes changes in Results; `doc-keeper` is run later in a separate step if the owner accepts them.
- No change to other backlog tasks.
- Fonts not listed below.

## Acceptance (each item is a test or a verifiable result)

- [ ] The 49-pair zero-gap matrix (same harness as backlog 039) is re-run with the measured edges for Libertinus Serif, Noto Serif, DejaVu Sans Mono, DejaVu Serif, Inter, Fira Sans, Crimson Text, FreeSerif, Cardo and Gelasio, at 9, 11, 14 and 24pt. A check in `run.sh` proves that no text in any block wraps, so every line of the probe text is tested. Results give the max intrusion in pt per font and size (a table of 10 fonts x 4 sizes); intrusion over 0.25pt counts as overlap.
- [ ] Line height is identical for a line with tall glyphs and a line without them, measured with `measure()`, per font and size; the check is recorded as PASS/FAIL in an `out/*.checks.txt` file.
- [ ] The cause of the residual intrusion in Crimson Text and FreeSerif seen in a quick prototype (about 1pt and 2.5pt at 9 to 11pt) is found and shown with evidence (glyph, measured values, file), or Results state with evidence that it cannot be fixed with constant measured edges.
- [ ] Results state the `line_gap` default that keeps the look close to the current pitch (doc 04, `line_gap` bullet), per font family if it differs, in em and in pt at 11pt.
- [ ] Results say whether the probe string must be configurable, and list which characters outside the probe can still overshoot the measured edges (with at least one measured example if any exist).
- [ ] Exactly ONE contact-sheet PNG (`spike/040-measured-edges/out/contact-sheet.png`) shows, on one page, the per-font, per-size result (max intrusion, overlap yes/no) and visual examples of the worst pairs, labelled by font and size.
- [ ] Results end with a verdict, worded exactly as either "constant measured edges are sufficient" or "not sufficient because: <reason>", plus the list of design-doc sections `doc-keeper` would have to change if the owner accepts the result.

## Done when

All acceptance items pass, the results are recorded below with evidence, no file in `docs/design/` changed, and the status in `README.md` is set to `done`.

## Results (fill in during the task)

| Question | Result and evidence | Decision |
|---|---|---|
| Probe string and measured edges per font | | |
| 49-pair matrix, max intrusion per font and size | | |
| No-wrap check | | |
| Line height with and without tall glyphs | | |
| Crimson Text and FreeSerif residual intrusion | | |
| `line_gap` default | | |
| Probe configurable; characters that still overshoot | | |
| Contact sheet | | |
| Verdict and doc-keeper sections | | |
