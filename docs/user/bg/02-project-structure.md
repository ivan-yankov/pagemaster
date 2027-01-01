# Структура на проекта

Файловете на проекта и как няколко файла образуват един документ.

## Статия

`pgm init article my-article` създава:

<!-- snippet: tree -->
```text
my-article/
  .gitignore
  article.md      # the text
  figures/        # the images
    fall.svg
  fonts/          # fonts for this project only
    DejaVuSansMono/
      DejaVuSansMono-Bold.ttf
      DejaVuSansMono-BoldOblique.ttf
      DejaVuSansMono-Oblique.ttf
      DejaVuSansMono.ttf
      LICENSE
    NotoSans/
      NotoSans-Bold.ttf
      NotoSans-BoldItalic.ttf
      NotoSans-Italic.ttf
      NotoSans-Regular.ttf
      OFL.txt
    NotoSansMono/
      NotoSansMono-Bold.ttf
      NotoSansMono-Regular.ttf
      OFL.txt
    NotoSerif/
      NotoSerif-Bold.ttf
      NotoSerif-BoldItalic.ttf
      NotoSerif-Italic.ttf
      NotoSerif-Regular.ttf
      OFL.txt
  layout.yml
  pgm.yml
  refs.bib
  styles.yml
```

## Книга

`pgm init book my-book` създава:

<!-- snippet: tree project=book -->
```text
my-book/
  .gitignore
  appendices/             # the appendices
    a-supplement.md
  chapters/               # the chapters, one file for each
    01-introduction.md
    02-methods.md
  figures/                # the images
  fonts/                  # fonts for this project only
    DejaVuSansMono/
      DejaVuSansMono-Bold.ttf
      DejaVuSansMono-BoldOblique.ttf
      DejaVuSansMono-Oblique.ttf
      DejaVuSansMono.ttf
      LICENSE
    NotoSans/
      NotoSans-Bold.ttf
      NotoSans-BoldItalic.ttf
      NotoSans-Italic.ttf
      NotoSans-Regular.ttf
      OFL.txt
    NotoSansMono/
      NotoSansMono-Bold.ttf
      NotoSansMono-Regular.ttf
      OFL.txt
    NotoSerif/
      NotoSerif-Bold.ttf
      NotoSerif-BoldItalic.ttf
      NotoSerif-Italic.ttf
      NotoSerif-Regular.ttf
      OFL.txt
  front/                  # the pages before the first chapter
    preface.md
    titlepage.md
  layout.yml
  locales/                # changed labels, for example "Figure"
  pgm.yml
  refs.bib
  styles.yml
  templates/              # your own templates
```

`pgm add chapter <име>` и `pgm add appendix <име>` добавят още файлове, вижте [Команден интерфейс](07-cli.md).

## Презентация

`pgm init presentation my-presentation` създава:

<!-- snippet: tree project=presentation -->
```text
my-presentation/
  .gitignore
  figures/           # the images
    fall.svg
  fonts/             # fonts for this project only
    DejaVuSansMono/
      DejaVuSansMono-Bold.ttf
      DejaVuSansMono-BoldOblique.ttf
      DejaVuSansMono-Oblique.ttf
      DejaVuSansMono.ttf
      LICENSE
    NotoSans/
      NotoSans-Bold.ttf
      NotoSans-BoldItalic.ttf
      NotoSans-Italic.ttf
      NotoSans-Regular.ttf
      OFL.txt
    NotoSansMono/
      NotoSansMono-Bold.ttf
      NotoSansMono-Regular.ttf
      OFL.txt
    NotoSerif/
      NotoSerif-Bold.ttf
      NotoSerif-BoldItalic.ttf
      NotoSerif-Italic.ttf
      NotoSerif-Regular.ttf
      OFL.txt
  layout.yml
  pgm.yml
  presentation.md    # the slides
  styles.yml
```

Файл с източници няма. За да цитирате, добавете такъв, вижте „Файлът с източници“ по-долу.

## Файлове и папки

| Име | За какво служи |
|---|---|
| `pgm.yml` | проектът: заглавие, автор, език, списък на файловете с текст. Единственият задължителен файл освен текста |
| `layout.yml` | страница, колонтитули, номерация, вижте [Конфигурация](05-configuration.md) |
| `styles.yml` | шрифтове, размери, отстояния, вижте [Конфигурация](05-configuration.md) |
| файловете `.md` | текстът, вижте [Синтаксис на изходния текст](03-source-syntax.md) |
| `refs.bib` | източниците, които цитирате, вижте по-долу |
| `figures/` | изображенията. Името е само навик: пътят е в текста |
| `fonts/` | файлове с шрифтове за този проект, всеки шрифт с лиценза си. Новият проект има шрифтовете на вградените шаблони; можете да добавите и други, вижте [Шрифтове и език](06-fonts-and-language.md) |
| `locales/` | променени надписи, вижте [Шрифтове и език](06-fonts-and-language.md) |
| `templates/` | ваши шаблони, вижте по-долу |
| `.gitignore` | казва на Git да пропуска `build/` |
| `build/` | появява се при първото компилиране и съдържа PDF файла. Не пазете нищо в нея: `pgm` презаписва и изтрива файлове там |

Постоянни са само имената `pgm.yml`, `layout.yml`, `styles.yml`, `locales/`, `templates/` и `build/`. Всеки проект може да има `locales/` и `templates/`.

## Файлове с текст

### Името `*.pgm.md`

Препоръчваме имена, които завършват на `.pgm.md`, например `article.pgm.md` или `chapters/01-introduction.pgm.md`. Редакторите пак разпознават Markdown файл и го оцветяват, а името показва, че в текста има повече от обикновен Markdown.

`pgm init` и `pgm add` създават файлове, които завършват само на `.md`. За да следвате препоръката, преименувайте файла и сменете името му в `content`. `pgm` приема и двата вида имена, а `pgm add` брои и двата, когато избира следващия номер.

### Списъкът `content`

Документът се състои от файловете в `content` на `pgm.yml`, в този ред. Имената на файловете и номерата в тях нямат значение, а файл, който не е в списъка, не влиза в документа.

<!-- snippet: yaml file=pgm.yml project=book -->
```yaml
content:
  - front/titlepage.md
  - front/preface.md
  - chapters/01-introduction.md
  - chapters/02-methods.md
  - appendices/a-supplement.md
```

Пътищата се броят от папката на `pgm.yml`.

### Един документ от няколко файла

| Какво | Как действа между файловете |
|---|---|
| номера | номерацията на заглавия, фигури, таблици, формули и бележки продължава от файл във файл |
| етикети | важат в целия документ. `{@sec:methods}` намира заглавие във всеки файл, също и в следващ. Затова всеки етикет е уникален в целия документ |
| бележки под линия | имената им важат само в своя файл, затова всяка глава може да има `[^1]` |
| изображения | пътят се брои от папката на файла с текста: в `chapters/` той е `../figures/plan.svg`. Изображението трябва да е в папката на проекта |
| нова страница | новият файл не започва нова страница. Напишете `{pagebreak}` в началото на главата или задайте `page_start_levels`, вижте [Конфигурация](05-configuration.md) |
| директиви | `{pages}`, `{layout}` и `{appendix}` остават в сила и в следващите файлове |
| `{appendix}`, `{bibliography}` | най-много по веднъж в целия документ |
| отворени елементи | параграф, таблица с надписа ѝ и блок с `:::` завършват във файла, в който започват |
| списъци | списък в края на файл и списък от същия вид в началото на следващия са един списък. Ако искате два, поставете между тях параграф или заглавие |

### Front matter

Блокът YAML между два реда `---`, който други програми четат в началото на Markdown файл, е позволен само в първия файл с текст и не може да съдържа ключове. `title`, `author`, `date` и `keywords` са в `pgm.yml`:

<!-- snippet: markdown error=E-SRC-FRONTMATTER-KEY -->
```md
---
title: Free Fall
---

# Introduction
```

<!-- snippet: output -->
```text
article.md:2:1: error E-SRC-FRONTMATTER-KEY: front matter key "title" is not allowed (hint: remove it here and set it in pgm.yml)
```

## Файлът с източници

Източниците са в един файл във формат BibTeX. Името му е в ключа `bibliography` на `pgm.yml`. В новата презентация няма нито файла, нито името: създайте например `refs.bib` и напишете `bibliography: refs.bib`.

<!-- snippet: bibtex -->
```bibtex
@book{petrov2020,
  author    = {Petrov, Ivan},
  title     = {Introduction to Mechanics},
  publisher = {Sample Press},
  address   = {Sofia},
  year      = {2020},
}

@article{ivanova2022,
  author  = {Ivanova, Maria},
  title   = {Measuring Small Lengths},
  journal = {Sample Journal},
  volume  = {12},
  pages   = {34--41},
  year    = {2022},
}
```

Първата дума на записа, тук `petrov2020`, е ключът за цитата в текста: `[@petrov2020]`. Източник, който не е цитиран, дава предупреждение `W-CITE-UNUSED` и не се отпечатва.

## Шаблони

Шаблонът е готов набор от `layout.yml` и `styles.yml`. Вградени са `article`, `book` и `presentation`.

<!-- snippet: sh -->
```sh
pgm init article my-article --template book
```

Това е статия с оформлението на книга. `pgm init` копира `layout.yml` и `styles.yml` на шаблона в проекта. Променяйте направо копията.

Ако по-късно смените `template` в `pgm.yml`, копираните файлове продължават да имат предимство. За да се види новият шаблон, изтрийте от тях ключовете, които трябва да идват от него.

### Собствен шаблон

1. Създайте папка `templates/report/` в проекта.
2. Сложете в нея `layout.yml` и `styles.yml`. Може да има и само единия файл.
3. Напишете `template: report` в `pgm.yml`.

Собствен шаблон с името на вграден го замества.

### Нови проекти от собствен шаблон

Добавете в шаблона папка `scaffold/` с файловете на новия проект. Сред тях трябва да има `pgm.yml`. После, от папката, която съдържа `templates/`, напишете `pgm init report my-report`.

Във файловете `.yml` и `.md` на `scaffold/` командата `pgm init` заменя `{{name}}`, `{{title}}`, `{{author}}`, `{{language}}` и `{{template}}` със стойностите на новия проект. В YAML ги пишете без кавички: `title: {{title}}`.

`pgm init` слага в `fonts/` на новия проект и шрифтовете на вградените шаблони: Noto Serif, Noto Sans, Noto Sans Mono и DejaVu Sans Mono. Други шрифтове сложете в `scaffold/fonts/`. Ако файл там има същия път като някой от файловете, които `pgm init` добавя, новият проект получава вашия.

Препоръчваме реда `fonts: { paths: [fonts], ignore_system: true }` в `scaffold/pgm.yml`. Така новите проекти не използват шрифтовете на системата и изглеждат еднакво на всеки компютър. `pgm init` не добавя този ред към вашия шаблон. С него всички други шрифтове на шаблона трябва да са в `scaffold/fonts/`.

Можете да използвате и само оформлението на своя шаблон: `pgm init article my-article --template report`. Тогава `pgm.yml` идва от вградената статия и винаги има `ignore_system: true`, а `scaffold/` на `report` не се използва. Ако шаблонът използва други шрифтове освен тези четири, копирайте ги в `fonts/` на новия проект, вижте [Шрифтове и език](06-fonts-and-language.md).

`layout.yml` и `styles.yml` не се слагат в `scaffold/`, а файл `pgm.yml` направо в `templates/report/` е грешка.
