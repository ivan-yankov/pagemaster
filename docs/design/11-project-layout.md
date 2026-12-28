# 11. Document project layout, templates, scaffolding

A **document project** is the directory a user writes in (an article, a book). It is created ONLY by the CLI: `pgm init <type> [dir]` (D-13). The structure of the tool's own code repository is a different thing: see `02-repository-structure.md`.

## Scaffolding command

```text
pgm init <type> [dir] [flags]

type:   article | book | <local template name>
dir:    target directory (default: ./<name>); created if missing

flags:  --name <name>        `name` in pgm.yml, gives the output file and the default of --title (default: dir name)
        --title <text>       `title` in pgm.yml (default: name)
        --author <text>      `author` in pgm.yml
        --lang <bg|en|...>   document language (default: bg)
        --template <name>    template to copy styles/layout from (default: same as type)
        --force              allow writing into a non-empty directory; existing files are still never overwritten unless listed with --overwrite
        --overwrite          with --force, overwrite files that exist
        --dry-run            print the files that would be created
```

The name given by `--name` must satisfy the output name rule of doc 04 (D-41), because it also gives the default `output.file`, `<name>.pdf`.

- INV-INIT-1: `init` writes only into `dir`; it refuses a non-empty `dir` without `--force`; it never overwrites an existing file without `--overwrite`.
- INV-INIT-2: Works offline: all scaffold files come from embedded assets.
- INV-INIT-3: Deterministic: same arguments give byte-identical files (no timestamps).
- INV-INIT-4: A freshly created project passes `pgm check` and builds with `pgm build` without edits (given Typst and fonts are available). This is an integration test for both types.
- INV-INIT-5: Generated YAML files carry short English comments explaining each key and a pointer to the user guide.
- INV-INIT-6: `init` writes `pgm.yml` with `name`, `title`, `author`, `language`, `template`, `content` (keys of doc 04); it writes no key to a front matter, because none is allowed (doc 03, Front matter; D-52, D-65); the project layout below is created exactly, including empty directories (with a `.gitkeep`).

Optional (backlog task 034, MAY): `pgm add chapter <slug>` creates `chapters/NN-<slug>.md` with a heading and appends it to `content:` in `pgm.yml` (text-level append; comments preserved); `pgm add appendix <slug>` likewise with a leading `{appendix}`.

## Structure created by `pgm init article my-article`

```text
my-article/
  pgm.yml              project: name, title, author, language, template, content, bibliography, fonts
  layout.yml           page, margins, header/footer, numbering, offsets (starter copy of the template)
  styles.yml           styles with based_on (starter copy of the template)
  article.md           sample content: heading, formula with label, reference, figure, table, citation, footnote, `{bibliography}`; no front matter keys (the metadata is in pgm.yml)
  refs.bib             sample bibliography entry
  figures/             images (contains one small sample image)
  fonts/               project font files (add your own)
  .gitignore           ignores build/
  build/               created by `pgm build`, never by hand
```

## Structure created by `pgm init book my-book`

```text
my-book/
  pgm.yml              content lists files in order: front, chapters, appendices
  layout.yml
  styles.yml
  front/
    titlepage.md       ::: {.titlepage} block with title and author
    preface.md         starts with {pages format=roman start=1}; contains {toc}
  chapters/
    01-introduction.md starts with {pages format=arabic start=1}; sample content
    02-methods.md      sample: hierarchical headings, {continue} list, labelled formula
  appendices/
    a-supplement.md    starts with {appendix}
  refs.bib
  figures/
  fonts/
  locales/             empty; optional label overrides (<lang>.yml)
  templates/           empty; optional project-local templates
  .gitignore
  build/               created by `pgm build`
```

A sample that contains a citation also contains one `{bibliography}`, in both types; without it `pgm check` reports `E-CITE-NO-BIBLIOGRAPHY` (doc 07, INV-INIT-4).

## Templates

A template is a directory with `layout.yml`, `styles.yml`, optional `fonts/` and `locales/`, plus a `scaffold/` directory listing the files and directories `init` creates for that type (path and content, with placeholders `{{name}}`, `{{title}}`, `{{author}}`, `{{language}}`). A template has no `pgm.yml` of its own: that file belongs to the project. A template that needs other `output`, `fonts` or `text` values in new projects sets them in `scaffold/pgm.yml`, which `init` writes into the project.

- Built-in (embedded in the binary, see `assets/templates/`): `base` (always loaded first at build time), `article`, `book`.
- Local templates: `<project>/templates/<name>/` (same structure); `pgm init <name>` can use a template found in the current directory's `templates/`.
- Name resolution: a local `templates/<name>/` wins over a built-in template of the same name.
- `template: base` is rejected: `base` is always loaded first and is not a selectable template (D-27).
- `init` copies the template's `layout.yml` and `styles.yml` into the project so they are editable; at build time project files override the template (merge rules in doc 04).
- INV-INIT-7: `scaffold/` is the single source of truth for what `init` creates; no file lists are hard-coded in Go.

## Referenced paths

Paths in `content`, `bibliography` and `bibliography_style` (`pgm.yml`; the last only when the value ends in `.csl`, D-57) may be relative (to the project directory) or absolute. In version 1 they are not restricted to the project directory: `../shared/intro.md` and `/abs/path/refs.bib` are accepted (D-28).

Exception: a file in the project's `build/` cannot be used for any of the three keys; it is the error `E-PRJ-BUILD-PATH` (doc 04, Project error codes; D-58). The same rule covers the images of figures. Unlike the three keys, an image must also be inside the project directory (doc 03, Figures; D-59).

- The rule covers all of `build/`, not only the names `pgm` writes: the directory is git-ignored, and the hint of `E-BUILD-WRITE` tells the user to delete it.
- A path is in `build/` if the path as written, made absolute and cleaned, is inside it, or if any step is inside it when the path is followed link by link. So `build/x.md`, `./build/x.md`, `chapters/../build/x.md`, an absolute path, a link to a file in `build/` and a path through a linked directory all count. `link.md -> build/body.typ -> ../x.md` counts too, although the final file is outside: a build would replace the link in `build/`. The project directory itself may be given through a symbolic link.
- The steps count whether or not the file exists, so a link to a missing file in `build/` counts too. Parts of the path that do not exist are taken as written. A path in `build/` to a missing file gives only this error.
- `build/` is recognised as a directory, not by the spelling of its name: where the file system ignores case (usual on macOS), `Build/x.md` counts too once `build/` exists.
- `build` itself, not a file in it, is a directory and stays `E-PRJ-MISSING-FILE`.
- If `build` is itself a symbolic link, a file in its target that is reached by another path is not an error here; `pgm build` refuses such a build (D-51).
- Valid: `builds/x.md`, `chapters/build/x.md`, `../other/build/x.md`, and the files of a project whose own directory is named `build`, outside its own `build/`.

## Examples shipped in the code repository

`examples/article/` and `examples/book/` are projects as created by `init` plus richer content. They double as golden integration tests (doc 12) and are the basis of the user documentation (`docs/user/`, backlog task 037).
