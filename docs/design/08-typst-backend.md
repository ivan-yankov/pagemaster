# 08. Typst backend

## Generated files

| File | Content |
|---|---|
| `build/resolved.typ` | Typst dictionary generated from `config.Resolved`: styles, numbering patterns, layout, locale strings |
| `build/body.typ` | document content as calls to library functions |
| `build/main.typ` | imports library, applies page setup, includes `body.typ` |
| `build/sourcemap.json` | generated line -> source file:line |

The Typst library `assets/typst/pgm.typ` is embedded and copied to `build/`. It never reads YAML or user files other than via generated data.

## Library responsibilities (pgm.typ)

`pm-setup`, `pm-p(style)[...]`, `pm-heading(level)[...]`, `pm-item(level, marker)[...]`, `pm-equation`, `pm-figure`, `pm-table`, `pm-box(style)[...]`, `pm-toc`, `pm-lof`, `pm-lot`, `pm-bibliography`, header/footer builders, page-layout switch. Keep each small; style lookups only through `resolved.typ`.

## Emission rules

- INV-BE-1: All text is escaped so that no source character is interpreted as Typst markup (INV-SRC-5). A property test with random printable strings checks round-trip.
- INV-BE-2: Each block is emitted with its style name; the library applies the resolved style. Native paragraph/block spacing is set to zero.
- INV-BE-3: Between sibling blocks the emitter inserts `v(gap, weak: true)` with `gap = style.Gap(a, b)` (doc 04). First block of a flow: none.
- INV-BE-4: Headings use Typst's native heading element with a numbering function built from patterns, so outline and references work natively. Show rules draw number + gap + title with hanging indent via measured width (doc 05).
- INV-BE-5: Lists are drawn by `pm-item` (not Typst's built-in list) to guarantee offsets and hanging indent independent of engine defaults.
- INV-BE-6: `hyphenate: false` and `smartquote(enabled: false)` are emitted explicitly from config (D-07). `lang` is emitted from `language`.
- INV-BE-7: Every emitted block records source position in the source map.

## Running Typst (`internal/typst`)

- Locate: `--typst-path`, then `$PGM_HOME/bin/typst`, then `PATH`. Verify `typst --version` equals the version pinned in the `pgm` binary (constant `PinnedTypstVersion`, decided in backlog task 001). Mismatch = error with install hint; `--allow-typst-mismatch` for development prints a warning.
- Optional `pgm setup typst` downloads the pinned release from the official release page and verifies its checksum (backlog task 036).
- Invocation: `typst compile --root <project> --font-path <fonts...> [--ignore-system-fonts] [--pdf-standard <std>] build/main.typ build/<name>.pdf`. Exact flag names verified in backlog task 001 against the pinned version.
- Diagnostics: parse Typst's error output (file, line, column, message, hints), map through the source map, print in our format (doc 09).

## Static vs dynamic

| Static (Go, at compile) | Dynamic (Typst, at render) |
|---|---|
| sizes, margins, styles, inheritance | page breaking |
| number patterns and formats | counters, current numbers |
| spacing gaps | page numbers, TOC page numbers |
| label validation | reference resolution, citations, bibliography |
| header/footer templates | `{page}`, `{pages}`, `{chapter}` values |

## Fallback (if spike S0.2 fails)

Numbers for headings/equations/figures/tables computed in Go and emitted as literal text with Typst labels attached; outline then uses emitted numbers. Interface `emit.Numberer` keeps both implementations swappable.
