# 002. Spike: numbering, counters, references

**Depends on:** 001  
**Read (design docs):** `docs/design/05-numbering-and-lists.md`, `docs/design/08-typst-backend.md`  
**Agents:** spike-researcher -> doc-keeper

## Goal

Verify that Typst-native counters with number-format functions give all required formats, and that references and the outline show the same numbers.

## Scope

- `spike/002-numbering/`
- Results below; if it fails, doc-keeper switches `docs/design/08` and `05` to the Go-side numbering fallback

## Out of scope

No Go code.

## Acceptance (each item is a test or a verifiable result)

- [ ] Heading formats render: `I.`, `1.`, `1.1.`, `1.1.1.`
- [ ] Equation format `({h1}.{n})` resets per level-1 heading; `({n})` is global
- [ ] Appendix numbering `1 2 3` and dependent counters switch correctly after an appendix start
- [ ] Figure/table counters with caption separator
- [ ] A reference shows the same displayed number as the target; the outline entries show heading numbers
- [ ] Decision: native counters (D-09) or Go-side fallback

## Done when

All acceptance items pass and the results are recorded, and the status in `README.md` is set to `done`.
Question: S0.2.
## Results (fill in during the task)

| Question | Result and evidence | Decision |
|---|---|---|
| S0.2 | | |

