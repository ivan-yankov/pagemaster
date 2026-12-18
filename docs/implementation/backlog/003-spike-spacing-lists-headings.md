# 003. Spike: spacing sums, list and heading layout

**Depends on:** 001  
**Read (design docs):** `docs/design/04-config-and-styles.md`, `docs/design/05-numbering-and-lists.md`  
**Agents:** spike-researcher -> doc-keeper

## Goal

Verify the layout primitives for gap sums, hanging indent lists, and hanging indent headings.

## Scope

- `spike/003-layout/`
- Results below

## Out of scope

No Go code.

## Acceptance (each item is a test or a verifiable result)

- [ ] S0.3: weak vertical space between blocks equals the computed sum of gaps and is dropped at page and column breaks; native block spacing can be zeroed
- [ ] S0.4: the normative example of `requirements.en.md` section 4 is reproduced with measured marker width, hanging indent and scope offsets, in a proportional and a monospace font
- [ ] S0.5: headings with measured number width and multi-line titles align continuation under the title start
- [ ] A short note on which Typst primitives were used (grid, box, par hanging-indent, ...)

## Done when

All acceptance items pass and the results are recorded, and the status in `README.md` is set to `done`.
Questions: S0.3, S0.4, S0.5.
## Results (fill in during the task)

| Question | Result and evidence | Decision |
|---|---|---|
| S0.3 | | |
| S0.4 | | |
| S0.5 | | |

