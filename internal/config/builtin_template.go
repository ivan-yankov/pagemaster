package config

// BuiltinTemplate returns the layout.yml and styles.yml of the selectable
// built-in template name (doc 11, "Templates"). A template has no pgm.yml, so
// PGM is nil. Each call decodes the files again; callers own the result. A
// non-nil error is always Errors.
func BuiltinTemplate(name string) (Layer, error) {
	dir := "templates/" + name + "/"
	layout, err := decodeAsset[Layout](dir + "layout.yml")
	if err != nil {
		return Layer{}, err
	}
	styles, err := decodeAsset[Styles](dir + "styles.yml")
	if err != nil {
		return Layer{}, err
	}
	return Layer{Layout: layout, Styles: styles}, nil
}
