# 018. Front matter and multi-file content

**Depends on:** 012, 010  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/11-project-layout.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Read front matter and assemble several content files into one document.

## Scope

- `internal/md/frontmatter.go`, assembly in `internal/md/parse.go` driven by `internal/project`

## Acceptance (each item is a test or a verifiable result)

- [ ] Front matter fields title, subtitle, author (string or list), date, keywords, abstract
- [ ] Files are concatenated in `content:` order at block level; positions stay per file
- [ ] Labels are global across files; duplicates across files are reported
- [ ] Unknown front matter key is a warning

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
