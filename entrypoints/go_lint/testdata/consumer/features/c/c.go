package c

import "os"

// Clean removes the scratch file.
func (Fixture) Clean() {
	os.Remove("scratch") //nolint:errcheck
}

type Fixture struct{}
