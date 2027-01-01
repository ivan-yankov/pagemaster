# PageMaster

PageMaster makes PDF documents from plain text: papers, books, teaching material and presentations. You write the text in Markdown, and the program `pgm` numbers the headings, equations, figures and tables, resolves the cross-references and lays out the pages. The look of the document is separate from the text, in a few YAML files. The pages are laid out by the program Typst, which `pgm` runs for you.

This text, for example, gives a numbered heading, a numbered equation and a cross-reference to it:

<!-- snippet: markdown -->
```md
# Introduction {#sec:intro}

Force, mass and acceleration are related by **Newton's second law**:

$$ F = m a $$ {#eq:newton}

From equation {@eq:newton} it follows that $a = F/m$.
```

## Reading order

| File | What you find there |
|---|---|
| [Getting started](01-getting-started.md) | install, the first article, book and presentation, how to show the slides |
| [Project structure](02-project-structure.md) | the files of a project, several content files, your own templates |
| [Source syntax](03-source-syntax.md) | how to write the text and the slides, all directives |
| [Math](04-math.md) | how to write formulas, the most used commands |
| [Configuration](05-configuration.md) | page, headers and footers, styles, spacing, numbering |
| [Fonts and language](06-fonts-and-language.md) | fonts, Bulgarian letter forms, labels, quotes |
| [Command line](07-cli.md) | all commands, flags and exit codes |

Start with the first two files. Use the others as a reference.

Three complete documents, an article, a book and a presentation, are in the directory [examples](../../../examples/) of the PageMaster repository.
