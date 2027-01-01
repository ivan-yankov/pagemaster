# Шрифтове и език

Как да получите правилен български текст и подходящи шрифтове.

## Шрифтове

Шрифтът на целия документ се задава в стил `body`, а този на програмния код в стил `code`:

<!-- snippet: yaml file=styles.yml -->
```yaml
styles:
  body:
    font: { family: "Libertinus Serif", size: 11pt }
  code:
    font: { family: "DejaVu Sans Mono", size: 9pt }
```

Името е това, което показва `pgm fonts`. По подразбиране текстът използва Noto Serif, а кодът DejaVu Sans Mono. Формулите винаги са с New Computer Modern Math.

`pgm` намира шрифтовете на три места:

1. в папката `fonts/` на проекта;
2. сред шрифтовете на системата;
3. в самия Typst: Libertinus Serif, New Computer Modern, New Computer Modern Math и DejaVu Sans Mono.

`pgm init` слага Noto Serif и DejaVu Sans Mono в `fonts/` на всеки нов проект, затова не е нужно да ги инсталирате. В проект без тях, например по-стар, ги копирайте от библиотеката по-долу.

Ако един и същ шрифт е и инсталиран на компютъра, и в `fonts/`, използва се този на компютъра, без съобщение. Той може да е друга версия. За да се използват само файловете на проекта, вижте „Еднакъв резултат на всеки компютър“ по-долу.

### Още шрифтове от библиотеката на PageMaster

В папката [assets/fonts](../../../assets/fonts/) на хранилището на PageMaster са тези шрифтове, всеки в своя папка заедно с лиценза си:

| Шрифт | Папка | В нов проект |
|---|---|---|
| Noto Serif | `NotoSerif` | да |
| DejaVu Sans Mono | `DejaVuSansMono` | да |
| Noto Sans | `NotoSans` | не |
| Noto Sans Mono | `NotoSansMono` | не |
| JetBrains Mono | `JetBrainsMono` | не |
| Liberation Serif | `LiberationSerif` | не |
| Liberation Sans | `LiberationSans` | не |
| Liberation Mono | `LiberationMono` | не |

Няма команда, която добавя шрифт от библиотеката в проект. Копирайте го ръчно, например Noto Sans:

1. Копирайте цялата папка `assets/fonts/NotoSans/` на хранилището в `fonts/` на проекта си, така че да имате `fonts/NotoSans/`. Запазете файла с лиценза в нея.
2. Задайте шрифта в `styles.yml`. Името е с интервали, за разлика от името на папката:

<!-- snippet: yaml file=styles.yml -->
```yaml
styles:
  body:
    font: { family: "Noto Sans", size: 11pt }
```

3. Изпълнете `pgm fonts` в проекта. В списъка трябва да има `Noto Sans` с файлове от `fonts/NotoSans/` и да няма предупреждение `W-FONT-MISSING` за него.

По същия начин можете да добавите шрифтове от други места.

### Подходящи шрифтове

Тези шрифтове имат кирилица и отворен лиценз:

| Шрифт | Лиценз | Български форми на буквите |
|---|---|---|
| Noto Serif, Noto Sans, JetBrains Mono | OFL | не са потвърдени |
| Noto Sans Mono | OFL | не, във версията, която проверихме |
| DejaVu Serif, DejaVu Sans, DejaVu Sans Mono | свободен (Bitstream Vera и Arev) | не |
| Liberation Serif, Liberation Sans, Liberation Mono | OFL | не |
| PT Serif | OFL | не са потвърдени |
| Source Serif 4, Source Sans 3 | OFL | има данни, че ги съдържат, но не сме ги проверили |

За българските форми вижте „Български език“ по-долу.

### Еднакъв резултат на всеки компютър

Сложете всички нужни шрифтове в `fonts/` и изключете тези на системата. В нов проект шрифтовете на вградените шаблони вече са там:

<!-- snippet: yaml file=pgm.yml -->
```yaml
fonts: { paths: [fonts], ignore_system: true }
```

Така `pgm` не използва шрифтовете, инсталирани на компютъра, а само тези в `fonts/` и в самия Typst, и резултатът е еднакъв навсякъде. `paths` може да съдържа и други папки.

С `ignore_system: true` знак, който липсва във всички налични шрифтове, се отпечатва като квадратче, а `pgm build` не дава съобщение. Грешка има само ако е зададен `output.pdf_standard`. Затова разгледайте необичайните знаци в готовия PDF файл и добавете в `fonts/` шрифт, който ги съдържа.

## Проверка на шрифтовете

<!-- snippet: sh project=article -->
```sh
pgm fonts
```

<!-- snippet: output -->
```text
...
DejaVu Sans Mono
  normal 400 100% (embedded)
...
Libertinus Serif
  normal 400 100% (embedded)
...
```

На реда без отстъп е името на шрифта. Под него са вариантите му: вид (`normal` или `italic`), дебелина (400 е обикновен, 700 е получер), ширина и файл. `(embedded)` означава, че шрифтът е вграден в Typst.

Ако стил използва шрифт, който липсва, след списъка има предупреждение `W-FONT-MISSING` с името на шрифта и стиловете, които го използват. Същото предупреждение дава и `pgm build`. PDF файлът се създава, но с друг шрифт. Добавете файловете на шрифта в `fonts/` или сменете `family` в `styles.yml`.

`pgm check` не проверява шрифтовете.

## Български език

<!-- snippet: yaml file=pgm.yml -->
```yaml
language: bg
```

Това е стойността в нов проект. Тя определя:

- думите, които `pgm` добавя: „Фигура“, „Таблица“, „Съдържание“ и други;
- кои форми на буквите се използват, ако шрифтът има повече от една.

Възможните езици са `bg` и `en`.

### Български форми на буквите

В българската типография букви като „д“, „л“ и „т“ имат своя форма, различна от руската. Дали ще я видите, зависи само от шрифта:

- За Source Serif 4 и Source Sans 3 има данни, че съдържат българските форми и ги включват за български текст, но не сме ги проверили. Ако изберете някой от тях, разгледайте буквите в готовия PDF файл.
- DejaVu, Liberation и Libertinus Serif имат само руските форми.
- Някои шрифтове, например FreeSerif, пазят българските форми като допълнителен набор. `pgm` не може да го включи и текстът остава с руските форми.

## Надписи

Думите „Фигура“, „Таблица“, „Приложение“ и „Съдържание“ идват от вграден списък за езика на документа. За да смените някои от тях, създайте файл `locales/bg.yml` в проекта:

<!-- snippet: yaml file=locales/bg.yml -->
```yaml
names:
  figure: "Фиг."
  table: "Табл."
  bibliography: "Използвана литература"
```

Пишете само надписите, които променяте. За документ на английски файлът е `locales/en.yml`:

<!-- snippet: yaml file=locales/en.yml -->
```yaml
names:
  figure: "Fig."
  bibliography: "Bibliography"
```

| Ключ | Български | Английски | Къде се вижда |
|---|---|---|---|
| `figure` | Фигура | Figure | надписи и препратки |
| `table` | Таблица | Table | надписи и препратки |
| `scheme` | Схема | Scheme | надписи и препратки |
| `section` | Раздел | Section | препратки към заглавия |
| `appendix` | Приложение | Appendix | заглавия на приложения и препратки |
| `equation` | Формула | Equation | препратки, ако форматът им съдържа `{name}` |
| `contents` | Съдържание | Contents | заглавие на `{toc}` |
| `list_of_figures` | Списък на фигурите | List of Figures | заглавие на `{lof}` |
| `list_of_tables` | Списък на таблиците | List of Tables | заглавие на `{lot}` |
| `index` | Азбучен указател | Index | заглавие на `{index}` |
| `bibliography` | Литература | References | заглавие на `{bibliography}` |

Списъкът има и ключове `chapter` („Глава“), `abstract` („Резюме“) и `keywords` („Ключови думи“), но `pgm` не отпечатва тези думи. Ако ви трябват, напишете ги в текста.

## Кавички и пренасяне

По подразбиране кавичките се отпечатват така, както са написани. Ако искате български кавички, въведете ги направо:

<!-- snippet: markdown -->
```md
The book “Two New Sciences” is from the year 1638.

Книгата „Две нови науки“ е от 1638 година.

These are "straight" quotes.
```

Правите кавички могат да се превръщат в типографски автоматично. Напишете в `pgm.yml`:

<!-- snippet: yaml file=pgm.yml -->
```yaml
text: { smart_quotes: true }
```

Думите не се пренасят на срички в края на реда и това не може да се включи:

<!-- snippet: yaml file=pgm.yml error=E-CFG-VALUE -->
```yaml
text: { hyphenation: true }
```

<!-- snippet: output -->
```text
pgm.yml:1:22: error E-CFG-VALUE: text.hyphenation: hyphenation is not available in version 1 (hint: remove the key or write hyphenation: false)
```

Ако при двустранно подравняване интервалите между думите стават твърде големи, задайте `align: left` в стил `body`.
