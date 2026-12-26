// Package metadata reads repository metadata without opening devices or named pipes.
package metadata

import (
	"fmt"
	"io/fs"
)

// ReadFile follows links only to regular files.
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
