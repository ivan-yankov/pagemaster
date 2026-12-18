# Потребителска документация / User documentation

Как се пишат и компилират документи с PageMaster. Не е за разработчиците на системата: архитектурата и правилата са в `../design/`.

How to write and build documents with PageMaster. Not for the developers of the tool: architecture and rules are in `../design/`.

## Езици / Languages

Документацията е на два езика с еднаква структура и еднакви имена на файлове: `bg/` (български) и `en/` (English). Бележка: при промяна на единия език се променя и другият. / The documentation exists in two languages with identical structure and file names: `bg/` and `en/`. A change in one language is made in the other too.

## Съдържание / Contents

Статус: шаблони. Съдържанието се пише в задача 037. / Status: templates. Content is written in task 037.

| Файл / File | Български | English | Източник / Source (design) |
|---|---|---|---|
| `getting-started.md` | [Начало](bg/getting-started.md) | [Getting started](en/getting-started.md) | 09, 11 |
| `source-syntax.md` | [Синтаксис на изходния текст](bg/source-syntax.md) | [Source syntax](en/source-syntax.md) | 03 |
| `configuration.md` | [Конфигурация](bg/configuration.md) | [Configuration](en/configuration.md) | 04, 05, 06 |
| `math.md` | [Формули](bg/math.md) | [Math](en/math.md) | 07 |
| `cli.md` | [Команден интерфейс](bg/cli.md) | [Command line](en/cli.md) | 09 |
| `fonts-and-language.md` | [Шрифтове и език](bg/fonts-and-language.md) | [Fonts and language](en/fonts-and-language.md) | 10 |

Примерите са в `../../examples/` (статия и книга). / Examples are in `../../examples/` (an article and a book).

## Правила за писане / Writing rules

1. Само поведение, което съществува. Без вътрешности на системата (номера на инварианти, имена на пакети). / Only behaviour that exists. No internals (invariant IDs, package names).
2. Всеки пример с код е проверен с компилиране. Първо се пише примерът във `examples/` или в тест, после се копира тук. / Every code example is verified by building. The example is first written in `examples/` or a test, then copied here.
3. Един и същ термин за едно и също нещо, по речника по-долу. / One term for one thing, per the glossary below.
4. Кратки изречения; първо пример, после обяснение. / Short sentences; example first, then explanation.
5. Структурата на `bg/` и `en/` е еднаква: същите заглавия в същия ред. / `bg/` and `en/` have the same headings in the same order.
6. HTML коментарите `<!-- TODO(037) -->` са указания за автора и се махат, когато разделът е написан. / HTML comments `<!-- TODO(037) -->` are author hints; remove them when the section is written.

## Речник / Glossary

| Български | English | Бележка / Note |
|---|---|---|
| глава / заглавие | heading | `#` в Markdown; номерът се генерира |
| параграф | paragraph |  |
| стил | style | набор от свойства, `based_on` за наследяване |
| шаблон | template | готов набор от `layout.yml` и `styles.yml` |
| директива | directive | ред като `{pagebreak}` |
| етикет | label | `{#eq:име}` |
| препратка | cross-reference | `{@eq:име}` |
| цитат | citation | `[@ключ]` |
| библиография | bibliography |  |
| формула | equation / formula |  |
| фигура | figure |  |
| таблица | table |  |
| приложение | appendix |  |
| колонтитул | header / footer |  |
| полета | margins |  |
| съдържание | table of contents |  |
| бележка под линия | footnote |  |
| отстояние | spacing | между параграфи |
| отместване / отстъп | offset / indent | по нива на номерацията |
| висящ отстъп | hanging indent | следващите редове под текста |
| компилиране (build) | build | от изходен текст до PDF |
| проект | project | папката на един документ |
