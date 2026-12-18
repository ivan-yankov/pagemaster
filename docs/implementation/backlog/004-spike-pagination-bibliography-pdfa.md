# 004. Spike: keep rules, columns, bibliography, PDF standards

**Depends on:** 001  
**Read (design docs):** `docs/design/06-page-layout.md`, `docs/design/07-math-refs-bibliography.md`  
**Agents:** spike-researcher -> doc-keeper

## Goal

Verify pagination controls, bibliography behaviour with Cyrillic, PDF/A and tagged PDF options, and the running chapter title.

## Scope

- `spike/004-pagination/`
- Results below; update docs 06, 07 and future-work FW-10 through doc-keeper

## Out of scope

No Go code.

## Acceptance (each item is a test or a verifiable result)

- [ ] S0.6: keep-with-next and keep-together behave as expected on three test pages; two-column layout with a figure and equation
- [ ] S0.7: BibTeX input, a citation style choice, and Cyrillic sort order checked; available styles listed
- [ ] S0.8: available PDF standard options in the pinned version; one PDF/A and one tagged output produced and validated if a checker exists
- [ ] S0.10: header can show the current level-1 heading text; if not, `{chapter}` is dropped from v1 (record the decision)

## Done when

All acceptance items pass and the results are recorded, and the status in `README.md` is set to `done`.
Questions: S0.6, S0.7, S0.8, S0.10.
## Results (fill in during the task)

| Question | Result and evidence | Decision |
|---|---|---|
| S0.6 | | |
| S0.7 | | |
| S0.8 | | |
| S0.10 | | |

