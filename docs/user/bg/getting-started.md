# Начало

Как да инсталирате PageMaster, да създадете първия си проект и да получите PDF.

## Какво е PageMaster

Пишете текста в Markdown:

<!-- snippet: markdown -->
```md
# Въведение {#sec:intro}

Силата, масата и ускорението са свързани с **втория закон на Нютон**:

$$ F = m a $$ {#eq:newton}

От формула {@eq:newton} следва, че $a = F/m$.
```

Командата `pgm build` превръща този текст в PDF. Заглавието и формулата получават номера, а препратката в последното изречение показва номера на формулата.

Видът на документа (страница, шрифтове, отстояния, номерация) се описва отделно, в няколко YAML файла. Страниците оформя програмата Typst, която `pgm` стартира вместо вас.

## Изисквания

- Linux или macOS. Windows се поддържа само доколкото е възможно.
- Typst, точно версия 0.15.1. Инсталира се с една команда, вижте следващия раздел.
- Шрифт с кирилица. Новите проекти използват Noto Serif. Ако го няма на компютъра, вижте [Шрифтове и език](fonts-and-language.md).
- Go 1.22 или по-нова версия, за да компилирате самата програма `pgm`.

Когато `pgm` вече е инсталирана, проверете средата така:

<!-- snippet: sh -->
```sh
pgm doctor
```

<!-- snippet: output -->
```text
pgm: ...
platform: ...
pgm home: ...
typst: 0.15.1 (...)
font dirs: no project in this directory
```

Ако на реда `typst:` пише `not usable`, Typst липсва или е друга версия. Съобщението за грешка казва какво да направите.

## Инсталиране

Засега няма готови пакети: `pgm` се компилира от хранилището на PageMaster. В главната му папка изпълнете:

<!-- snippet: sh -->
```sh
make build  # създава bin/pgm
```

Копирайте файла `bin/pgm` в папка, която е в `PATH`, например `~/.local/bin`. След това инсталирайте Typst:

<!-- snippet: sh -->
```sh
pgm setup typst
```

Командата изтегля нужната версия, проверява изтегления файл и го записва в `~/.pgm/bin`. Работи на Linux и macOS и има нужда от програмите `tar` и `xz`. На друга система инсталирайте Typst ръчно и го сложете в `PATH`.

Накрая проверете версиите:

<!-- snippet: sh -->
```sh
pgm version
```

<!-- snippet: output -->
```text
pgm ...
typst 0.15.1 (pinned)
```

## Първи проект

<!-- snippet: sh -->
```sh
pgm init article my-article
```

<!-- snippet: output -->
```text
create .gitignore
create article.md
create figures/fall.svg
create fonts/.gitkeep
create layout.yml
create pgm.yml
create refs.bib
create styles.yml
```

Командата създава папка `my-article` с малка, но пълна статия. Примерният текст е на английски. Заменете го със своя.

| Файл | За какво служи |
|---|---|
| `article.md` | текстът на статията |
| `pgm.yml` | проектът: заглавие, автор, език, списък на файловете с текст |
| `layout.yml` | страница, колонтитули, номерация |
| `styles.yml` | шрифтове, размери, отстояния |
| `refs.bib` | източниците, които цитирате |
| `.gitignore` | указания за Git, ако го използвате |

Езикът на нов проект е български. За английски документ добавете `--lang en`. За книга напишете `pgm init book my-book`.

## Структура на проекта

Статия:

<!-- snippet: tree -->
```text
my-article/
  .gitignore
  article.md      # текстът
  figures/        # изображенията
    fall.svg
  fonts/          # шрифтове само за този проект
  layout.yml
  pgm.yml
  refs.bib
  styles.yml
```

Книга:

<!-- snippet: tree project=book -->
```text
my-book/
  .gitignore
  appendices/             # приложенията
    a-supplement.md
  chapters/               # главите, по един файл за всяка
    01-introduction.md
    02-methods.md
  figures/                # изображенията
  fonts/                  # шрифтове само за този проект
  front/                  # страниците преди първата глава
    preface.md
    titlepage.md
  layout.yml
  locales/                # променени надписи, например „Фигура“
  pgm.yml
  refs.bib
  styles.yml
  templates/              # ваши шаблони
```

Папката `build/` се появява при първото компилиране. Не пазете нищо в нея: `pgm` презаписва и изтрива файлове там.

Редът на главите не зависи от имената на файловете, а от списъка `content` в `pgm.yml`.

## Първо компилиране

<!-- snippet: sh -->
```sh
pgm init article my-article
cd my-article
pgm check
pgm build
```

`pgm check` търси грешки, без да създава PDF. `pgm build` прави същата проверка и после създава `build/my-article.pdf`. Когато всичко е наред, двете команди не отпечатват нищо.

Името на PDF файла идва от ключа `name` в `pgm.yml`.

## Когато нещо не е наред

Съобщенията са на английски и имат еднакъв вид: `файл:ред:колона`, код на грешката, обяснение и съвет след `hint`. Ето трите най-чести грешки.

### Препратка към етикет, който не съществува

<!-- snippet: markdown error=E-REF-UNKNOWN -->
```md
$$ E = m c^2 $$ {#eq:energy}

{@eq:enrgy} е най-известната формула във физиката.
```

<!-- snippet: output -->
```text
article.md:3:1: error E-REF-UNKNOWN: unknown label "eq:enrgy" (hint: did you mean "eq:energy"?)
```

Грешката е във файла `article.md`, на ред 3, колона 1. Съветът показва верния етикет.

### Изображение, което липсва

<!-- snippet: markdown error=E-PRJ-MISSING-FILE -->
```md
![Път при свободно падане](figures/fal.svg){#fig:fall}
```

<!-- snippet: output -->
```text
article.md:1:1: error E-PRJ-MISSING-FILE: image "figures/fal.svg" does not exist (hint: create the image or fix the path, which is relative to the content file)
```

Пътят до изображението се брои от папката на файла с текста, а не от папката на проекта.

### Сгрешен ключ в YAML файл

<!-- snippet: yaml file=layout.yml error=E-CFG-UNKNOWN-KEY -->
```yaml
margin: { left: 30mm }
```

<!-- snippet: output -->
```text
layout.yml:1:1: error E-CFG-UNKNOWN-KEY: unknown key "margin" at top level (hint: did you mean "margins"?)
```

Всички кодове за конфигурацията са в [Конфигурация](configuration.md), а кодовете за изход са в [Команден интерфейс](cli.md).
