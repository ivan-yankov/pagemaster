// Spike 031: the lost line and the failed PDF export with the real library, in an ordinary document.
#import sys.inputs.at("lib"): *
#show: pm-setup
#pm-p("body")[#range(int(sys.inputs.n)).map(i => [l#i]).join(linebreak()) #linebreak() MARKER#pm-note(1, range(int(sys.inputs.k)).map(i => [n#i]).join(linebreak())) #linebreak() last line]
#v(6pt, weak: true)
#pm-p("body")[Next.]
