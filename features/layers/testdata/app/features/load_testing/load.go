package load_testing

import (
	"os"

	_ "example.com/app/entities/gen"
)

func Load() string { // want `Load is a free function on the surface of features/load_testing`
	return os.Getenv("X") // want `os\.Getenv reads the environment`
}
