// Package metadata reads repository metadata.
package metadata

import (
	"fmt"
	"io/fs"
)

// ReadFile checks for a regular file before reading.
func ReadFile(root fs.FS, name string) ([]byte, error) {
	info, err := fs.Stat(root, name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", name)
	}
	return fs.ReadFile(root, name)
}
