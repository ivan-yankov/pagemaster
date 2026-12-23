# 022. Emitter core and first PDF

**Depends on:** 012, 021, 007, 042, 043, 044, 045  
**Read (design docs):** `docs/design/08-typst-backend.md`, `docs/design/01-architecture.md`, `docs/design/09-cli.md`, `docs/design/12-testing.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Generate Typst for plain text documents and build a PDF with `pgm build`.

## Scope

- `internal/emit/`: escaping, `resolved.typ` generator (styles and layout data), `main.typ`, `body.typ`, source map
- `assets/typst/pgm.typ`: `pm-setup`, `pm-p`
- `pgm build`: check, emit, compile, map diagnostics; flags `--typst-path` and `--allow-typst-mismatch`; `*typst.EnvError` gives exit code 3
- Explicit `hyphenate: false`, `smartquote` off, `lang` from config

## Acceptance (each item is a test or a verifiable result)

- [ ] Property test: random printable text never changes meaning in Typst (escaping round trip)
- [ ] Golden test of `body.typ` and `resolved.typ` for a small document
- [ ] Integration: a plain Bulgarian document builds to a PDF (skipped without Typst)
- [ ] A Typst error is reported at the Markdown file and line through the source map
- [ ] Generated files are written only under `build/`
- [ ] `pgm build` on a valid project exits with 3 and prints the install hint when Typst is missing, when it has the wrong version, and when `--typst-path` is unusable (fake `typst`)
- [ ] `--typst-path` selects the binary; `--allow-typst-mismatch` prints `W-TYPST-VERSION` and the build continues
- [ ] Integration: two `pgm build` runs of one project, with different `SOURCE_DATE_EPOCH` values, give byte-identical PDFs (skipped without Typst)

## Invariants covered

INV-ARCH-1, INV-BE-1, INV-BE-6, INV-BE-7, INV-SRC-5

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
