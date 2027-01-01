# Начало

Как да инсталирате PageMaster, да създадете първия си проект и да получите PDF.

## Изисквания

- Linux или macOS. Windows не се поддържа, но можете да използвате WSL (Windows Subsystem for Linux).
- Typst, точно версия 0.15.1. Инсталира се с една команда, вижте по-долу.
- Не е нужно да инсталирате шрифтове. `pgm init` слага във всеки нов проект шрифтовете, които вградените шаблони използват. Те имат кирилица. За други шрифтове вижте [Шрифтове и език](06-fonts-and-language.md).

## Инсталиране

### Програмата `pgm`

Има два начина:

- **От готов архив.** Името му е `pgm_<версия>_<система>_<процесор>.tar.gz`, където системата е `linux` или `darwin` (macOS), а процесорът е `amd64` или `arm64`. Разархивирайте го, например с `tar -xzf`. Програмата `pgm` е в папката вътре.
- **От изходния код.** Нужен е Go 1.22 или по-нова версия. В главната папка на хранилището на PageMaster изпълнете:

<!-- snippet: sh -->
```sh
make build  # creates bin/pgm
```

И в двата случая копирайте файла `pgm` в папка, която е в `PATH`, например `~/.local/bin`.

### Typst

<!-- snippet: sh -->
```sh
pgm setup typst
```

Командата изтегля нужната версия, проверява изтегления файл и го записва в `~/.pgm/bin`. Работи на Linux и macOS и има нужда от програмите `tar` и `xz`. На друга система инсталирайте Typst ръчно и го сложете в `PATH`.

### Проверка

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

## Първа статия

<!-- snippet: sh -->
```sh
pgm init article my-article --lang en
cd my-article
pgm check
pgm build
```

- `pgm init` създава папка `my-article` с малка, но пълна статия. Без `--lang en` езикът на документа е български. Примерният текст винаги е на английски.
- `pgm check` търси грешки, без да създава PDF.
- `pgm build` прави същата проверка и после създава PDF файла: `build/my-article.pdf`.

Когато всичко е наред, `pgm check` и `pgm build` не отпечатват нищо.

Сега отворете `article.md`, заменете текста със своя и изпълнете отново `pgm build`. Заглавието, авторът и името на PDF файла са в `pgm.yml`. Заглавието, което се отпечатва на първата страница, е в текста.

## Първа книга

<!-- snippet: sh -->
```sh
pgm init book my-book --lang en
cd my-book
pgm add chapter results
pgm build
```

Книгата има по един файл за всяка глава. `pgm add` създава файла на нова глава и го добавя в списъка `content` в `pgm.yml`. PDF файлът е `build/my-book.pdf`.

За какво служи всеки файл е описано в [Структура на проекта](02-project-structure.md).

## Първа презентация

<!-- snippet: sh -->
```sh
pgm init presentation my-slides --title "Free Fall" --author "Anna Example" --lang en
cd my-slides
pgm build
```

PDF файлът е `build/my-slides.pdf`. Всяка страница е един слайд с формата 16:9 на повечето екрани. Заглавието и авторът вече са на заглавния слайд.

Сега отворете `presentation.md`, напишете датата на мястото на `YYYY-MM-DD` и заменете примерните слайдове със своите. Как се пишат слайдове е описано в [Синтаксис на изходния текст](03-source-syntax.md), в „Слайдове“.

### Показване на слайдовете

Отворете PDF файла в програма за преглед и включете целия екран:

| Програма | Клавиши |
|---|---|
| Evince (програмата за преглед на документи в GNOME) | F5 |
| Okular | Ctrl+Shift+P |
| Firefox | Ctrl+Alt+P; на macOS Command+Option+P |
| Adobe Acrobat Reader | Ctrl+L |
| Preview на macOS | Control+Command+F |

В Evince интервалът, стрелката надясно или надолу показва следващия слайд, стрелката наляво или нагоре предишния, а Esc приключва презентацията. Клавишите може да са други в различните версии, затова ги пробвайте преди представянето.

Бележки за говорещия няма. Дръжте ги в отделен документ.

## Когато нещо не е наред

Съобщенията са на английски и имат еднакъв вид: `файл:ред:колона`, код на грешката, обяснение и съвет след `hint`. Ето трите най-чести грешки.

### Препратка към етикет, който не съществува

<!-- snippet: markdown error=E-REF-UNKNOWN -->
```md
$$ E = m c^2 $$ {#eq:energy}

{@eq:enrgy} is the most famous equation in physics.
```

<!-- snippet: output -->
```text
article.md:3:1: error E-REF-UNKNOWN: unknown label "eq:enrgy" (hint: did you mean "eq:energy"?)
```

Грешката е във файла `article.md`, на ред 3, колона 1. Съветът показва верния етикет.

### Изображение, което липсва

<!-- snippet: markdown error=E-PRJ-MISSING-FILE -->
```md
![Distance of a free fall](figures/fal.svg){#fig:fall}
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

Всички кодове за конфигурацията са в [Конфигурация](05-configuration.md), а кодовете за изход са в [Команден интерфейс](07-cli.md).
