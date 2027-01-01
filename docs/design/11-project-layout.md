# 11. Document project layout, templates, scaffolding

A **document project** is the directory a user writes in (an article, a book, a presentation). It is created ONLY by the CLI: `pgm init <type> [dir]` (D-13). The structure of the tool's own code repository is a different thing: see `02-repository-structure.md`.

## Scaffolding command

```text
pgm init <type> [dir] [flags]

type:   article | book | presentation | <local template name>
dir:    target directory (default: ./<name>); created if missing
```

- The flags, their defaults and their meaning: doc 09, Command reference, `pgm init`.
- At least one of `dir` and `--name` is required. The default name is the last element of the absolute path of `dir`. Without `dir`, the names `.` and `..` are refused.
- The name, given or default, must satisfy the output name rule of doc 04 (D-41), because it also gives the default `output.file`, `<name>.pdf`.
- An empty `--title` or `--author` counts as not given. In Markdown, a missing author is empty text.
- `--lang` must have a built-in locale (doc 10); the message lists them. The sample texts are English for every `--lang` in version 1.
- Output: one line per file, sorted by path in byte order: `create <path>`, `keep <path>` or `overwrite <path>`. The path is relative to `dir`, with `/`. A normal run prints the same lines as `--dry-run`. The installed fonts and their licence files have lines like all other files.
- Order of arguments, errors and exit codes: doc 09.

Invariants:

- INV-INIT-1: `init` writes only into `dir`; it refuses a non-empty `dir` without `--force`; with `--force` alone it keeps every existing file; with `--force --overwrite` it replaces the existing files that the template also has and never touches other files. For both flags the embedded fonts count as files of the template.
- INV-INIT-2: Works offline: a built-in template and the installed fonts come only from embedded assets, a local template only from `./templates/<name>/`.
- INV-INIT-3: Deterministic: same arguments give byte-identical files (no timestamps).
- INV-INIT-4: A freshly created project passes `pgm check` and builds with `pgm build` without edits (given Typst is available). The fonts of the built-in templates are in the project, and its `pgm.yml` has `fonts.ignore_system: true` (INV-INIT-6), so the build uses no system font and gives no `W-FONT-MISSING`, whatever fonts the computer has. This is an integration test for every built-in type, on the unedited project. This does not cover a project where `--force` kept existing files, or the fonts that a local `--template` names.
- INV-INIT-5: Generated YAML files carry short English comments explaining each top-level key and a pointer to the user guide, which describes the nested keys.
- INV-INIT-6: `init` writes `pgm.yml` with `name`, `title`, `author`, `language`, `template`, `content`, `bibliography`, `fonts` (keys of doc 04), for every built-in type; the value of `bibliography` is `refs.bib` for `article` and `book`, and `null` (not set) for `presentation`, whose sample has no citation and which gets no `refs.bib`; the value of `fonts` is `{ paths: [fonts], ignore_system: true }`, for every `--template` (D-74); it writes no key to a front matter, because none is allowed (doc 03, Front matter; D-52, D-65); the project layout below is created exactly, including empty directories (with a `.gitkeep`). `fonts/` has the embedded fonts and no `.gitkeep`.

## Adding content files

Decision: D-67.

`pgm add chapter <slug>` and `pgm add appendix <slug>` work on the project in the current directory. They do not search parent directories. They work in every project, whatever its template, and create `chapters/` or `appendices/` if it is missing. Output, errors and exit codes: doc 09.

### Slug and heading

- A slug is lower-case ASCII letters and digits in groups joined by single hyphens: `[a-z0-9]+(-[a-z0-9]+)*`.
- The heading is the slug with spaces for hyphens and the first character in upper case if it is a letter: `getting-started` gives `# Getting started`, and `2nd-look` gives `# 2nd look`. It has no label. The user edits it.

### File names

| | Chapter | Appendix |
|---|---|---|
| Name | `chapters/NN-<slug>.md` | `appendices/<letter>-<slug>.md` |
| Existing names that count | 1 to 3 digits, `-`, anything, `.md` | one ASCII letter in either case, `-`, anything, `.md` |
| Next | highest number + 1, at least two digits (`99` gives `100`) | the letter after the highest |
| First | `01` | `a` |
| Limit | after `999`: `E-ADD-NUMBER` | after `z`: `E-ADD-NUMBER` |

- Only names in the directory count, listed in `content` or not. Gaps are not filled.
- The number or letter only names the file. The printed number comes from the order in `content`.
- The same slug may be used again, because the new file gets another number.

### File content

UTF-8, LF, final newline:

- Chapter, and appendix when the document already has `{appendix}`: `{pagebreak}`, blank line, `# <Heading>`.
- Appendix when the document has no `{appendix}`: `{appendix}`, blank line, then the same.
- Only a top-level `{appendix}` counts, found by parsing the content files, not by file or directory names.

### Place in `content`

- An appendix goes at the end of the list, also after a file that ends with `{bibliography}`; the user moves `{bibliography}` if it must come last.
- A chapter goes directly before the first file that contains `{appendix}`, or at the end if there is none. With several `{appendix}` the first one counts.
- If that file has other content before `{appendix}`, there is no correct place, and the result is `E-ADD-CONTENT`.
- If the chapter would become the first entry and the current first file has front matter (also an empty block), the result is `E-ADD-CONTENT` too, because front matter is allowed only in the first file (doc 03, Front matter). If that file also has other content before `{appendix}`, only the error for that content is reported.

### Editing `pgm.yml`

- `pgm add` inserts one line, `- <path>`, with the indentation and line ending of the neighbouring item. No other byte changes. If the file has no final newline, it still has none afterwards.
- The line goes directly after the preceding item, or before the first item if there is none. Comments above the next item therefore stay with that item. The one exception is a chapter inserted before the first item: the new line goes directly above the item's own line, so a comment above the first item ends up above the new line.
- If the neighbouring item has no line ending (last line of a file without a final newline), the line break is that of the preceding line in the file, CRLF or LF.
- `content` must be a block list with at least one item, and the neighbouring item must be on one line. Quoted items, comments, blank lines, CRLF and any valid indentation are supported.
- Everything else is `E-ADD-CONTENT`: a flow list (including `[]`), an empty, `null` or missing `content`, or a neighbouring item over several lines. `pgm add` never gives `E-PRJ-NO-CONTENT` (doc 04, Missing and empty content).
- Before writing, the new text is parsed again. The `content` list must be the old one plus the new entry, and all other keys must be unchanged. Otherwise it is `E-ADD-CONTENT`.

### Order of work

1. Check the arguments.
2. Load the project and parse all content files. Any error found here is printed as by `pgm check`, and nothing is written. This includes content files that are not valid UTF-8 (`E-PRJ-ENCODING`), but not a missing or empty `content` (see Editing `pgm.yml`). Warnings are not printed. `layout.yml`, `styles.yml`, the bibliography and a CSL file are not read, the template is not checked for a `pgm.yml` (`E-PRJ-TEMPLATE-CONFIG`), and misnamed config files are not reported (`E-PRJ-FILE-NAME`). Errors that only the semantic checks of `pgm check` find (unknown references, citations, a second `{appendix}`) do not stop `pgm add`; duplicate labels are found while parsing (`E-SRC-LABEL-DUPLICATE`) and do stop it.
3. Choose the name, prepare the new `pgm.yml` and check both targets, including that `pgm.yml` can be opened for writing.
4. Create the content file. It must not exist.
5. Write the new `pgm.yml` to a temporary file `pgm.yml.<random>.tmp` in the same directory, with the same permissions, and rename it over the old one.

If step 5 fails, `pgm add` removes the new file, the temporary file and any directory it created. If that also fails, the message names what is left. An interruption can leave an unlisted content file and the temporary file, but never an entry without a file.

### Invariants of `pgm add`

- INV-ADD-1: On any error found by the checks, no file or directory is created or changed.
- INV-ADD-2: The new `pgm.yml` without the inserted line is byte-identical to the old one, except for the line break needed when the old file had no final newline.
- INV-ADD-3: An existing content file is never overwritten, also when it appears between the checks and the write.
- INV-ADD-4: A chapter is never placed after `{appendix}`, and `pgm add` never adds a second `{appendix}`.
- INV-ADD-5: A project fresh from `pgm init` with a built-in type (`article`, `book` or `presentation`) passes `pgm check` after any sequence of successful `pgm add` commands.
- INV-ADD-6: If `pgm.yml` cannot be replaced, it is unchanged, and the new content file and the temporary file are removed; if a removal fails too, the message names what is left.
- INV-ADD-7: The same project and arguments give the same files and output. Exception: if the temporary file cannot be removed (INV-ADD-6), its random name is on the disk and in the message.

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
    DejaVuSansMono/    installed by init: .ttf files and the licence file
    NotoSans/          the same
    NotoSansMono/      the same
    NotoSerif/         the same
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
  fonts/               as in an article
    DejaVuSansMono/
    NotoSans/
    NotoSansMono/
    NotoSerif/
  locales/             empty; optional label overrides (<lang>.yml)
  templates/           empty; optional project-local templates
  .gitignore
  build/               created by `pgm build`
```

## Structure created by `pgm init presentation my-slides`

```text
my-slides/
  pgm.yml              same keys as in an article; `bibliography: null`
  layout.yml
  styles.yml
  presentation.md      sample slides, see below
  figures/             images (contains one small sample image)
  fonts/               as in an article
    DejaVuSansMono/
    NotoSans/
    NotoSansMono/
    NotoSerif/
  .gitignore
  build/               created by `pgm build`
```

- There is no `refs.bib`. To cite, the user adds a `.bib` file and names it in `bibliography`.
- `presentation.md` starts with the title slide: a `::: {.titlepage}` block with the title in a nested `::: {.doctitle}` div, then the author, then the line `YYYY-MM-DD`, each in a paragraph of its own. `init` fills in the title and the author. The user replaces the date line.
- About five more slides follow: a list, a figure with a caption, a table, a code block and a formula, with at least one level-1 and one level-2 title. There is no citation, no `{bibliography}` and no `{toc}`. The figure sets `width`, so that it fits below its slide title (doc 03, Figures).

A sample that contains a citation also contains one `{bibliography}`, in every type; without it `pgm check` reports `E-CITE-NO-BIBLIOGRAPHY` (doc 07, INV-INIT-4).

## Templates

A template is a directory with `layout.yml`, `styles.yml` and a `scaffold/` directory, which holds the other files and directories `init` creates for that type (path and content, with placeholders `{{name}}`, `{{title}}`, `{{author}}`, `{{language}}`, `{{template}}`). The built-in templates `article`, `book` and `presentation` have both YAML files; a local template may omit `layout.yml` or `styles.yml`: `init` then creates no such file, and the values come from `base`. A template has no `pgm.yml` of its own: that file belongs to the project. One directly in a local template is the error `E-PRJ-TEMPLATE-CONFIG` (doc 04, Project error codes; see below). A template that needs other `output`, `fonts` or `text` values in new projects sets them in `scaffold/pgm.yml`, which `init` writes into the project.

- Built-in (embedded in the binary, see `assets/templates/`): `base` (always loaded first at build time), `article`, `book`, `presentation`.
- Local templates: `<project>/templates/<name>/` (same structure); `pgm init <name>` can use a template found in the current directory's `templates/`.
- Name resolution: a local `templates/<name>/` wins over a built-in template of the same name.
- `init` looks for local templates in the current directory, `check` and `build` in the project. So `pgm init article dir --force`, run outside `dir`, writes `template: "article"` also when `dir/templates/article/` exists, and `check` and `build` then use that local template, not the built-in one. INV-INIT-4 does not cover this case.
- `E-PRJ-TEMPLATE-CONFIG` covers only the local templates that a command uses: for `init` the type and the `--template` template, for a project the one named by `template`. Other directories in `templates/`, built-in templates and `scaffold/pgm.yml` do not count.
- `layout.yaml`, `styles.yaml` or `style.yml` directly in the local template named by `template` is the error `E-PRJ-FILE-NAME` (doc 04, Misnamed config files). Other directories in `templates/` and `scaffold/` do not count, and `init` does not check these names.
- `template: base` is rejected: `base` is always loaded first and is not a selectable template (D-27).
- `init` copies the template's `layout.yml` and `styles.yml` into the project so they are editable; at build time project files override the template (merge rules in doc 04).
- The built-in templates define every style that any built-in scaffold uses, so each built-in type works with each built-in `--template`. A local template must define the styles that the scaffold uses; otherwise `pgm check` reports them.
- `layout.yml` and `styles.yml` come only from the root of the chosen template (`--template`, otherwise the type); a file that it omits is not created. `scaffold/` must not contain either file directly in its root: a type that does is refused as a usage error (exit 2, doc 09), and the message names the file.
- INV-INIT-7: `init` creates exactly the files and directories of the type's `scaffold/`, plus `layout.yml` and `styles.yml` from the root of the chosen template, each only if the template has it, plus the embedded fonts as `fonts/<Family>/<file>`. If `scaffold/` has a file with the same path as an embedded one, the file of `scaffold/` is used. No list of scaffold files or font files is hard-coded in Go.
- The embedded fonts are the families that the built-in templates use, with their licence files (doc 10, Fonts; D-73). `init` installs them for every type and every `--template`, built-in or local. The built-in templates have no `scaffold/fonts/`. Only equal paths are compared: if `scaffold/fonts/` has a family under another path, the project gets both copies, and no rule is known for which one Typst uses. A template that needs its own version of an embedded family therefore uses the same paths, for example `scaffold/fonts/NotoSerif/NotoSerif-Regular.ttf`. This decides only which file is in the project: without `fonts.ignore_system: true`, a system font of the same family is used instead (doc 10, Fonts). Projects of the built-in types have this setting; a local type sets it in its own `scaffold/pgm.yml`, and `init` does not add it (D-74).
- A type is refused as a usage error (exit 2, doc 09), and the message names the entry, if an entry in its `scaffold/` makes it impossible to install an embedded font file: a file where the font path needs a directory (`scaffold/fonts` or `scaffold/fonts/NotoSerif` as a file), or a directory in the place of a font or licence file (`scaffold/fonts/NotoSerif/OFL.txt/`).

### The template `presentation`

Every page is one slide (D-77). The template uses only existing keys:

| Behaviour | Keys |
|---|---|
| page of 254 mm x 143 mm (16:9) | `page: { width: 254mm, height: 143mm }` |
| a level-1 or level-2 heading starts a slide | `layout.page_start_levels: [1, 2]` |
| the title slide counts in the slide numbers | `layout.titlepage.counts: true`; it shows no number (doc 06 INV-PAGE-4) |
| no header | `layout.header` with empty `left`, `center` and `right` |
| small slide number at the bottom right | `layout.footer` with `right: "{page}"` and empty `left` and `center`; `center` must be set to `""`, because `base` prints the number there |
| no heading numbers | `numbering.heading.enabled: false` |
| plain element numbers that never restart | `pattern: "{n}"` for `figure`, `table` and `scheme`, `"({n})"` for `equation`, each with `reset_on: never` |
| text at the left edge of its title | `layout.scope_indent: true`, with a `layout.indent_step` above 0 and smaller than that of `base` |
| fonts | `font.family`: Noto Sans in `body`, Noto Sans Mono in `code` |
| sizes | `font.size`: `body` 28pt, `h1` 48pt, `h2` 40pt, `code` 20pt |

- All other styles with a size of their own in `base` (`h3`, `h4`, `caption`, `table_cell`, `footnote`, `header`, `bibliography`, `abstract`) get a size that fits slides, because the sizes of `base` are for paper. `h3` is smaller than `h2`. Lists have generous spacing. Values that this document does not name are only in the files of the template.
- Number of pages when nothing overflows: title slides + level-1 headings + level-2 headings + slides started by `{pagebreak}` without a heading. Headings in containers do not count (doc 06, Headings that start a page).
  - The first heading after the title slide starts the next page, without a blank page between them. A `{pagebreak}` directly before a heading, as `pgm add` writes it, gives one slide, not two.
  - A level-1 heading directly before a level-2 heading is a slide with only its title. A document may have only level-2 headings.
- A level-2 title, its text and the markers of its lists start at one `indent_step`, and nested lists one step further right. A level-1 title and its text start at the margin (doc 05, Layout model).
- Headings in the appendix keep their word and number (doc 05 INV-NUM-3).
- Content that is too long for a slide continues on the next page, without a title and without a message. A figure that is too tall can leave its slide title alone on a page (doc 03, Figures).
- The title of `{bibliography}` is not a heading and starts no slide. Write `{pagebreak}` before it.

### Placeholders

- `{{template}}` is the template that gave `layout.yml` and `styles.yml` (`--template`, otherwise the type). For a local template it is `null`: the project has a full copy of each of the two files that the template has, and does not need the template (D-66). `init` does not copy the template directory. Locale files for new projects go in `scaffold/locales/`, and fonts other than the embedded ones in `scaffold/fonts/`.
- Placeholders are replaced in one pass, only in `.yml`, `.yaml` and `.md` files in `scaffold/`. Inserted values are not scanned again, and unknown `{{...}}` text stays. All other files, file names, the template's `layout.yml` and `styles.yml`, and the embedded fonts are copied unchanged.
- YAML: the placeholder is the whole value, without quotes (`title: {{title}}`). `init` writes a double-quoted string, or `null`.
- Markdown: use it in running text, not in code, math, raw Typst or attributes. `init` puts a backslash before every ASCII punctuation character.
- Values must be valid UTF-8 without control characters or line separators (the character set of D-58).

## Referenced paths

Paths in `content`, `bibliography` and `bibliography_style` (`pgm.yml`; the last only when the value ends in `.csl`, D-57) may be relative (to the project directory) or absolute. In version 1 they are not restricted to the project directory: `../shared/intro.md` and `/abs/path/refs.bib` are accepted (D-28).

The files of all three keys must be valid UTF-8, otherwise the error is `E-PRJ-ENCODING` (doc 04, Encoding of referenced files; D-70).

Exception: a file in the project's `build/` cannot be used for any of the three keys; it is the error `E-PRJ-BUILD-PATH` (doc 04, Project error codes; D-58). The same rule covers the images of figures. Unlike the three keys, an image must also be inside the project directory (doc 03, Figures; D-59).

- The rule covers all of `build/`, not only the names `pgm` writes: the directory is git-ignored, and the hint of `E-BUILD-WRITE` tells the user to delete it.
- A path is in `build/` if the path as written, made absolute and cleaned, is inside it, or if any step is inside it when the path is followed link by link. So `build/x.md`, `./build/x.md`, `chapters/../build/x.md`, an absolute path, a link to a file in `build/` and a path through a linked directory all count. `link.md -> build/body.typ -> ../x.md` counts too, although the final file is outside: a build would replace the link in `build/`. The project directory itself may be given through a symbolic link.
- The steps count whether or not the file exists, so a link to a missing file in `build/` counts too. Parts of the path that do not exist are taken as written. A path in `build/` to a missing file gives only this error.
- `build/` is recognised as a directory, not by the spelling of its name: where the file system ignores case (usual on macOS), `Build/x.md` counts too once `build/` exists.
- `build` itself, not a file in it, is a directory and stays `E-PRJ-MISSING-FILE`.
- If `build` is itself a symbolic link, a file in its target that is reached by another path is not an error here; `pgm build` refuses such a build (D-51).
- Valid: `builds/x.md`, `chapters/build/x.md`, `../other/build/x.md`, and the files of a project whose own directory is named `build`, outside its own `build/`.

## Examples shipped in the code repository

`examples/article/`, `examples/book/` and `examples/presentation/` are projects as created by `init` with their own content, richer for the article and the book and about 6 slides for the presentation. There are two differences: they do not have the installed fonts, and their `pgm.yml` has `fonts: { paths: [fonts] }` without `ignore_system: true`, because otherwise they would not find Noto Serif, or Noto Sans and Noto Sans Mono for the presentation (D-74). On a computer without these fonts a build in `examples/` gives `W-FONT-MISSING`. The tests of `examples/presentation/` therefore build a copy with the two families from `assets/fonts` and with `ignore_system: true` (doc 12). The examples double as golden integration tests (doc 12) and are the basis of the user documentation (`docs/user/`, backlog task 037).
