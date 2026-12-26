package log

import (
	_ "example.com/repo/api/features/logger/local" // want `an import into another app's source is forbidden`
	_ "example.com/repo/api/features/logger/shared"
	_ "example.com/repo/web/shared"
)
