package config

import "reflect"

// defaultOutputFile is the default of output.file when no layer sets name.
const defaultOutputFile = "document.pdf"

// defaultBibliographyStyle is the same for every language (D-57).
const defaultBibliographyStyle = "iso-690-numeric"

// pgmDefaults returns the code defaults of pgm.yml: the table "pgm.yml
// defaults" of doc 04, entry by entry (D-38). Only BibliographyStyle, Text, Fonts
// and Output are set; the other keys have no default (INV-CFG-2). name is the name after
// the layer merge, nil when no layer sets it. Each call returns a fresh value
// that the caller owns.
func pgmDefaults(name *string) *PGM {
	var (
		hyphenation    = false
		smartQuotes    = false
		edgeProbeExtra = ""
		ignoreSystem   = false
		outputFile     = defaultOutputFile
		bibStyle       = defaultBibliographyStyle
	)
	if name != nil {
		outputFile = *name + ".pdf"
	}
	return &PGM{
		BibliographyStyle: &bibStyle,
		Text: &Text{
			Hyphenation:    &hyphenation,
			SmartQuotes:    &smartQuotes,
			EdgeProbeExtra: &edgeProbeExtra,
		},
		Fonts: &Fonts{
			Paths:        []string{"fonts"},
			IgnoreSystem: &ignoreSystem,
		},
		Output: &Output{
			File:        &outputFile,
			PDFStandard: nil, // the default is "none": plain PDF (R-OUT-2)
		},
	}
}

// withPGMDefaults returns the merged pgm.yml laid over the code defaults, so
// only properties that no layer sets get a default. It runs after the layer
// merge because the default of output.file needs the merged name.
func withPGMDefaults(merged *PGM) *PGM {
	out := pgmDefaults(merged.Name)
	merge(reflect.ValueOf(out).Elem(), reflect.ValueOf(merged).Elem())
	return out
}
