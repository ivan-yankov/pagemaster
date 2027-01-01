# Third-party fonts

`pgm` is under the MIT licence, see `LICENSE`. The fonts below are not part of that licence: each family keeps its own.

Four families are embedded in the `pgm` binary. `pgm init` copies them, with their licence files, into `fonts/` of every new project. The other families are only in the PageMaster repository.

| Family | Directory | Licence | Embedded and installed by `pgm init` | Licence file |
|---|---|---|---|---|
| Noto Serif | `NotoSerif` | OFL-1.1 | yes | `assets/fonts/NotoSerif/OFL.txt` |
| DejaVu Sans Mono | `DejaVuSansMono` | Bitstream Vera and Arev licences; DejaVu changes are public domain | yes | `assets/fonts/DejaVuSansMono/LICENSE` |
| Noto Sans | `NotoSans` | OFL-1.1 | yes | `assets/fonts/NotoSans/OFL.txt` |
| Noto Sans Mono | `NotoSansMono` | OFL-1.1 | yes | `assets/fonts/NotoSansMono/OFL.txt` |
| JetBrains Mono | `JetBrainsMono` | OFL-1.1 | no | `assets/fonts/JetBrainsMono/OFL.txt` |
| Liberation Serif | `LiberationSerif` | OFL-1.1 | no | `assets/fonts/LiberationSerif/LICENSE` |
| Liberation Sans | `LiberationSans` | OFL-1.1 | no | `assets/fonts/LiberationSans/LICENSE` |
| Liberation Mono | `LiberationMono` | OFL-1.1 | no | `assets/fonts/LiberationMono/LICENSE` |

The paths are those of the repository. A release archive has the licence files of the embedded families in `licenses/<Directory>/`, for example `licenses/NotoSerif/`.

The source and version of every font file are in `assets/fonts/README.md` of the repository.
