package config

// File holds config file info
type File struct {
	FilePath string
	Data     []byte
	Mode     string // "json" || "yaml" || "yml" || "toml"
}

// FromArg gets the json/yaml/toml file from args
func (f *File) FromArg(read bool) error {
	_ = "STUB: not implemented"
	// (length - 1)
	return nil
}

// get extension

// remove dot

// when json/yaml/toml file isn't found on last arg
// it searches for a ".json", ".yaml", ".yml" or ".toml" string in all args

// loop through args

// get extension

// check for valid extensions

// remove dot

// check if extension is json, yaml or toml
// then get it's absolute path

// so we can test without reading a file

// Parse gets the config file's content from File.Data
func (f *File) Parse() (*Config, error) {
	_ = "STUB: not implemented"
	// remove comments
	return nil, nil
}

// Load the json/yaml file that was specified from args
// and transform it into a config struct
func (f *File) Load() (*Config, error) { _ = "STUB: not implemented"; return nil, nil }

// read file

// parse file

// RemoveJSONComments from the file
func (f *File) RemoveJSONComments() { _ = "STUB: not implemented"; return }

// remove inline comments
