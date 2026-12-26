package layers_test

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/kk-forge-engineering/go-lint/v6/features/layers"
)

func TestAnalyzerReportsEachProblemOfTheFixture(t *testing.T) {
	// The test runs the analyzer under the name buildtag, so that analysistest checks `// want`
	// in files that the host build leaves out. analysistest checks those files only for a few
	// analyzer names, and the layers analyzer reports in them.
	analyzer := *layers.New(layers.Options{}).Analyzer()
	analyzer.Name = "buildtag"
	for _, module := range []string{"app", "repo/apps/api", "repo/apps/web", "repo/packages/logger", "standalone/packages/lib"} {
		t.Run(module, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData()+"/"+module, &analyzer, "./...")
		})
	}
}

func TestImportsKeyChangesWithTheModulesOfTheRepository(t *testing.T) {
	useCases := layers.New(layers.Options{})
	withAPI, err := useCases.ImportsKey(analysistest.TestData() + "/repo/apps/web")
	if err != nil {
		t.Fatal(err)
	}
	repo := t.TempDir()
	if err := os.CopyFS(repo, os.DirFS(analysistest.TestData()+"/repo")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(repo, "apps", "api")); err != nil {
		t.Fatal(err)
	}
	withoutAPI, err := useCases.ImportsKey(filepath.Join(repo, "apps", "web"))
	if err != nil {
		t.Fatal(err)
	}
	if withAPI == withoutAPI {
		t.Errorf("ImportsKey gave %s with and without the api app", withAPI)
	}
}

func TestImportsKeyIgnoresDeviceInPlaceOfSiblingModule(t *testing.T) {
	repo := t.TempDir()
	if err := os.CopyFS(repo, os.DirFS(analysistest.TestData()+"/repo")); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(repo, "apps", "device")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(os.DevNull, filepath.Join(dir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	useCases := layers.New(layers.Options{})
	want, err := useCases.ImportsKey(analysistest.TestData() + "/repo/apps/web")
	if err != nil {
		t.Fatal(err)
	}
	got, err := useCases.ImportsKey(filepath.Join(repo, "apps", "web"))
	if err != nil || got != want {
		t.Errorf("ImportsKey = %q, %v, want %q", got, err, want)
	}
}

func TestImportsKeyRejectsNonregularGoModInsideParentModule(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/parent\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(root, "child")
	if err := os.MkdirAll(filepath.Join(child, "go.mod"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := layers.New(layers.Options{}).ImportsKey(child); err == nil {
		t.Fatal("ImportsKey ignored a directory named go.mod")
	}
}
