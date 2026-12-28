# 11. Document project layout, templates, scaffolding

A **document project** is the directory a user writes in (an article, a book). It is created ONLY by the CLI: `pgm init <type> [dir]` (D-13). The structure of the tool's own code repository is a different thing: see `02-repository-structure.md`.

## Scaffolding command

```text
pgm init <type> [dir] [flags]

type:   article | book | <local template name>
dir:    target directory (default: ./<name>); created if missing

flags:  --name <name>        `name` in pgm.yml, gives the output file and the default of --title (default: dir name)
        --title <text>       `title` in pgm.yml (default: name)
        --author <text>      `author` in pgm.yml (default: `null`, not set)
        --lang <bg|en|...>   document language (default: bg)
        --template <name>    template to copy styles/layout from (default: same as type)
        --force              allow a non-empty directory; existing files are kept
        --overwrite          only with --force: replace existing files that the template also has; other files are never touched
        --dry-run            print the lines of a normal run, write nothing
```

- At least one of `dir` and `--name` is required. The default name is the last element of the absolute path of `dir`. Without `dir`, the names `.` and `..` are refused.
- The name, given or default, must satisfy the output name rule of doc 04 (D-41), because it also gives the default `output.file`, `<name>.pdf`.
- An empty `--title` or `--author` counts as not given. In Markdown, a missing author is empty text.
- `--lang` must have a built-in locale (doc 10); the message lists them. The sample texts are English for every `--lang` in version 1.
- Output: one line per file, sorted by path in byte order: `create <path>`, `keep <path>` or `overwrite <path>`. The path is relative to `dir`, with `/`. A normal run prints the same lines as `--dry-run`.
- Order of arguments, errors and exit codes: doc 09.

Invariants:

- INV-INIT-1: `init` writes only into `dir`; it refuses a non-empty `dir` without `--force`; with `--force` alone it keeps every existing file; with `--force --overwrite` it replaces the existing files that the template also has and never touches other files.
- INV-INIT-2: Works offline: a built-in template comes only from embedded assets, a local one only from `./templates/<name>/`.
- INV-INIT-3: Deterministic: same arguments give byte-identical files (no timestamps).
- INV-INIT-4: A freshly created project passes `pgm check` and builds with `pgm build` without edits (given Typst and fonts are available). This is an integration test for both types. This does not cover a project where `--force` kept existing files.
- INV-INIT-5: Generated YAML files carry short English comments explaining each top-level key and a pointer to the user guide, which describes the nested keys.
- INV-INIT-6: `init` writes `pgm.yml` with `name`, `title`, `author`, `language`, `template`, `content`, `bibliography`, `fonts` (keys of doc 04), for both types; it writes no key to a front matter, because none is allowed (doc 03, Front matter; D-52, D-65); the project layout below is created exactly, including empty directories (with a `.gitkeep`).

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
  figures/             empty; your images
  fonts/
  locales/             empty; optional label overrides (<lang>.yml)
  templates/           empty; optional project-local templates
  .gitignore
  build/               created by `pgm build`
```

A sample that contains a citation also contains one `{bibliography}`, in both types; without it `pgm check` reports `E-CITE-NO-BIBLIOGRAPHY` (doc 07, INV-INIT-4).

## Templates

A template is a directory with `layout.yml`, `styles.yml` and a `scaffold/` directory, which holds the other files and directories `init` creates for that type (path and content, with placeholders `{{name}}`, `{{title}}`, `{{author}}`, `{{language}}`, `{{template}}`). The built-in templates `article` and `book` have both YAML files; a local template may omit `layout.yml` or `styles.yml`: `init` then creates no such file, and the values come from `base`. A template has no `pgm.yml` of its own: that file belongs to the project. A template that needs other `output`, `fonts` or `text` values in new projects sets them in `scaffold/pgm.yml`, which `init` writes into the project.

- Built-in (embedded in the binary, see `assets/templates/`): `base` (always loaded first at build time), `article`, `book`.
- Local templates: `<project>/templates/<name>/` (same structure); `pgm init <name>` can use a template found in the current directory's `templates/`.
- Name resolution: a local `templates/<name>/` wins over a built-in template of the same name.
- `template: base` is rejected: `base` is always loaded first and is not a selectable template (D-27).
- `init` copies the template's `layout.yml` and `styles.yml` into the project so they are editable; at build time project files override the template (merge rules in doc 04).
- The built-in templates define every style that any built-in scaffold uses, so each built-in type works with each built-in `--template`. A local template must define the styles that the scaffold uses; otherwise `pgm check` reports them.
- `layout.yml` and `styles.yml` come only from the root of the chosen template (`--template`, otherwise the type); a file that it omits is not created. `scaffold/` must not contain either file directly in its root: a type that does is refused as a usage error (exit 2, doc 09), and the message names the file.
- INV-INIT-7: `init` creates exactly the files and directories of the type's `scaffold/`, plus `layout.yml` and `styles.yml` from the root of the chosen template, each only if the template has it; no list of scaffold files is hard-coded in Go.

### Placeholders

- `{{template}}` is the template that gave `layout.yml` and `styles.yml` (`--template`, otherwise the type). For a local template it is `null`: the project has a full copy of each of the two files that the template has, and does not need the template (D-66). `init` does not copy the template directory. Fonts and locale files for new projects go in `scaffold/fonts/` and `scaffold/locales/`.
- Placeholders are replaced in one pass, only in `.yml`, `.yaml` and `.md` files in `scaffold/`. Inserted values are not scanned again, and unknown `{{...}}` text stays. All other files, file names, and the template's `layout.yml` and `styles.yml` are copied unchanged.
- YAML: the placeholder is the whole value, without quotes (`title: {{title}}`). `init` writes a double-quoted string, or `null`.
- Markdown: use it in running text, not in code, math, raw Typst or attributes. `init` puts a backslash before every ASCII punctuation character.
- Values must be valid UTF-8 without control characters or line separators (the character set of D-58).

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
