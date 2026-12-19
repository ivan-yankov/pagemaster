# 039. Spike: ascender/descender text edges against block overlaps

**Type:** feature  
**Depends on:** 002, 003  
**Read (design docs):** `docs/design/00-overview.md` (D-18), `docs/design/04-config-and-styles.md` (Spacing model), `docs/design/08-typst-backend.md` (INV-BE-3)  
**Agents:** spike-researcher

## Goal

Find out whether setting `set text(top-edge: "ascender", bottom-edge: "descender")` (instead of the Typst defaults `cap-height` / `baseline`) removes the overlaps O1 to O5 found in spikes 002 and 003, **without** any automatic `line_gap` rule at block boundaries: the space between adjacent blocks is the plain sum `A.after + B.before`.

O1 to O5 are the overlap cases the owner saw in the outputs of spikes 002 and 003. They are not listed by these names in any file yet (the only recorded one is the paragraph-to-paragraph overlap at gap 0 in backlog 003, S0.3, `spike/003-layout/out/s03-zero.values.txt`, and the comment in `spike/003-layout/s04-lists.typ`). The first step of the spike is to list O1 to O5 in Results, each with its source file and the pair of blocks involved; if they cannot be identified from the spike outputs, ask the owner before measuring.

## Scope

- `spike/039-text-edges/`: hand-written `.typ` files and a `run.sh` that reproduces every result (Typst 0.15.1, `--ignore-system-fonts` plus the fonts used in 003)
- One contact-sheet PNG in `spike/039-text-edges/out/`
- Results section of this file

## Out of scope

- No Go code.
- No change to any design document (`docs/design/`) or requirement. The spike only proposes changes in Results; `doc-keeper` is run later in a separate step if the owner accepts them.
- No change to other backlog tasks.

## Acceptance (each item is a test or a verifiable result)

- [ ] O1 to O5 are listed in Results with source file and block pair.
- [ ] With `top-edge: "ascender"`, `bottom-edge: "descender"`, native spacing zeroed as in doc 04 (INV-STY-6), and a gap of 0pt (one `v(0pt, weak: true)` or none) between any two adjacent blocks of the kinds paragraph, figure, table, display equation, code block and box (every ordered pair), no glyph or border overlaps its neighbour. Checked by measured positions (block bounds against glyph ink or line bounds), not only by eye.
- [ ] The O1 to O5 cases are rebuilt with the new edges and checked the same way.
- [ ] Text with ascenders and descenders is used on both sides of each boundary: `fgjpqy`, `ÉÅ`, Cyrillic `рдуцщ` and `бвйф`, in at least the serif and monospace fonts used in backlog 003.
- [ ] Line spacing inside a paragraph is measured with the default edges and with the new edges (baseline-to-baseline pitch for the same `par(leading:)`); Results state which default `line_gap` value with the new edges gives the same line pitch as the current default (`0.65em` with default edges), in em and in pt for 11pt body text.
- [ ] Exactly ONE contact-sheet PNG (`spike/039-text-edges/out/contact-sheet.png`) shows before (default edges) and after (new edges) for each of O1 to O5, side by side, each pair labelled with its O-number and "before"/"after", so the owner can judge in one glance.
- [ ] Results contain: per overlap a before/after verdict with evidence (command, measured values, file), the recommended `line_gap` default, and a recommendation on whether D-18 can be removed or simplified, with the list of design-doc sections `doc-keeper` would have to change (D-18 in doc 00, Spacing model in doc 04, INV-BE-3 in doc 08, and any other found).

## Done when

All acceptance items pass, the results are recorded below with evidence, no file in `docs/design/` changed, and the status in `README.md` is set to `done`.

## Results (fill in during the task)

| Question | Result and evidence | Decision |
|---|---|---|
| O1 to O5 list | | |
| Zero-gap block pairs | | |
| O1 | | |
| O2 | | |
| O3 | | |
| O4 | | |
| O5 | | |
| Line spacing and `line_gap` default | | |
| Contact sheet | | |
| D-18 recommendation | | |
