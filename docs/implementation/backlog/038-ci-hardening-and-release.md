# 038. CI hardening and release

**Depends on:** 035, 036, 004  
**Read (design docs):** `docs/design/12-testing.md`, `docs/design/08-typst-backend.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Reliable CI and releasable binaries.

## Scope

- CI matrix with pinned Typst for integration tests; optional Windows job allowed to fail
- Release build for Linux and macOS (and Windows best effort)
- `output.pdf_standard` option (R-OUT-2, doc 04): `null` (default) or one of `a-2b`, `a-2u`, `a-3b`, `a-3u`, `a-4`, validated at config load and passed to Typst `--pdf-standard` (doc 08)
- Final pass over `requirements.en.md`: each MUST item mapped to a test or example

## Acceptance (each item is a test or a verifiable result)

- [ ] CI green on Linux and macOS
- [ ] A written checklist (in the task's Results) mapping every MUST requirement to the test or example that covers it
- [ ] Release artifacts run `pgm version` and `pgm doctor` on a clean machine
- [ ] Test: each allowed `output.pdf_standard` value (`null`, `a-2b`, `a-2u`, `a-3b`, `a-3u`, `a-4`) is accepted and reaches the Typst invocation (`--pdf-standard` only when not `null`)
- [ ] Integration test: real Typst runs once per allowed `output.pdf_standard` value and writes a PDF (skipped without Typst)
- [ ] Test: a value outside the list (e.g. `a-1a`, `ua-1`) is rejected with `E-CFG-VALUE`
- [ ] The PDF/A output of a document with `keep_together` blocks in grid cells (doc 08, How blocks are drawn) is checked with a PDF/A validator, and the result is recorded in Results

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
## Results

(Requirement coverage checklist goes here.)

