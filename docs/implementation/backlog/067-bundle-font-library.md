# 067. Bundle a font library and install the template fonts

**Type:** change  
**Depends on:** 033, 036, 037, 038, 066  
**Read (design docs):** `docs/design/00-overview.md` (Decision log: D-13, D-14, D-16, D-18, D-38, D-66), `docs/design/02-repository-structure.md`, `docs/design/09-cli.md` (`pgm init`, `pgm fonts`, Errors of `pgm init`), `docs/design/10-fonts-and-i18n.md` (Fonts), `docs/design/11-project-layout.md` (Scaffolding command, Structure created by, Templates), `docs/design/12-testing.md`  
**Agents:** doc-keeper -> test-writer -> go-implementer -> design-reviewer

## Problem

PageMaster brings no fonts (doc 10). The built-in templates use Noto Serif, which Typst does not embed. On a computer without it, a new project builds with another font and the warning `W-FONT-MISSING`, until the user finds and copies the font files. `fonts/` of a new project holds only `.gitkeep`.

## Goal

The repository has a library of open-licensed fonts in `assets/fonts/`. `pgm init` installs the families that the standard templates use into every new project, so a fresh project builds with the intended fonts on every computer. The other families stay in the repository as a library for later.

## Before starting

1. Measure the binary size, the repo size and the size of a fresh `article` and `book` project, and write them under Results. They cannot be measured after the change.
2. Settle the open points below and let `doc-keeper` change the design docs, before the tests and the code. Ask the owner where a suggestion is not accepted or does not work.

### Open points

Found while this task was written. Every "suggested" is a proposal, not an owner decision.

1. **INV-INIT-7 (doc 11; repeated in doc 02, Placement rules)** says that `init` creates only the files of `scaffold/`, plus `layout.yml` and `styles.yml`. Fonts from `assets/fonts/` break this rule. Suggested: extend the rule with the embedded fonts, and do not copy the font files into the `scaffold/` of each template. No list of font files is hard-coded in Go.
2. **Local templates.** The owner names only the standard templates. Undecided: whether `pgm init <local type>` also installs the fonts, and what wins if its `scaffold/fonts/` has the same path. The same question exists for a built-in type with a local `--template`.
3. **Test (d), "exactly the installed families".** `pgm fonts` also lists the system fonts, and always the fonts embedded in Typst (doc 10, D-14), also with `ignore_system: true`. Its behaviour must not change. Suggested: compare only the families that have a variant with a path in the project's `fonts/`.
4. **"All available styles".** Some families have more weights and widths than the four styles the owner lists. Suggested: only Regular, Italic, Bold and BoldItalic, the variants that `pgm.typ` measures (D-18). DejaVu Sans Mono calls its slanted styles Oblique and BoldOblique; they count as Italic and BoldItalic.
5. **Directory names.** `<Family>` with or without spaces (`Noto Serif` or `NotoSerif`), the same in the library and in the project.
6. **Release archives.** `scripts/release.sh` puts no licence file into the archives, but the binary will contain fonts. Ask the owner whether the archives must carry the font licences and the THIRD-PARTY note.

### Settled

Points 2, 5 and 6 were decided by the owner; for 1, 3 and 4 the suggestion is accepted.

1. INV-INIT-7 is extended with the embedded fonts. The font files are not copied into any `scaffold/`, and no list of font files is in Go.
2. `pgm init` installs the embedded fonts for every type, built-in or local, and whatever `--template` is. A file of the type's `scaffold/` with the same path wins. If a template's `scaffold/fonts/` has a family with the same name under a different path, there is no special handling; the effect is reported under Results.
3. Test (d) compares only the families that have a variant with a path in the project's `fonts/`. `pgm fonts` does not change.
4. Only Regular, Italic, Bold and BoldItalic. Oblique and BoldOblique count as Italic and BoldItalic.
5. Directory names have no spaces, the same in the library and in the project: `NotoSerif`, `DejaVuSansMono`.
6. Every release archive also has `LICENSE`, the THIRD-PARTY note and the licence files of the embedded families. This adds `scripts/release.sh` to the Scope.

## Scope

### 1. Repo library

Static `.ttf` files only, no variable fonts, from the official release page of each project. Verify each licence.

| Family | Note |
|---|---|
| Noto Serif | `ci.yml` already pins an official archive of version 2.015; suggested: the same version |
| Noto Sans | |
| Noto Sans Mono | has no italic, according to the owner |
| JetBrains Mono | not yet in the font table of doc 10 |
| DejaVu Sans Mono | licence is Bitstream Vera + public domain, not OFL (doc 10) |
| Liberation Serif, Liberation Sans, Liberation Mono | must be 2.x (SIL OFL), not 1.x (GPL) |

- Download all available styles of each family: Regular, Italic, Bold, BoldItalic where they exist. Report every family with fewer than four.
- Store them in `assets/fonts/<Family>/`, each with the licence file of the family.
- `assets/fonts/README.md` lists for every file the official source URL, the version and the SHA-256.
- Download them yourself, with `curl` or `gh`. If a download is not possible, stop and tell the owner exactly which file to put where.

### 2. Used families

Find the families that the standard templates (`article`, `book`, `base` and any other base template) use, from their `font.family` values. When this task was written these were Noto Serif (all three) and DejaVu Sans Mono (style `code` in `base`); check again.

- Only these are embedded in the `pgm` binary (`go:embed`, like the other assets) and installed by `pgm init`.
- The other families stay only in `assets/fonts/`: not embedded, not installed.
- Report the families of both groups.

### 3. `pgm init`

- Copy the used families, with all their styles, into the new project as `fonts/<Family>/<files>`, with the licence file of each family.
- Everything else stays: `E-INIT-DIR`, `--force`, templates, project structure.
- `fonts/` is no longer empty, so it has no `.gitkeep`; update INV-INIT-6. The other empty directories keep theirs.

### 4. Use of fonts

Unchanged: `font.family` takes a family name, and `fonts.paths`, `fonts.ignore_system` and `pgm fonts` work as today. No new config keys.

### 5. A family that Typst also has

Check whether a project with a used family that also exists inside Typst (DejaVu Sans Mono) has a conflict or a changed result. Compare the PDF with and without the installed files, and record the output of `pgm fonts` and the finding under Results. Suggested: check the same for Noto Serif on a computer that has it as a system font (doc 10, Ambiguous variants).

### 6. Files

- `assets/fonts/`, `assets/assets.go`, `assets/templates/article/scaffold/fonts/`, `assets/templates/book/scaffold/fonts/`
- `internal/scaffold/`
- Tests in `assets`, `internal/scaffold` and `internal/cli`, including `TestINV_INIT_6` in `internal/cli/init_layout_test.go`. Many tests create projects, so watch the test time.
- The THIRD-PARTY note, and the Results section of this file

### 7. Docs (through `doc-keeper`)

- Named by the owner: doc 10 (it says "PageMaster does not bundle fonts") and doc 02
- Also affected: doc 11 (INV-INIT-6, INV-INIT-7, both project structures, Templates), doc 09 if the output or errors of `init` need it, and a decision in doc 00
- User docs, in `docs/user/en/` and `docs/user/bg/`: `06-fonts-and-language.md` ("PageMaster brings no other fonts") and `02-project-structure.md` (both trees), including how to copy a family from the repo library (`assets/fonts/`) into a project by hand. Also `01-getting-started.md` (advice for a missing Noto Serif) and `07-cli.md` (sample line `keep fonts/.gitkeep`)
- A short THIRD-PARTY note, in the root or in `docs/`: the fonts keep their own licences, while `pgm` is MIT

## Out of scope

- New config keys, and any change to `fonts.paths`, `fonts.ignore_system`, `font.family` or the output of `pgm fonts`
- A command that installs a family from the library
- Changing the fonts of the templates, or adding `ignore_system: true` to new projects
- Adding fonts to the projects in `examples/`
- The check by eye of Bulgarian letter forms (D-15)

## Acceptance (each item is a test or a verifiable result)

- [x] The open points are settled and the design docs changed before the tests and the code
- [x] `assets/fonts/` has all eight families in all available styles, only static `.ttf` files; families with fewer than four styles are listed under Results
- [x] Liberation is 2.x under SIL OFL, and the licence of every family was checked at its official source
- [x] Test (a), with the real Typst: `pgm init article`, then `pgm build` with `fonts.ignore_system: true`, gives no `W-FONT-MISSING`; the same for `pgm init book`
- [x] Test (b): the SHA-256 of every file in `assets/fonts/` equals the one in its README (the README itself excepted), and the README lists no missing file; each entry has a source URL and a version
- [x] Test (c): every family in `assets/fonts/` has its licence file
- [x] Test (d): `pgm fonts` on a fresh project lists exactly the installed families, as settled in open point 3
- [x] Test (e): a font that is in the library but not used by any template is not in a fresh project
- [x] The embedded families are exactly those that the standard templates use; a test fails if a template gets a family that is not embedded
- [x] A fresh `article` and `book` have `fonts/<Family>/` with all styles and the licence file, byte-identical to the library, and no `fonts/.gitkeep`; the other empty directories keep their `.gitkeep`
- [x] The existing tests for `E-INIT-DIR`, `--force`, `--overwrite`, `--dry-run` and templates pass; they change only where they list the content of `fonts/`
- [x] The result of Scope 5 is under Results, with the commands used
- [x] The design docs, the user docs (en and bg, same structure) and the THIRD-PARTY note say what Scope 7 lists, and the user docs explain how to copy a family by hand
- [x] Results has every item of the report
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-INIT-6 and INV-INIT-7 (changed); INV-INIT-1 to INV-INIT-5, INV-CLI-4, INV-ADD-5, INV-FONT-1 (existing tests stay green)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Results (fill in during the task)

| Item | Before | After |
|---|---|---|
| Binary size (`go build`) | 13,301,093 bytes | 17,492,453 bytes |
| Binary size (flags of `release.sh`, linux/amd64) | 9,040,032 bytes | 13,226,144 bytes |
| Repo size: tracked files | 10,275,206 bytes | 23,648,916 bytes (with the new, uncommitted files) |
| Repo size: `.git` (`du -sb`, loose objects) | 12,130,242 bytes | not committed; `assets/fonts/` compresses to about 7.0 MB (`tar -czf`) |
| Fresh `article` project | 7,530 bytes, 8 files | 4,194,578 bytes, 17 files |
| Fresh `book` project | 8,211 bytes, 14 files | 4,195,259 bytes, 23 files |

"Before" was measured at commit `fdde96e`.


- Families embedded and installed: Noto Serif (2.015), DejaVu Sans Mono (2.37)
- Families only in the library: Noto Sans (2.015), Noto Sans Mono (2.015), JetBrains Mono (2.304), Liberation Serif, Liberation Sans, Liberation Mono (2.1.5)
- Families with fewer than four styles: Noto Sans Mono (Regular and Bold; upstream has no italic)
- A family that is also inside Typst (Scope 5): no conflict, no warning and no changed result for DejaVu Sans Mono. Noto Serif, when it is also a system font, is taken from the system. Method: `pgm init article` and `book`, a code block and bold/italic text added, `pgm build`, then `sha256sum` of the PDF and of `pdftoppm -r 100`. Linux, Typst 0.15.1, system Noto Serif 2.013.

  | Files in `fonts/` | `ignore_system: false` | `ignore_system: true` |
  |---|---|---|
  | both families | A | B |
  | without DejaVu Sans Mono | A (byte-identical) | B (byte-identical) |
  | without Noto Serif | A (byte-identical: the system file is used) | C, with `W-FONT-MISSING` |
  | none | A (byte-identical) | C, with `W-FONT-MISSING` |

  So with the same family and style on the system and in the project, Typst uses the system file; only `ignore_system: true` guarantees the installed one. Confirmed without `pgm`: `typst compile --font-path <NotoSerif dir>` gives the same PDF as without `--font-path`, and another one with `--ignore-system-fonts`. Typst reports nothing.

  `pgm fonts` in a fresh project with `ignore_system: true` lists both copies of DejaVu Sans Mono:

  ```text
  DejaVu Sans Mono
    normal 400 100% (embedded)
    normal 400 100% fonts/DejaVuSansMono/DejaVuSansMono.ttf
    normal 700 100% (embedded)
    normal 700 100% fonts/DejaVuSansMono/DejaVuSansMono-Bold.ttf
    italic 400 100% (embedded)
    italic 400 100% fonts/DejaVuSansMono/DejaVuSansMono-Oblique.ttf
    italic 700 100% (embedded)
    italic 700 100% fonts/DejaVuSansMono/DejaVuSansMono-BoldOblique.ttf
  Noto Serif
    normal 400 100% fonts/NotoSerif/NotoSerif-Regular.ttf
    normal 700 100% fonts/NotoSerif/NotoSerif-Bold.ttf
    italic 400 100% fonts/NotoSerif/NotoSerif-Italic.ttf
    italic 700 100% fonts/NotoSerif/NotoSerif-BoldItalic.ttf
  ```
- A template whose `scaffold/fonts/` has an installed family under a different path (Settled 2): the project gets both copies, `pgm fonts` lists both, and the build gives no message. Tested with Noto Serif 2.013 in `scaffold/fonts/Aaa/` and `scaffold/fonts/Zzz/`, `ignore_system: true`: the installed 2.015 was used both times, so the template's own version was ignored. No rule of Typst for this is known, so the order must not be relied on. A template that needs its own version uses the same path, `scaffold/fonts/NotoSerif/<file>`.
- Licences or sources that could not be verified: none. All licence files come from the official release archives: SIL OFL 1.1 for Noto, JetBrains Mono and Liberation 2.1.5; Bitstream Vera, Arev and public domain changes for DejaVu. Only Noto Serif (pin in `ci.yml`) and Noto Sans Mono (digest on GitHub) had a published archive hash to compare with.

## Follow-ups

- [x] (fixed) fix-now: `docs/design/00-overview.md` D-14 still says that the fonts embedded in Typst are "the last fallback", but doc 10 (Fonts, "The same font in two sources") now says that no order is known between an embedded font and one in `fonts.paths`, and doc 08 was changed to "a safe fallback". Reword D-14, or let D-73 refine it.
- [ ] later: `scripts/release.sh` checks the font licences before `rm -rf dist`, but not `LICENSE` and `THIRD-PARTY.md`. If one is missing, the script fails (exit 1) only after the old archives in `dist/` are deleted.
- [ ] later: no automatic check that a release archive has `LICENSE`, `THIRD-PARTY.md` and `licenses/<Family>/` (doc 12, Release). `scripts/release-smoke.sh` unpacks the archive and could check it.
- [ ] later: `addFonts` in `internal/scaffold/fonts.go` compares paths by exact case. On a case-insensitive disk (the macOS default), a local type with for example `scaffold/fonts/notoserif/OFL.txt` probably passes all checks and then fails in the middle of writing, because `writeFile` uses `O_EXCL`. Found by reading, not tested on macOS.
- [ ] new-task: decide whether new projects get `fonts.ignore_system: true`. Without it, a system font of the same family is used instead of the installed one, without a message (Results, Scope 5), so the same project can give a different PDF on another computer. This task excludes the change.
- [ ] later: the rule that a system font is used before the same font in `fonts.paths` was measured on Linux only. The user docs (`06-fonts-and-language.md`) state it without that limit; check it on macOS.
