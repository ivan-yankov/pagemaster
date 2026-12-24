# 022. Emitter core and first PDF

**Depends on:** 012, 021, 007, 042, 043, 044, 045  
**Read (design docs):** `docs/design/08-typst-backend.md`, `docs/design/01-architecture.md`, `docs/design/04-config-and-styles.md` (pgm.yml defaults, Config error codes), `docs/design/09-cli.md`, `docs/design/10-fonts-and-i18n.md` (Language), `docs/design/12-testing.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Generate Typst for plain text documents and build a PDF with `pgm build`.

## Scope

- `internal/emit/`: escaping, `resolved.typ` generator (styles and layout data), `main.typ`, `body.typ`, source map
- `assets/typst/pgm.typ`: `pm-setup`, `pm-p`
- `pgm build`: check, emit, compile, map diagnostics; flags `--typst-path` and `--allow-typst-mismatch`; `*typst.EnvError` gives exit code 3
- Explicit `hyphenate: false`, `smartquote` off, `lang` from config
- Emitted nodes: `Document`, `Paragraph` and `Text` only; every other node is `E-EMIT-UNSUPPORTED` (INV-BE-8). `Paragraph.Indent = true` is also an error until task 025
- Locale strings and numbering patterns in `resolved.typ` are not part of this task; they come with task 024
- `internal/project`: validation of the output name (doc 04, "Output name")

## Acceptance (each item is a test or a verifiable result)

- [x] Property test: random printable text never changes meaning in Typst (escaping round trip)
- [x] Golden test of `body.typ` and `resolved.typ` for a small document
- [x] Integration: a plain Bulgarian document builds to a PDF (skipped without Typst)
- [x] A Typst error is reported at the Markdown file and line through the source map
- [x] Generated files are written only under `build/`
- [x] `pgm build` on a valid project exits with 3 and prints the install hint when Typst is missing, when it has the wrong version, and when `--typst-path` is unusable (fake `typst`)
- [x] `--typst-path` selects the binary; `--allow-typst-mismatch` prints `W-TYPST-VERSION` and the build continues
- [x] Integration: two `pgm build` runs of one project, with different `SOURCE_DATE_EPOCH` values, give byte-identical PDFs (skipped without Typst)

## Invariants covered

INV-ARCH-1, INV-BE-1, INV-BE-6, INV-BE-7, INV-BE-8, INV-SRC-5

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: docs 08 (Diagnostics, "No usable font") and 10 (Fonts) say `pgm` treats a build without any usable font as an error, but there is no code for it and `pgm build` (internal/cli/build.go) does not check it: with a Typst 0.15.1 that has no embedded fonts and `fonts.ignore_system: true` it prints nothing, exits with 0 and writes a PDF without text. The official pinned binary always has embedded fonts (D-14), so this needs another build of Typst. Decide: define a code and a check, or correct both docs to say why the case cannot occur
- [x] (code: reported) later: remove the skip of `TestIntegrationMissingFont` (internal/cli/build_integration_test.go) in task 023, which applies the font family; without the skip it fails now, because Typst gives no warning
- [x] (code: reported) later: `W-FONT-MISSING` does not name the fallback font that is used, as doc 10 (Fonts) requires. It needs the font list of task 036, but the scope of 036 does not mention the build
- [x] (code: reported) later: an output name with a NUL character, or one longer than the file system allows (130 Cyrillic letters), passes `pgm check` and fails in `pgm build` with `E-BUILD-WRITE` and a hint about permissions and free space; a name with a line end is accepted and gives such a file. Doc 04 "Output name" (D-41) does not exclude control characters
- [x] (code: reported) new-task: `pgm build --strict` (docs 01 Error policy and 09 Common flags) has no task; `pgm build` rejects the flag with exit code 2. The flags `--out`, `--verbose` and `--keep-build` in doc 09 have no definition and no task; the owner must decide whether to define or remove them (also named in docs/user/*/cli.md)
- [x] (task 052) new-task: no task owns emitting emphasis, strong and underline. Until then they are `E-EMIT-UNSUPPORTED`
- [x] (code: reported) new-task: no task owns emitting block quotes (suggested: 023) or inline math (suggested: 026). Until then they are `E-EMIT-UNSUPPORTED`
- [x] (code: reported) new-task: the first golden test of 023 has a heading after body text, but headings are emitted only from 024 on; change the example or move the test
- [x] (doc applied) new-task: 033 requires a new `article` and `book` project to build, but their samples (doc 11) have headings, lists, formulas, references, figures, tables, page numbering sections, citations and footnotes. Its dependencies (022, 020, 049) lack the tasks that emit them: 025 and 028-031, and through them 023, 024, 026 and 027
- [x] (doc applied) new-task: 051 requires golden tests of raw blocks in a list item, a block quote and a div, but depends only on 012, 017 and 022. Lists come with 025, divs with 028, and block quotes have no task
- [x] (code: reported) new-task: 024 must give `emit.Typst` the locale (`i18n.Locale`), because the locale strings of `resolved.typ` come with 024 and doc 01, stage 5, has no such argument. It must also decide what happens when a label is needed and `language` is not set; docs 01 and 10 do not say
- [x] (code: reported) new-task: doc 10 (Fonts) says the list `font.fallback` is supported, but `config.Font` (internal/config/schema.go) has no such key, so it is `E-CFG-UNKNOWN-KEY`, and no task adds it. Decide before 023, which emits the font, or remove it from doc 10
- [x] (doc applied) later: 033: check `pgm init --name` against the output name rule (doc 04, D-41), because the name also gives the default `output.file`; doc 11 does not say so
- [x] (code: reported) later: 046 (line 26, "with its table row extended") and 048 (line 63, "invalid value from a fixed set") refer to the old meaning of `E-CFG-VALUE`; doc 04 now says "value not allowed for this key"
- [x] (code: reported) later: `make golden-update` and `go test ./... -update` (doc 12) exit with an error, because only `internal/cli`, `internal/emit` and `internal/md` define the flag `-update`; the golden files of these three are updated
- [x] (code: reported) later: no test runs a real Typst error through the source map. The comment of `TestBuildMapsTypstMessages` (internal/cli/build_test.go) says plain text gives no Typst error, but a character without a glyph does with `output.pdf_standard: a-2b` and `fonts.ignore_system: true` (U+12000 gives `m.md:5: error E-TYPST-COMPILE: ...`, correct). Add it as an integration test
- [x] (code: reported) later: no test pins that `escape` (internal/emit/escape.go) replaces U+2028, U+000B and the other Unicode line ends. Without U+2028 in `markupSpace` all tests pass, but Typst counts more lines than the source map and the error above is reported at `build/body.typ`. Add these characters to `TestINV_BE_7` or to the integration test
- [x] (code: reported) later: `pgm build --typst-path ""` (for example from an unset shell variable) is silently the same as no flag, so another Typst is used; an unusable path should give exit code 3
- [x] (code: reported) later: a content file named like a generated file in `build/` (`content: [build/body.typ]`) is overwritten without a message. Doc 11 (Referenced paths) does not exclude `build/`
- [x] (doc applied) later: doc 08 (Generated files) says the PDF is replaced, but not that the old PDF is deleted before Typst runs, so there is no PDF after a failed Typst run, while a build that stops earlier keeps the old one. The behaviour is right; state it
- [x] (doc applied) later: refusing a `build` that is a symbolic link (`E-BUILD-WRITE`, doc 08) is a user-visible rule without an entry in the decision log (doc 00); the owner should confirm it
- [x] (doc applied) later: small doc gaps: doc 01 (Generated files) does not list `pgm.typ`; doc 09 shows no flags in the `pgm build` row and says only for `pgm check` that flags come before the directory
- [x] (doc applied) later: the hint of `E-FONT-NONE` in doc 10 (Fonts) names Typst 0.15.1 literally, while the code uses `PinnedTypstVersion`; update doc 10 when the pinned version (D-14) changes
- [x] (code: reported) later: the open `new-task` line of 042 about validating `name` and `output.file` is done here (doc 04 "Output name", D-41, `internal/project/output_name.go`); tick it in 042 so that `/followups` does not create a task for it
- [x] (doc applied) later: `pm-setup` (assets/typst/pgm.typ) measures only the letter `x`, so a Typst without embedded fonts gives `E-FONT-NONE` also when the only font has Cyrillic letters but no `x`, although the text would be printed (checked with a font reduced to U+0400-04FF). This cannot happen with the official binary; doc 08 describes the method but not this limit. State it, or measure more letters
