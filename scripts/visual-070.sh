#!/usr/bin/env bash
# Visual check of backlog task 070: the built-in template `presentation`.
# Creates a fresh project in build/visual-070/my-slides and builds its PDF.
# Usage: scripts/visual-070.sh
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
dir=build/visual-070/my-slides
# Every file of the template is written again, so a second run starts from the same project.
bin/pgm init presentation "$dir" --title "My slides" --author "Ana Smith" --lang en --force --overwrite
bin/pgm build "$dir"
echo "open $dir/build/my-slides.pdf"
