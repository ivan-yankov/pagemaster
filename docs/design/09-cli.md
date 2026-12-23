# 09. CLI

Binary `pgm`. Stdlib `flag` with a small subcommand dispatcher.

| Command | Purpose |
|---|---|
| `pgm init <type> [dir]` | create a new document project (article, book, or local template); flags in doc 11 |
| `pgm add chapter\|appendix <slug>` | optional: add a content file and register it in `pgm.yml` (doc 11) |
| `pgm build [dir]` | validate, emit, compile to PDF |
| `pgm check [dir]` | validate config, labels, refs, citations; no Typst needed |
| `pgm fonts [dir]` | list fonts visible to the build; report missing families |
| `pgm doctor` | report Typst presence/version, fonts dirs, platform |
| `pgm version` | version, pinned Typst version |
| `pgm setup typst` | download pinned Typst (backlog task 036) |
| `pgm watch` | optional, future (FW-09) |

Common flags: `--strict`, `--verbose`, `--typst-path`, `--out`, `--keep-build`.

## Error format

```text
chapters/02.md:41:7: error E-REF-UNKNOWN: unknown label "eq:energy2" (hint: did you mean "eq:energy"?)
styles.yml:12:3: error E-CFG-NEGATIVE: spacing.after_same must be >= 0
```

The fix hint is always written as `(hint: ...)`. With `--strict` a warning is printed as `error` and keeps its `W-` code.

Exit codes: 0 success; 1 user/document errors; 2 usage error; 3 environment error (Typst missing or wrong version); 4 internal error.

- INV-CLI-1: `check` never invokes Typst.
- INV-CLI-2: Output is deterministic: same inputs give same messages in same order.
- INV-CLI-3: Messages are English; the fix hint is always one line.
- INV-CLI-4: `init` obeys INV-INIT-1..7 (doc 11); a freshly initialised project builds without edits.
