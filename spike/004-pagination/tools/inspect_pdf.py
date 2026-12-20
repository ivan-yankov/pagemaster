"""Spike 004, S0.8: structural facts about a PDF (NOT a conformance validator).

Prints: PDF version, XMP pdfaid part/conformance, pdfuaid part,
/MarkInfo /Marked, /StructTreeRoot present and number of structure
elements by role (/S), document /Lang, /OutputIntents subtype,
/ViewerPreferences /DisplayDocTitle, XMP dc:title.

Usage: python3 -I tools/inspect_pdf.py file.pdf ...
Needs pikepdf.
"""
import re
import sys
import warnings
from collections import Counter

warnings.filterwarnings("ignore")
import pikepdf  # noqa: E402


def xmp_value(xmp, name):
    """Value of an XMP property written as element or as attribute."""
    m = re.search(r"<" + name + r">([^<]*)</" + name + ">", xmp) or re.search(name + r'="([^"]*)"', xmp)
    return m.group(1) if m else None


def roles(root):
    seen = Counter()
    stack = [root]
    visited = set()
    while stack:
        node = stack.pop()
        if isinstance(node, pikepdf.Array):
            stack.extend(node)
            continue
        if not isinstance(node, pikepdf.Dictionary):
            continue
        key = node.objgen
        if key != (0, 0):
            if key in visited:
                continue
            visited.add(key)
        if "/S" in node and node.get("/Type") != "/MCR":
            seen[str(node.S)] += 1
        if "/K" in node:
            stack.append(node.K)
    return seen


def main():
    for path in sys.argv[1:]:
        pdf = pikepdf.open(path)
        root = pdf.Root
        meta = pdf.open_metadata()
        # Read the identification schemas from the raw XMP: pikepdf does not
        # resolve the pdfuaid prefix by name.
        xmp = bytes(root.Metadata.read_bytes()).decode("utf-8", "replace") if "/Metadata" in root else ""
        part = xmp_value(xmp, "pdfaid:part")
        conf = xmp_value(xmp, "pdfaid:conformance")
        ua = xmp_value(xmp, "pdfuaid:part")
        marked = bool(root.get("/MarkInfo", {}).get("/Marked", False))
        st = root.get("/StructTreeRoot")
        lang = str(root.get("/Lang", "-"))
        oi = root.get("/OutputIntents")
        oi_s = ",".join(str(o.S) for o in oi) if oi is not None else "-"
        dtitle = root.get("/ViewerPreferences", {}).get("/DisplayDocTitle", "-")
        title = meta.get("dc:title", "-")
        print(f"{path.split('/')[-1]}: version={pdf.pdf_version} pdfaid={part or '-'}{conf or ''} "
              f"pdfuaid={ua or '-'} Marked={marked} StructTreeRoot={'yes' if st is not None else 'no'} "
              f"Lang={lang} OutputIntents={oi_s} DisplayDocTitle={dtitle} dc:title={title}")
        if st is not None:
            r = roles(st)
            print("  roles: " + " ".join(f"{k}={v}" for k, v in sorted(r.items())))


if __name__ == "__main__":
    main()
