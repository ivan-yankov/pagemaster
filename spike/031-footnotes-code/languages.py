"""Writes the language names that this Typst binary accepts: python3 languages.py <typst binary>.

Typst finds a syntax with find_syntax_by_token of syntect: a file extension or a name, in any case.
The syntax set is in the binary as a count, then for each syntax: name, extensions, scope, optional
first-line pattern, hidden flag, variables and packed contexts; strings and lists have a length of 8 bytes before
them. Any other layout fails here, so a new version cannot give a wrong list unnoticed.
Output, tab-separated: the name in lower case, "shown" or "hidden", the syntax it belongs to."""
import struct, sys

data = open(sys.argv[1], "rb").read()
first = struct.pack("<Q", 10) + b"Plain Text" + struct.pack("<Q", 1)
assert data.count(first) == 1, "the syntax set was not found exactly once"
pos = data.index(first) - 8

def number():
    global pos
    pos += 8
    return struct.unpack_from("<Q", data, pos - 8)[0]

def raw(limit):
    global pos
    n = number()
    assert n <= limit, "unexpected length"
    pos += n
    return data[pos - n:pos]

def flag():
    global pos
    pos += 1
    assert data[pos - 1] in (0, 1), "unexpected flag"
    return data[pos - 1] == 1

names = {}
count = number()
assert 100 < count < 1000
for _ in range(count):
    name = raw(100).decode()
    extensions = [raw(100).decode() for _ in range(number())]
    raw(200)  # scope
    if flag():
        raw(5000)  # first-line pattern
    hidden = flag()
    for _ in range(2 * number()):  # variables: name and value
        raw(100_000)
    assert raw(10_000_000)[:1] == b"\x78", "contexts are not packed"
    for token in extensions + [name]:
        token = token.lower()
        # A name of a shown syntax wins over the same name of a hidden one.
        if token not in names or (names[token][0] == "hidden" and not hidden):
            names[token] = ("hidden" if hidden else "shown", name)
for token in ("typ", "typst", "typc", "typm"):  # handled by Typst itself
    names[token] = ("shown", "Typst")
for token in sorted(names):
    print(token, *names[token], sep="\t")
print(count, "syntaxes", file=sys.stderr)
