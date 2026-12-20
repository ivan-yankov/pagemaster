# 023. Spacing and text styles in output

**Depends on:** 022, 009, 039, 040, 042  
**Read (design docs):** `docs/design/00-overview.md`, `docs/design/04-config-and-styles.md`, `docs/design/08-typst-backend.md`, `docs/design/10-fonts-and-i18n.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Apply style properties and emit computed gaps.

## Scope

- Library: font, size, colour, background, bold, italic, underline, alignment, `line_gap`, `tab_size`, keep flags
- Emitter: weak vertical space with `style.Gap` between sibling blocks; native spacing zero

## Acceptance (each item is a test or a verifiable result)

- [ ] Golden: body followed by heading emits one weak `v` of 22pt for the 4pt/18pt example (doc 04, D-18)
- [ ] First block in a flow gets no gap
- [ ] Every style property of a sample style appears in the generated output
- [ ] Integration: PDF builds with several styles (skipped without Typst)
- [ ] No overlap at 0pt gap in Libertinus Serif and Noto Serif.
- [ ] At the default configuration no two adjacent blocks touch or overlap.
- [ ] Edges are measured per font family from the built-in probe plus text.edge_probe_extra, including the code font
- [ ] Line height is identical for lines with and without tall glyphs
- [ ] No overlap at 0pt gap for the fonts used by the base template (body and code font) at 9, 11, 14 and 24pt; the test is skipped with a clear message when a font is not installed.

## Invariants covered

INV-BE-2, INV-BE-3, INV-STY-5, INV-STY-6

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
