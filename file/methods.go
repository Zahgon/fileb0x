//go:build !windows
// +build !windows

package file

// GetRemap returns a map's params with
// info required to load files directly
// from the hard drive when using prefix
// and base while debug mode is activaTed
func (f *File) GetRemap() string { _ = "STUB: not implemented"; return "" }
