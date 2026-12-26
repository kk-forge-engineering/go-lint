package shared_test

import (
	_ "testing"

	_ "example.com/repo/api/shared" // want `an import into another app's source is forbidden`
)
