package template

// Template holds b0x and file template
type Template struct {
	template string

	name      string
	Variables interface{}
}

// Set the template to be used
// "files" or "file"
func (t *Template) Set(name string) error { _ = "STUB: not implemented"; return nil }

// Exec the template and return the final data as byte array
func (t *Template) Exec() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// exec template
