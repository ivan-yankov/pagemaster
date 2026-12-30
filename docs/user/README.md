# Потребителска документация / User documentation

Как се пишат и компилират документи с PageMaster. Не е за разработчиците на системата: архитектурата и правилата са в `../design/`.

How to write and build documents with PageMaster. Not for the developers of the tool: architecture and rules are in `../design/`.

## Езици / Languages

Документацията е на два езика с еднаква структура и еднакви имена на файлове: `bg/` (български) и `en/` (English). Бележка: при промяна на единия език се променя и другият. / The documentation exists in two languages with identical structure and file names: `bg/` and `en/`. A change in one language is made in the other too.

## Съдържание / Contents

Статус: написана и на двата езика. Всеки пример се изпълнява от теста `TestUserDocsSnippets`. / Status: written in both languages. Every example is run by the test `TestUserDocsSnippets`.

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
2. Всеки пример с код се проверява от теста `TestUserDocsSnippets` в `internal/cli/user_docs_test.go`. Над всеки ограден блок стои маркер, например `<!-- snippet: markdown -->`, който казва как се проверява блокът. Блок без маркер е грешка. Видовете маркери са описани в началото на теста. / Every code example is checked by the test `TestUserDocsSnippets` in `internal/cli/user_docs_test.go`. Above every fenced block there is a marker, for example `<!-- snippet: markdown -->`, which says how the block is checked. A block without a marker is an error. The kinds of markers are described at the start of the test.
3. Един и същ термин за едно и също нещо, по речника по-долу. / One term for one thing, per the glossary below.
4. Кратки изречения; първо пример, после обяснение. / Short sentences; example first, then explanation.
5. Структурата на `bg/` и `en/` е еднаква: същите заглавия и същите маркери в същия ред. / `bg/` and `en/` have the same headings and the same markers in the same order.
6. В страниците не остават указания за автора (`TODO`). Единствените HTML коментари са маркерите от правило 2. / No author hints (`TODO`) remain in the pages. The only HTML comments are the markers of rule 2.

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
