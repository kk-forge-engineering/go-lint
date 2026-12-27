package b

import "os"

// Clean removes the scratch file.
func (Fixture) Clean() {
	os.Remove("scratch")
}

type Fixture struct{}
