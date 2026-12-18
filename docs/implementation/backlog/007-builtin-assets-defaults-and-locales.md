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

- [ ] After `Resolve` no property of any style is unset
- [ ] Merge precedence tests (base, template, project)
- [ ] Built-in style names listed in `04-config-and-styles.md` all exist in `base`
- [ ] Locale lookup returns bg and en labels; a project locale overrides a key; a missing key gives an error naming the key

## Invariants covered

INV-CFG-2, INV-I18N-1

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
