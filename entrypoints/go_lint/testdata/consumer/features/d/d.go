package d

import "os"

// Clean removes the scratch file.
func (Fixture) Clean() {
	os.Remove("scratch") //nolint // the scratch file may be gone
}

type Fixture struct{}
