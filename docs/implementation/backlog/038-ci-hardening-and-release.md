# 038. CI hardening and release

**Depends on:** 035, 036, 004  
**Read (design docs):** `docs/design/12-testing.md`, `docs/design/08-typst-backend.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Reliable CI and releasable binaries.

## Scope

- CI matrix with pinned Typst for integration tests; optional Windows job allowed to fail
- Release build for Linux and macOS (and Windows best effort)
- `output.pdf_standard` option if spike task 004 allowed it
- Final pass over `requirements.en.md`: each MUST item mapped to a test or example

## Acceptance (each item is a test or a verifiable result)

- [ ] CI green on Linux and macOS
- [ ] A written checklist (in the task's Results) mapping every MUST requirement to the test or example that covers it
- [ ] Release artifacts run `pgm version` and `pgm doctor` on a clean machine

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
## Results

(Requirement coverage checklist goes here.)

