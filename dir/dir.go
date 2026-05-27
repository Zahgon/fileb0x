package dir

// Dir holds directory information to insert into templates
type Dir struct {
	List      [][]string
	Blacklist []string
}

// Exists checks if a directory exists or not
func (d *Dir) Exists(newDir string) bool { _ = "STUB: not implemented"; return false }

// Parse a directory to build a list of directories to be made at b0x.go
func (d *Dir) Parse(newDir string) []string { _ = "STUB: not implemented"; return nil }

// Insert a new folder to the list
func (d *Dir) Insert(newDir string) { _ = "STUB: not implemented"; return }

// Clean dupes
func (d *Dir) Clean() []string { _ = "STUB: not implemented"; return nil }
