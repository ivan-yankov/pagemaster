#!/usr/bin/env python3
"""tags.py <work directory>: the structure elements of the PDFs of places.py, before and after the method,
and how often they have /ActualText."""
import sys, warnings
warnings.filterwarnings("ignore")
import pikepdf

work = sys.argv[1]
for name in "before", "after":
    pdf = pikepdf.open(f"{work}/{name}.pdf")
    tags, actual = {}, 0
    for o in pdf.objects:
        if isinstance(o, pikepdf.Dictionary) and o.get("/Type") == "/StructElem":
            tags[str(o.S)] = tags.get(str(o.S), 0) + 1
            actual += "/ActualText" in o
        if isinstance(o, pikepdf.Stream) and o.get("/Type") != "/XObject":
            try: actual += o.read_bytes().count(b"/ActualText")
            except Exception: pass
    print(f"{name:7} ActualText {actual}  tags {dict(sorted(tags.items()))}")
