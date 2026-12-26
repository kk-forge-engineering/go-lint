// Package testkit identifies test kits by their package paths.
package testkit

import "path"

// IsDir reports whether dir is the <name>_testing child of <name>.
func IsDir(dir string) bool {
	return path.Base(dir) == path.Base(path.Dir(dir))+"_testing"
}
