# 014. Fenced divs

**Depends on:** 013  
**Read (design docs):** `docs/design/03-source-format.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Custom block parser for `::: {.class key=value}` ... `:::`.

## Scope

- `internal/md/divs.go`

## Acceptance (each item is a test or a verifiable result)

- [ ] Class and attributes captured; nested divs work
- [ ] Unclosed div is an error at the opening line
- [ ] Content inside is parsed as normal blocks
- [ ] Empty div is allowed

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
