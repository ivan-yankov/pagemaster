"""Report whether a font has a Cyrillic BGR language system with a locl feature.

Usage: python3 -I locl_check.py FONTFILE...
Prints: file | family | has cyrl | BGR langsys | locl under BGR | glyph substitutions
"""
import sys
from fontTools.ttLib import TTFont, TTCollection

def fonts_in(path):
    if path.lower().endswith((".ttc", ".otc")):
        return list(TTCollection(path).fonts)
    return [TTFont(path, lazy=True)]

def check(font):
    fam = font["name"].getDebugName(1)
    if "GSUB" not in font:
        return fam, False, False, False, 0
    g = font["GSUB"].table
    if not g.ScriptList:
        return fam, False, False, False, 0
    scripts = {s.ScriptTag: s.Script for s in g.ScriptList.ScriptRecord}
    if "cyrl" not in scripts:
        return fam, False, False, False, 0
    bgr = None
    for ls in scripts["cyrl"].LangSysRecord:
        if ls.LangSysTag.strip() == "BGR":
            bgr = ls.LangSys
    if bgr is None:
        return fam, True, False, False, 0
    feats = g.FeatureList.FeatureRecord
    locl_lookups = []
    for fi in bgr.FeatureIndex:
        if feats[fi].FeatureTag == "locl":
            locl_lookups += feats[fi].Feature.LookupListIndex
    n = 0
    for li in locl_lookups:
        lk = g.LookupList.Lookup[li]
        for st in lk.SubTable:
            if hasattr(st, "ExtSubTable"):
                st = st.ExtSubTable
            if hasattr(st, "mapping"):
                n += len(st.mapping)
    return fam, True, True, bool(locl_lookups), n

for p in sys.argv[1:]:
    try:
        for f in fonts_in(p):
            fam, cy, bgr, locl, n = check(f)
            print(f"{p} | {fam} | cyrl={cy} | BGR={bgr} | locl={locl} | single-subst={n}")
    except Exception as e:
        print(f"{p} | ERROR {e}")
