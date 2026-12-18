# 034. `pgm add` (optional)

**Depends on:** 033  
**Read (design docs):** `docs/design/11-project-layout.md`, `docs/design/09-cli.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Add a chapter or appendix file and register it in `pgm.yml`.

## Scope

- `pgm add chapter <slug>`, `pgm add appendix <slug>`

## Out of scope

Optional (MAY).

## Acceptance (each item is a test or a verifiable result)

- [ ] File `chapters/NN-<slug>.md` created with next number and a heading
- [ ] `content:` list updated by text-level append; comments and order preserved
- [ ] Refuses to overwrite an existing file

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
