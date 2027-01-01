# Команден интерфейс

Всички команди на `pgm`.

## Общо

<!-- snippet: sh -->
```sh
pgm help
```

<!-- snippet: output -->
```text
Usage: pgm <command> [arguments]

Commands:
  init         create a new document project: an article, a book, a presentation or a local template
  add          add a chapter or an appendix to the project in the current directory
  build        check the project and compile it to a PDF in build/
  check        validate the configuration, locale, labels, references, citations and image files; no Typst needed
  fonts        list the fonts visible to the build and report missing families
  doctor       report the Typst version, the font directories and the platform
  setup typst  install the pinned Typst version
  version      print the pgm version and the pinned Typst version
  help         print this list, or the help of one command

Run "pgm help <command>" or "pgm <command> --help" for the help of one command.
```

Помощта за една команда показва флаговете ѝ, кодовете за изход и пример: `pgm help build` или `pgm build --help`. Краткият флаг е `-h`.

- `[dir]` е папката на проекта. Без нея командата работи в текущата папка.
- Флаговете се пишат преди папката: `pgm check --strict my-article`. При `pgm init` е обратното: първо вид и папка, после флагове.
- Флаг без стойност е изключен, освен ако го напишете.

`pgm` търси Typst в `~/.pgm/bin`, а после в `PATH`. Папката `~/.pgm` може да се смени с променливата на средата `PGM_HOME`.

## `pgm init`

`pgm init <type> [dir] [flags]` създава нов проект. Видът е `article` (статия), `book` (книга), `presentation` (презентация) или името на ваш шаблон в папка `templates/`. Без `[dir]` флагът `--name` е задължителен и папката получава това име.

<!-- snippet: sh -->
```sh
pgm init article my-article --title "Free Fall" --author "Anna Example" --lang en
```

| Флаг | По подразбиране | Значение |
|---|---|---|
| `--name <name>` | името на папката | име на проекта и на PDF файла |
| `--title <text>` | името на проекта | заглавие |
| `--author <text>` | не е зададен | автор |
| `--lang <language>` | `bg` | език на документа: `bg` или `en` |
| `--template <name>` | същият като вида | шаблон за `layout.yml` и `styles.yml` |
| `--force` | изключен | позволява папка, която не е празна; наличните файлове се запазват |
| `--overwrite` | изключен | само заедно с `--force`: заменя наличните файлове, които има и в шаблона |
| `--dry-run` | изключен | само показва какво ще се създаде |

Кодове за изход: 0, 1, 2, 4.

### Защо не презаписва

За да не изгубите работата си, `pgm init` отказва папка, в която вече има файлове:

<!-- snippet: sh exit=1 -->
```sh
pgm init article my-article
pgm init article my-article
```

<!-- snippet: output -->
```text
my-article: error E-INIT-DIR: the directory is not empty (hint: choose another directory, or use --force to add the missing files and keep the existing ones)
```

С `--force` се добавят само липсващите файлове. Редовете `keep` показват запазените:

<!-- snippet: sh project=article -->
```sh
pgm init article . --force
```

<!-- snippet: output -->
```text
keep .gitignore
keep article.md
keep figures/fall.svg
keep fonts/DejaVuSansMono/DejaVuSansMono-Bold.ttf
keep fonts/DejaVuSansMono/DejaVuSansMono-BoldOblique.ttf
keep fonts/DejaVuSansMono/DejaVuSansMono-Oblique.ttf
keep fonts/DejaVuSansMono/DejaVuSansMono.ttf
keep fonts/DejaVuSansMono/LICENSE
keep fonts/NotoSans/NotoSans-Bold.ttf
keep fonts/NotoSans/NotoSans-BoldItalic.ttf
keep fonts/NotoSans/NotoSans-Italic.ttf
keep fonts/NotoSans/NotoSans-Regular.ttf
keep fonts/NotoSans/OFL.txt
keep fonts/NotoSansMono/NotoSansMono-Bold.ttf
keep fonts/NotoSansMono/NotoSansMono-Regular.ttf
keep fonts/NotoSansMono/OFL.txt
keep fonts/NotoSerif/NotoSerif-Bold.ttf
keep fonts/NotoSerif/NotoSerif-BoldItalic.ttf
keep fonts/NotoSerif/NotoSerif-Italic.ttf
keep fonts/NotoSerif/NotoSerif-Regular.ttf
keep fonts/NotoSerif/OFL.txt
keep layout.yml
keep pgm.yml
keep refs.bib
keep styles.yml
```

## `pgm add`

`pgm add chapter <име>` и `pgm add appendix <име>` добавят файл с текст към проекта в текущата папка.

<!-- snippet: sh project=book -->
```sh
pgm add chapter results
```

<!-- snippet: output -->
```text
create chapters/03-results.md
update pgm.yml
```

Новата глава получава следващия номер и ред в `content` на `pgm.yml`, преди приложенията. Файлът започва нова страница и има заглавие, направено от името: `# Results`. Сменете го с вашето.

Приложение се добавя накрая и получава следващата буква:

<!-- snippet: sh project=book -->
```sh
pgm add appendix tables
```

<!-- snippet: output -->
```text
create appendices/b-tables.md
update pgm.yml
```

Името се пише с малки латински букви и цифри, с тире между думите:

<!-- snippet: sh project=book exit=2 -->
```sh
pgm add chapter "New chapter"
```

<!-- snippet: output -->
```text
pgm: add: invalid slug "New chapter": use lower-case ASCII letters and digits, with single hyphens between words, for example getting-started
...
```

В `pgm.yml` списъкът `content` трябва да е с по един файл на ред, както го създава `pgm init`.

Командата няма флагове. Кодове за изход: 0, 1, 2.

## `pgm check`

`pgm check [--strict] [--no-raw] [dir]` проверява проекта, без да създава PDF и без да има нужда от Typst: YAML файловете, надписите, синтаксиса на текста, етикетите и препратките, цитатите и дали изображенията съществуват. Ако няма грешки, не отпечатва нищо.

<!-- snippet: sh -->
```sh
pgm init article my-article
pgm check --strict my-article
```

| Флаг | По подразбиране | Значение |
|---|---|---|
| `--strict` | изключен | предупрежденията са грешки |
| `--no-raw` | изключен | блоковете със суров Typst са грешка |

Кодове за изход: 0, 1, 2, 4.

Пример за грешка в текста:

<!-- snippet: markdown error=E-SRC-DIRECTIVE -->
```md
{pagebrake}
```

<!-- snippet: output -->
```text
article.md:1:1: error E-SRC-DIRECTIVE: unknown directive "pagebrake" (hint: use one of: pagebreak, continue, toc, lof, lot, bibliography, index, appendix, pages, layout, colbreak)
```

Грешки в самите формули и липсващи шрифтове се виждат едва при `pgm build`.

## `pgm build`

`pgm build [flags] [dir]` прави същите проверки като `pgm check` и след това създава PDF файла.

<!-- snippet: sh -->
```sh
pgm init article my-article
pgm build my-article
```

Тук PDF файлът е `my-article/build/my-article.pdf`. При грешка нов PDF няма. Предупрежденията не спират компилирането. Останалите файлове в `build/` са междинни и всяко компилиране ги записва отново.

| Флаг | По подразбиране | Значение |
|---|---|---|
| `--typst-path <file>` | Typst от `~/.pgm/bin` или `PATH` | коя програма Typst да се използва |
| `--allow-typst-mismatch` | изключен | друга версия на Typst дава предупреждение, а не грешка; само за разработка |
| `--no-raw` | изключен | блоковете със суров Typst са грешка |

Флагът `--strict` е само за `pgm check`. Кодове за изход: 0, 1, 2, 3, 4.

## `pgm fonts`

`pgm fonts [flags] [dir]` показва шрифтовете, които Typst вижда, и предупреждава за тези, които липсват.

<!-- snippet: sh project=article -->
```sh
pgm fonts
```

<!-- snippet: output -->
```text
...
Libertinus Serif
  normal 400 100% (embedded)
...
```

| Флаг | По подразбиране | Значение |
|---|---|---|
| `--typst-path <file>` | Typst от `~/.pgm/bin` или `PATH` | коя програма Typst да се използва |
| `--allow-typst-mismatch` | изключен | друга версия на Typst дава предупреждение, а не грешка; само за разработка |

Кодове за изход: 0 (също и когато липсва шрифт), 1, 2, 3, 4. Как се чете списъкът е обяснено в [Шрифтове и език](06-fonts-and-language.md).

## `pgm doctor`

`pgm doctor [--typst-path <file>]` показва средата: версии, система, къде е Typst и дали съществуват папките с шрифтове на проекта в текущата папка. Използвайте я първо, когато нещо не работи.

<!-- snippet: sh project=article -->
```sh
pgm doctor
```

<!-- snippet: output -->
```text
pgm: ...
platform: ...
pgm home: ...
typst: 0.15.1 (...)
font dir: fonts (found)
```

| Флаг | По подразбиране | Значение |
|---|---|---|
| `--typst-path <file>` | Typst от `~/.pgm/bin` или `PATH` | коя програма Typst да се използва |

Кодове за изход: 0, 2, 3, 4.

## `pgm setup typst`

Инсталира нужната версия на Typst в `~/.pgm/bin`. Има нужда от интернет. Ако тази версия вече е там, не променя нищо.

<!-- snippet: sh -->
```sh
pgm setup typst
```

Командата няма флагове. Кодове за изход: 0, 2, 3.

## `pgm version`

Показва версията на `pgm` и версията на Typst, която е нужна. `pgm --version` показва същото.

<!-- snippet: sh -->
```sh
pgm version
```

<!-- snippet: output -->
```text
pgm ...
typst 0.15.1 (pinned)
```

Командата няма флагове. Кодове за изход: 0, 2.

## Кодове за изход

| Код за изход | Значение |
|---|---|
| 0 | успех; може да има предупреждения |
| 1 | грешка в проекта или документа |
| 2 | сгрешена команда, флаг или аргумент |
| 3 | Typst липсва, е друга версия или не може да се инсталира |
| 4 | вътрешна грешка на `pgm` |

Кодът за изход е удобен в скриптове: всичко, различно от 0, означава неуспех.

При сгрешена команда се отпечатва обяснение, а след него списъкът на командите. Тук флагът трябва да е преди папката:

<!-- snippet: sh exit=2 -->
```sh
pgm init article my-article
pgm check my-article --strict
```

<!-- snippet: output -->
```text
pgm: check: unexpected argument "--strict"
...
```

## Съобщения

<!-- snippet: sh exit=1 -->
```sh
pgm check no-such-dir
```

<!-- snippet: output -->
```text
pgm.yml: error E-PRJ-NO-CONFIG: project directory does not exist (hint: pass the directory that contains pgm.yml, or create a project with pgm init)
```

Всяко съобщение е на един ред: `файл:ред:колона: error КОД: текст (hint: съвет)`. При предупреждение вместо `error` пише `warning`, а кодът започва с `W-`. Редът и колоната липсват, когато не са известни, както в примера. Когато съобщението не е за определен файл, на мястото на файла пише `pgm`.
