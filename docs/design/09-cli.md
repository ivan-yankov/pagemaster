# 09. CLI

Binary `pgm`. Stdlib `flag` with a small subcommand dispatcher.

| Command | Purpose |
|---|---|
| `pgm init <type> [dir]` | create a new document project (article, book, or local template); flags in doc 11 |
| `pgm add chapter\|appendix <slug>` | optional: add a content file and register it in `pgm.yml` (doc 11) |
| `pgm build [dir]` | validate, emit, compile to PDF |
| `pgm check [--strict] [dir]` | validate config, locale (doc 10), labels, refs, citations; no Typst needed |
| `pgm fonts [dir]` | list fonts visible to the build; report missing families |
| `pgm doctor` | report Typst presence/version, fonts dirs, platform |
| `pgm version` | version, pinned Typst version |
| `pgm setup typst` | download pinned Typst (backlog task 036) |
| `pgm watch` | optional, future (FW-09) |

Common flags: `--strict`, `--verbose`, `--typst-path`, `--out`, `--keep-build`.

`pgm build` also takes `--allow-typst-mismatch` (development only): a wrong Typst version is the warning `W-TYPST-VERSION` instead of an error (doc 08).

The flags of `pgm check` come before the directory: `pgm check --strict dir`. `pgm check dir --strict` is a usage error (exit 2), because the stdlib `flag` package stops at the first argument.

## Error format

```text
chapters/02.md:41:7: error E-REF-UNKNOWN: unknown label "eq:energy2" (hint: did you mean "eq:energy"?)
styles.yml:12:19: error E-CFG-NEGATIVE: spacing.after_same must be >= 0 (hint: use 0 or a positive length, e.g. 0pt)
```

The fix hint is always written as `(hint: ...)`. With `--strict` a warning is printed as `error` and keeps its `W-` code. Where a code is defined with a line only or with no position (docs 04, 08, 10), the missing parts are left out: `file:line: error ...` or `file: error ...`. A message that belongs to no file has the prefix `pgm` instead: `pgm: error E-TYPST-MISSING: ... (hint: ...)`. Messages from Typst may have no hint (doc 08, Diagnostics).

For errors on merged styles the file path identifies the layer (D-39); which key is reported is defined in doc 04, "Positions of merged-style errors".

| Layer | File path |
|---|---|
| project | `styles.yml` |
| local template | `templates/<name>/styles.yml` |
| embedded template, including `base` | `(built-in)/templates/<name>/styles.yml`, e.g. `(built-in)/templates/base/styles.yml` |

Exit codes: 0 success; 1 user/document errors, including every failed Typst run (doc 08); 2 usage error; 3 environment error (Typst missing or wrong version); 4 internal error, including a Typst process that cannot be started after the version check.

- INV-CLI-1: `check` never invokes Typst.
- INV-CLI-2: Output is deterministic: same inputs give same messages in same order.
- INV-CLI-3: Messages are English; the fix hint is always one line.
- INV-CLI-4: `init` obeys INV-INIT-1..7 (doc 11); a freshly initialised project builds without edits.
