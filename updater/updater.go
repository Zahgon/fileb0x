package updater

import (
	"io"

	"github.com/UnnoTed/fileb0x/file"
	termui "github.com/gizak/termui/v3"
	"github.com/gizak/termui/v3/widgets"
)

// Auth holds authentication for the http basic auth
type Auth struct {
	Username string
	Password string
}

// ResponseInit holds a list of hashes from the server
// to be sent to the client so it can check if there
// is a new file or a changed file
type ResponseInit struct {
	Success bool
	Hashes  map[string]string
}

// ProgressReader implements a io.Reader with a Read
// function that lets a callback report how much
// of the file was read
type ProgressReader struct {
	io.Reader
	Reporter func(r int64)
}

func (pr *ProgressReader) Read(p []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// Updater sends files that should be update to the b0x server
type Updater struct {
	Server string
	Auth   Auth
	ui     []termui.Drawable

	RemoteHashes map[string]string
	LocalHashes  map[string]string
	ToUpdate     []string
	Workers      int
}

// Init gets the list of file hash from the server
func (up *Updater) Init() error {
	_ = "STUB: not implemented"

	// Get gets the list of file hash from the server
	return nil
}

func (up *Updater) Get() error { _ = "STUB: not implemented"; return nil }

// copy hash list

// Updatable checks if there is any file that should be updaTed
func (up *Updater) Updatable(files map[string]*file.File) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// EqualHash checks if a local file hash equals a remote file hash
// it returns false when a remote file hash isn't found (new files)
func (up *Updater) EqualHash(name string) bool { _ = "STUB: not implemented"; return false }

// EqualHashes builds the list of local hashes before
// checking if there is any that should be updated
func (up *Updater) EqualHashes(files map[string]*file.File) bool {
	_ = "STUB: not implemented"
	return false
}

// removes the []byte("") from the string
// when the data isn't in the Bytes variable

// check if there is any file to update

type job struct {
	current int
	files   *file.File
	total   int
}

// UpdateFiles sends all files that should be updated to the server
// the limit is 3 concurrent files at once
func (up *Updater) UpdateFiles(files map[string]*file.File) error {
	_ = "STUB: not implemented"
	return nil
}

// everything's height

// info text

// listen to events

// stops rendering when total is reached

// creates a progress bar

func (up *Updater) worker(jobs <-chan *job, done chan<- bool, g *widgets.Gauge) {
	_ = "STUB: not implemented"
	return
}

// updates progress bar's percentage

// copy the file into the form

// create a post request with basic auth
// and the file included in a form

// sends the request
