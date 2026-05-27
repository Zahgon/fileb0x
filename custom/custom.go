package custom

import (
	"github.com/UnnoTed/fileb0x/compression"
	"github.com/UnnoTed/fileb0x/dir"
	"github.com/UnnoTed/fileb0x/file"
	"github.com/UnnoTed/fileb0x/updater"
)

const hextable = "0123456789abcdef"

// SharedConfig holds needed data from config package
// without causing import cycle
type SharedConfig struct {
	Output      string
	Compression *compression.Gzip
	Updater     updater.Config
}

// Custom is a set of files with dedicaTed customization
type Custom struct {
	Files  []string
	Base   string
	Prefix string
	Tags   string

	Exclude []string
	Replace []Replacer
}

var (
	xx    = []byte(`\x`)
	start = []byte(`[]byte("`)
)

const lowerhex = "0123456789abcdef"

// Parse the files transforming them into a byte string and inserting the file
// into a map of files
func (c *Custom) Parse(files *map[string]*file.File, dirs **dir.Dir, config *SharedConfig) error {
	_ = "STUB: not implemented"
	return nil
}

// get files from glob

// insert files from glob into the new list

// copy new list

// 0 files in the list

// loop through files from glob

// gives error when file doesn't exist

// only files will be processed

// check for excluded files

// get file's content

// loop through replace list

// check if path matches the pattern from property: file

// compress the content

// insert dir to dirlist so it can be created on b0x's init()

// insert file into file list

// unlike filepath.walk, godirwalk will only walk dirs
