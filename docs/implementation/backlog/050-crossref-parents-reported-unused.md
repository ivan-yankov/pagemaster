# 050. Crossref and xdata parents reported as unused

**Type:** bug  
**Depends on:** 020  
**Read (design docs):** `docs/design/07-math-refs-bibliography.md` (Citations and bibliography, Reference and citation codes)  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Follow-up of task 020. Affected component: `internal/resolve` (`BibEntries` in `bib.go`, `checkCitations` in `citations.go`).

An entry used only through `crossref` or `xdata` of a cited entry gets `W-CITE-UNUSED`. `BibEntries` reads only the entry keys, and `checkCitations` counts only keys cited in the document.

- Reproduce: a project with the text `See [@paper].` and this `refs.bib`; run `pgm check --strict`.

  ```bibtex
  @inproceedings{paper, author = {A. Author}, title = {T}, crossref = {proc}}
  @proceedings{proc, title = {Proceedings}, year = 2020, publisher = {P}}
  ```

- Expected: no `W-CITE-UNUSED`; the exit code is 0.
- Actual: `W-CITE-UNUSED` for `proc`, so `--strict` fails. The hint "remove it from the .bib file" is harmful: without the parent, Typst silently drops the inherited year, book title and publisher (task 020, Follow-ups).

## Goal

`pgm check` counts the entries that a cited entry reaches through `crossref` or `xdata` as used, and still warns about entries that are really unused.

## Before starting

`doc-keeper` must change doc 07 first. Do not start the task until it says:

- INV-REF-5: an entry reached through `crossref` or `xdata` of a cited entry counts as used.
- Whether this is transitive (suggested: yes, through any mix of the two fields). A parent named only by an uncited entry is not used.
- What `pgm check` does with a `crossref` or `xdata` key that is not in the file (suggested: nothing, as for other faults inside the `.bib` file).
- "`pgm` reads only the entry keys": it also reads the `crossref` and `xdata` fields. State the value forms it reads (suggested: field names in any case; braced and quoted values; `xdata` as a comma-separated list of keys), in line with Typst 0.15.1.
- The code table: `W-CITE-UNUSED` is for an entry neither cited nor reached from a cited entry.

## Scope

- `internal/resolve/bib.go`: `BibEntry` and `BibEntries` also give the parent keys of an entry
- `internal/resolve/citations.go`: `checkCitations` marks the parents of cited entries as used
- `internal/resolve/citations_test.go`: new cases in `TestINV_REF_5` and `TestBibEntries`
- A `pgm check` fixture in `internal/project/testdata/`, used in `internal/cli/check_document_test.go`

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- Reading or checking any other field, and reporting malformed or duplicate entries (doc 07 leaves these to Typst)
- Merging inherited fields: Typst does it
- Emitting citations and the bibliography (task 030)

## Acceptance (each item is a test or a verifiable result)

- [x] A regression test that reproduces the bug (a cited `@inproceedings` whose `crossref` names an uncited `@proceedings`) fails before the fix and passes after
- [x] The same for `xdata`, with one key and with several keys
- [x] The parent counts as used whether it stands before or after the cited entry in the file
- [x] Chains of parents give what doc 07 says; entries that name each other or themselves do not cause an endless loop
- [x] A parent named only by an uncited entry still gets `W-CITE-UNUSED`, and so does the uncited entry
- [x] A `crossref` or `xdata` key that is not in the file gives what doc 07 says
- [x] The two fields are read in every value form that doc 07 names; the text `crossref = {x}` inside another field's value or in a `%` comment is not read as a field
- [x] Existing cases of `TestBibEntries` and `TestINV_REF_5` stay green: the same keys and positions are found
- [x] `pgm check --strict` on the new fixture prints no `W-CITE-UNUSED` and exits with 0
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-REF-5

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [ ] later: a parent named in a form that `pgm` does not read (for example `crossref = {{proc}}`, which Typst 0.15.1 resolves) still gets `W-CITE-UNUSED` with the hint "remove it from the .bib file" (internal/resolve/citations.go, `checkCitations`). Doc 07 documents the false warning, but following the hint silently drops the inherited fields. Soften the hint, or read inner braces.
- [ ] later: `TestBibEntries` has no case for three forms in the doc 07 "Known limitation" bullet: inner braces (`{{p}}`), escapes (`{p\_1}`) and bare numbers. Only `@string` names and `#` concatenation are pinned.
- [ ] later: doc 07 (Citations and bibliography, "Known limitation") names only the false warning. The opposite also happens: Typst 0.15.1 does not find a parent whose key contains `--` or an escape (`crossref = {p--1}` with `@proceedings{p--1, ...}`), so the inherited fields are silently absent, while `pgm check` counts the parent as used and prints nothing. Add this to the bullet.
