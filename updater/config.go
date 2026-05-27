package updater

type Config struct {
	IsUpdating bool
	Username   string
	Password   string
	Enabled    bool
	Workers    int
	Empty      bool
	Port       int
}

func (u Config) CheckInfo() error { _ = "STUB: not implemented"; return nil }

// check for empty username and password
