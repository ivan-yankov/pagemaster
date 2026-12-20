# 007. Built-in assets, defaults, template merge, locales

**Depends on:** 006  
**Read (design docs):** `docs/design/04-config-and-styles.md`, `docs/design/10-fonts-and-i18n.md`, `docs/design/02-repository-structure.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Embedded defaults so that every property has a value, template merging, and localized labels.

## Scope

- `assets/assets.go` (go:embed), `assets/templates/base/{layout,styles}.yml`, `assets/locales/{bg,en}.yml`
- `config.Resolve`: base < template < project, maps merge, lists replace
- `internal/i18n/`: load locale, project overrides, missing key is an error

## Acceptance (each item is a test or a verifiable result)

- [x] `body` in base `styles.yml` defines every property; after `Resolve` (any layer combination) `body` has no unset property; `Resolve` never fills a non-root style from defaults
- [x] Merge precedence tests (base, template, project)
- [x] Built-in style names listed in `04-config-and-styles.md` all exist in `base`
- [x] Locale lookup returns bg and en labels; a project locale overrides a key; a missing key gives an error naming the key

## Invariants covered

INV-I18N-1

Note: INV-CFG-2 is completed in 008 (flattening in `config.Resolve`, D-24).

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: `internal/i18n/i18n.go` (`parse`/`flatten`, lines 58-90) accepts unknown keys in a project `locales/<lang>.yml`: a typo such as `names.figur` or a top-level `foo` loads without error and the built-in label stays, so the override is silently lost. Doc 04 "Files" lists `locales/<lang>.yml` among the config files and INV-CFG-1 requires strict parsing with `E-CFG-UNKNOWN-KEY`; reject keys not present in the embedded locale (with a did-you-mean hint) and add a test, or have doc-keeper state in doc 10 "Locale files" that locale files are exempt.
- [x] (fixed) fix-now: INV-CFG-3 says `config.Resolve` converts every length to absolute pt, but `Resolve` returns `em` lengths (base `body.line_gap: 0.19em`, `tab_size: 1.5em`), and its doc comment (`internal/config/resolve.go` lines 64-66) says length conversion completes "in task 008", while 008's Scope and Acceptance do not mention it. Add em->pt conversion with a test to 008 (or a new task) so INV-CFG-3 has an owner.
- [x] (code: reported) new-task: no defaults exist for `pgm.yml` (no base `pgm.yml`, doc 02 lists base as layout.yml + styles.yml only): after `Resolve`, `text.hyphenation`, `text.smart_quotes`, `text.edge_probe_extra` (doc 04 default `""`), `fonts.ignore_system` (default false), `fonts.paths`, `output.*` stay nil, contradicting the task Goal "every property has a value" and doc 01 step 2 ("defaults"). Decide where pgm defaults live (base pgm.yml in doc 02, or code defaults in doc 04) before 010/023 consume them.
- [x] (code: reported) later: `TestResolveDoesNotFillNonRootStyles` (`internal/config/resolve_test.go`) asserts on the output of `Resolve`; once 008 runs flattening inside `Resolve` (D-24) it will fail by design. 008 should split out the merge step (e.g. `mergeLayers`) and move this test onto it. The acceptance wording "Resolve never fills a non-root style" should read "the merge never fills" to match D-24.
- [x] (code: reported) later: `TestResolveMergePrecedence` row "quote untouched" compares `quote.Kind`, which base does not set, so it compares nil with nil and proves nothing; use a property base sets for quote (e.g. `italic`).
- [x] (code: reported) later: no test checks the D-21 base spacing rule (for every ordered pair of built-in styles A.after_<rel> + B.before_<rel> > 0pt) or the doc 04 base box padding rule (every box style with border/background has padding >= 2pt, titlepage 0pt). The current base file satisfies both by inspection; add the tests in 008/009, when flattened values exist.
- [x] (code: reported) later: i18n errors are plain `fmt` errors without file:line or an `E-CFG-*` code, unlike `config.Errors`; align when 010 reports diagnostics.
- [x] (doc applied) later: merge treats YAML `null` as "not set", so a project cannot reset a template's `font.background` back to none (`background: null` is ignored). Document this or give `null` an explicit meaning in doc 04.
- [x] (code: reported) later: after the fix round, `Locale.Label` (missing key) and the "no built-in locale for language" error in `internal/i18n/i18n.go` are still plain `fmt` errors without an `E-*` code; `E-CFG-SYNTAX` from a locale override has no line number (config's `syntaxError` parsing is not reused).
- [x] (code: reported) later: `TestLocaleOverrideUnknownKey` applies INV-CFG-1 to locale files but is not named `TestINV_CFG_1`; decide whether locale strictness needs its own invariant test name.
