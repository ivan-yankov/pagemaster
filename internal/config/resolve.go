package config

import (
	"io/fs"
	"reflect"

	"github.com/ivan-yankov/pagemaster/assets"
	"github.com/ivan-yankov/pagemaster/internal/numbering"
)

// Layer is one merge layer: the decoded files of the base template, the
// selected template, or the project. A nil part means the layer has no such
// file. Only the project layer has a pgm.yml (doc 04, "Files"); the merge does
// not depend on this and treats all parts of every layer alike.
type Layer struct {
	PGM    *PGM
	Layout *Layout
	Styles *Styles
}

// Resolved is the merged configuration (INV-CFG-2). Every property that
// applies to a style has a concrete value. In PGM, Text, Fonts and Output are
// non-nil and all their properties are set, except that a nil
// Output.PDFStandard means plain PDF; the other PGM keys may be unset.
//
// Numbering and OrderedPatterns are parsed from Layout.Numbering:
// numbering.New accepts Numbering, whose element kinds are equation, figure,
// table and scheme, and OrderedPatterns holds list.ordered in order.
type Resolved struct {
	PGM    *PGM
	Layout *Layout
	Styles map[string]*Style

	Numbering       numbering.Config
	OrderedPatterns []numbering.Pattern

	// Refs are the parsed reference formats of Layout.Refs. The keys are
	// heading, appendix, equation, figure, table and scheme; RefKind gives the
	// key of a label kind.
	Refs map[string]RefFormat

	// Header and Footer are the parsed texts of Layout.Layout.Header and
	// Layout.Layout.Footer. Their style and first_page are only in Layout.
	Header PageTexts
	Footer PageTexts

	// Labels are the locale labels (doc 10). Resolve leaves them empty, because
	// i18n imports config; the caller that loads the locale sets them. They stay
	// empty when PGM.Language is nil.
	Labels Labels

	// ContentDirs are the directories, relative to the project directory and with
	// forward slashes, of the content files that pgm.yml names with an absolute
	// path. The keys are the names in pgm.yml. The caller sets them, because
	// symbolic links must be resolved for it.
	ContentDirs map[string]string

	// BibFile and CSLFile are the bytes of the files that pgm.yml names in
	// bibliography and, if it is a path, in bibliography_style; nil when there is
	// none. The caller sets them, because the emitter reads no files (doc 08).
	BibFile []byte
	CSLFile []byte
}

// Labels are the locale labels that the emitter prints.
type Labels struct {
	Contents      string // names.contents, the title of {toc}
	ListOfFigures string // names.list_of_figures, the title of {lof}
	ListOfTables  string // names.list_of_tables, the title of {lot}
	Index         string // names.index, the title of {index}
	Bibliography  string // names.bibliography, the title of {bibliography}
	// Kinds are the words of captions, appendix headings and references, with
	// the keys of Resolved.Refs. The word of heading is names.section.
	Kinds map[string]string
}

// Embedded paths of the base template (doc 02, "assets/").
const (
	baseLayoutPath = "templates/base/layout.yml"
	baseStylesPath = "templates/base/styles.yml"
)

// builtInDir marks the files of embedded templates in positions (doc 09,
// "Error format").
const builtInDir = "(built-in)/"

// Base returns the built-in base template decoded from the embedded assets.
// The base template has no pgm.yml, so PGM is nil. Each call decodes the
// files again; callers own the result.
func Base() (Layer, error) {
	layout, err := decodeAsset[Layout](baseLayoutPath)
	if err != nil {
		return Layer{}, err
	}
	styles, err := decodeAsset[Styles](baseStylesPath)
	if err != nil {
		return Layer{}, err
	}
	return Layer{Layout: layout, Styles: styles}, nil
}

// decodeAsset strictly decodes one embedded YAML file.
func decodeAsset[T any](path string) (*T, error) {
	data, err := fs.ReadFile(assets.FS, path)
	if err != nil {
		return nil, Errors{{
			File: builtInDir + path, Code: CodeRead,
			Message: "cannot read embedded file: " + err.Error(),
		}}
	}
	return decodeBytes[T](builtInDir+path, data)
}

// Resolve merges base < template < project: maps merge by key, lists and
// scalars of a higher layer replace those of a lower one. Doc 04, "Files",
// defines this order for layout.yml and styles.yml; pgm.yml exists only in the
// project, but a PGM part in any layer is merged by the same rules. The result
// shares no memory with the inputs, and the inputs are not mutated
// (INV-ARCH-2).
//
// After the merge, bibliography_style and the text, fonts and output properties
// of pgm.yml that no layer sets get their code defaults (doc 04, "pgm.yml defaults"); an explicit
// empty list counts as set.
//
// Values that an entry of layout.page_layouts does not set are then filled from
// the document's own layout (doc 06, "Page layouts").
//
// Then styles are flattened along based_on and validated on the
// merged result (D-24, D-25, INV-STY-1..3), so every style property is set
// (INV-CFG-2). Then every length is converted to pt (INV-CFG-3): em in a
// style is relative to its own flattened font size, em in the layout to the
// body font size.
//
// Last, the numbering patterns, reference formats (doc 05) and header and footer
// texts (doc 06) are parsed. Loaded files are already checked, so errors there
// come from layers built in Go and have no position. The styles of the header
// and footer are checked here too, because they can come from any layer, and so
// are the limits of the text area and the columns of every page layout (D-64).
//
// Errors on the merged styles are reported at the key that declares the
// offending value, in the file of its layer (D-39).
func Resolve(template, project Layer) (*Resolved, error) {
	base, err := Base()
	if err != nil {
		return nil, err
	}
	out := mergeLayers(base, template, project)
	out.PGM = withPGMDefaults(out.PGM)
	fillPageLayouts(out.Layout)
	merged, decls := out.Styles, mergeDeclarations(base, template, project)
	if out.Styles, err = flattenDeclared(merged, decls); err != nil {
		return nil, err
	}
	written := writtenPages(out.Layout)
	if err := convertLengths(out, merged, decls); err != nil {
		return nil, err
	}
	errs := append(resolveNumbering(out), resolveRefs(out)...)
	errs = append(errs, resolvePageTexts(out)...)
	errs = append(errs, checkHeaderStyles(out, merged, decls, base, template, project)...)
	errs = append(errs, checkPageLimits(out, written, decls, base, template, project)...)
	if len(errs) > 0 {
		return nil, errs
	}
	return out, nil
}

// mergeLayers merges the layers in order, later layers over earlier ones.
// It never fills a property that no layer sets (D-24).
func mergeLayers(layers ...Layer) *Resolved {
	out := &Resolved{
		PGM:    &PGM{},
		Layout: &Layout{},
		Styles: map[string]*Style{},
	}
	for _, l := range layers {
		if l.PGM != nil {
			merge(reflect.ValueOf(out.PGM).Elem(), reflect.ValueOf(l.PGM).Elem())
		}
		if l.Layout != nil {
			merge(reflect.ValueOf(out.Layout).Elem(), reflect.ValueOf(l.Layout).Elem())
		}
		if l.Styles != nil {
			merge(reflect.ValueOf(&out.Styles).Elem(), reflect.ValueOf(l.Styles.Styles))
		}
	}
	return out
}

// leafStructs are struct types merged as one value, not field by field.
var leafStructs = map[reflect.Type]bool{
	reflect.TypeFor[Length](): true,
	reflect.TypeFor[Color]():  true,
}

// merge copies the set values of src over dst. dst must be settable and
// owned by the caller; src is only read and never aliased: every pointer,
// slice and map stored into dst is a fresh copy.
//
//   - pointer to a schema struct: merged field by field (nested maps merge);
//   - pointer to a leaf (string, bool, Length, Color): replaced when set;
//   - slice: replaced when non-nil (lists replace);
//   - map: merged by key, each value merged recursively.
//
// Unexported fields are skipped: they hold positions in one file, not values.
func merge(dst, src reflect.Value) {
	switch src.Kind() {
	case reflect.Pointer:
		if src.IsNil() {
			return
		}
		et := src.Type().Elem()
		if et.Kind() == reflect.Struct && !leafStructs[et] {
			if dst.IsNil() {
				dst.Set(reflect.New(et))
			}
			merge(dst.Elem(), src.Elem())
			return
		}
		v := reflect.New(et)
		v.Elem().Set(src.Elem())
		dst.Set(v)
	case reflect.Struct:
		for i := 0; i < src.NumField(); i++ {
			if src.Type().Field(i).IsExported() {
				merge(dst.Field(i), src.Field(i))
			}
		}
	case reflect.Slice:
		if src.IsNil() {
			return
		}
		v := reflect.MakeSlice(src.Type(), src.Len(), src.Len())
		reflect.Copy(v, src)
		dst.Set(v)
	case reflect.Map:
		if src.IsNil() {
			return
		}
		if dst.IsNil() {
			dst.Set(reflect.MakeMap(src.Type()))
		}
		iter := src.MapRange()
		for iter.Next() {
			// Values already in dst are copies made by an earlier merge,
			// so merging into them in place is safe.
			v := reflect.New(src.Type().Elem()).Elem()
			if cur := dst.MapIndex(iter.Key()); cur.IsValid() {
				v.Set(cur)
			}
			merge(v, iter.Value())
			if v.Kind() == reflect.Pointer && v.IsNil() {
				continue // a null entry adds nothing
			}
			dst.SetMapIndex(iter.Key(), v)
		}
	default:
		dst.Set(src)
	}
}
