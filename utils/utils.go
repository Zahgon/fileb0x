package utils

// FixPath converts \ and \\ to /
func FixPath(path string) string { _ = "STUB: not implemented"; return "" }

// FixName converts [/ to _](1), [  to -](2) and [, to __](3)
func FixName(path string) string { _ = "STUB: not implemented"; return "" }

// / to _
// {space} to -
// , to __

// GetCurrentDir gets the directory where the application was run
func GetCurrentDir() (string, error) { _ = "STUB: not implemented"; return "", nil }

// Exists returns true when a folder/file exists
func Exists(path string) bool { _ = "STUB: not implemented"; return false }
