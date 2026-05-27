package config

import (
	"github.com/UnnoTed/fileb0x/compression"
	"github.com/UnnoTed/fileb0x/custom"
	"github.com/UnnoTed/fileb0x/updater"
)

// Config holds the json/yaml/toml data
type Config struct {
	Dest     string
	NoPrefix bool

	Pkg         string
	Fmt         bool // gofmt
	Compression *compression.Options
	Tags        string

	Output string

	Custom []custom.Custom

	Spread     bool
	Unexported bool
	Clean      bool
	Debug      bool
	Updater    updater.Config
	Lcf        bool
}

// Defaults set the default value for some variables
func (cfg *Config) Defaults() error {
	_ = "STUB: not implemented"
	// default destination
	return nil
}

// insert "/" at end of dest when it's not found

// default file name

// inserts .go at the end of file name

// inserts an A before the output file's name so it can
// run init() before b0xfile's

// default package
