package layers

import (
	"go/ast"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/mod/modfile"
	"golang.org/x/tools/go/analysis"

	"github.com/kk-forge-engineering/go-lint/v6/shared/metadata"
)

// unitKind tells an app from a package by the folder that holds its Go module, as architecture/core.md lays out a
// monorepo: apps/<name>/ and packages/<name>/, under a root that holds the go.work joining them.
type unitKind string

const (
	appUnit     unitKind = "apps"
	packageUnit unitKind = "packages"
)

// unit is the app or package of a monorepo that a Go module is.
type unit struct {
	kind unitKind
	root string
}

// repositoryOf returns the workspace root for modules under apps/<name> or packages/<name>.
func repositoryOf(root string) string {
	kind := unitKind(filepath.Base(filepath.Dir(root)))
	if kind != appUnit && kind != packageUnit {
		return ""
	}
	repo := filepath.Dir(filepath.Dir(root))
	if _, err := os.Stat(filepath.Join(repo, "go.work")); err != nil {
		return ""
	}
	return repo
}

// repositoryModules caches, for each repository folder, each Go module under its apps/ and packages/ by
// the module's path.
var repositoryModules sync.Map

// modulesOf returns each Go module under a repository's apps/ and packages/, by the path its go.mod
// declares. A folder without a readable go.mod is no Go module and is left out.
func modulesOf(repo string) map[string]unit {
	if found, isFound := repositoryModules.Load(repo); isFound {
		return found.(map[string]unit)
	}
	units := map[string]unit{}
	for _, kind := range []unitKind{appUnit, packageUnit} {
		entries, _ := os.ReadDir(filepath.Join(repo, string(kind)))
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			dir := filepath.Join(repo, string(kind), entry.Name())
			data, err := metadata.ReadFile(os.DirFS(dir), "go.mod")
			if err == nil {
				units[modfile.ModulePath(data)] = unit{kind: kind, root: dir}
			}
		}
	}
	repositoryModules.Store(repo, units)
	return units
}

// owner checks for Go files only where module paths overlap. A shorter path can
// supply a package missing from the module with the longer path.
func (m goModule) owner(importPath string) string {
	owner := ""
	for prefix := importPath; ; {
		if _, exists := m.units[prefix]; exists {
			if owner != "" && m.units[owner].hasPackage(strings.TrimPrefix(importPath, owner)) {
				return owner
			}
			owner = prefix
		}
		slash := strings.LastIndexByte(prefix, '/')
		if slash < 0 {
			return owner
		}
		prefix = prefix[:slash]
	}
}

func (u unit) hasPackage(dir string) bool {
	root := u.root
	for part := range strings.SplitSeq(dir, "/") {
		if part == "" {
			continue
		}
		root = filepath.Join(root, part)
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			return false
		}
	}
	files, _ := os.ReadDir(root)
	return slices.ContainsFunc(files, isGoFile)
}

func isGoFile(file os.DirEntry) bool {
	return !file.IsDir() && !isIgnoredName(file.Name()) && strings.HasSuffix(file.Name(), ".go")
}

// checkAppImports reports each import of another app's module. Another app's source is forbidden: code two apps use
// moves into a package, and a package imports no app.
func checkAppImports(pass *analysis.Pass, module goModule, file *ast.File) {
	if module.units == nil {
		return
	}
	for _, spec := range file.Imports {
		importPath, _ := strconv.Unquote(spec.Path.Value)
		owner := module.owner(importPath)
		switch {
		case owner == module.path || module.units[owner].kind != appUnit:
		case module.units[module.path].kind == packageUnit:
			pass.Reportf(spec.Pos(), "a package imports no app (%s)", importPath)
		default:
			pass.Reportf(spec.Pos(), "an import into another app's source is forbidden (%s): "+
				"move the code both apps use into a package", importPath)
		}
	}
}

// checkPackageEnvironment reports each read of the environment in a package's infra. Each app's composition root
// passes the package its config, so the package runs in every app that uses it.
func checkPackageEnvironment(pass *analysis.Pass, file *ast.File) {
	ast.Inspect(file, func(node ast.Node) bool {
		ident, isIdent := node.(*ast.Ident)
		if !isIdent {
			return true
		}
		object := packageLevel(pass.TypesInfo.Uses[ident])
		if object == nil {
			return true
		}
		path, name := object.Pkg().Path(), object.Name()
		if path == "os" && environmentNames[path][name] != "" {
			pass.Reportf(ident.Pos(), "%s.%s reads the environment, which a package's infra does not read: "+
				"take the value as a parameter from each app's composition root", path, name)
		}
		return true
	})
}

// repositoryKey includes packages under longer module paths. Moving one to the shorter
// module changes its owner even when its import path and contents stay the same.
func repositoryKey(units map[string]unit) string {
	var text strings.Builder
	for _, modulePath := range slices.Sorted(maps.Keys(units)) {
		u := units[modulePath]
		text.WriteString("module " + string(u.kind) + " " + modulePath + "\n")
		for parent := range units {
			if strings.HasPrefix(modulePath, parent+"/") {
				writePackages(&text, u.root, modulePath)
				break
			}
		}
	}
	return text.String()
}

func writePackages(text *strings.Builder, dir, importPath string) {
	entries, _ := os.ReadDir(dir)
	if slices.ContainsFunc(entries, isGoFile) {
		text.WriteString("package " + importPath + "\n")
	}
	for _, entry := range entries {
		child := filepath.Join(dir, entry.Name())
		if entry.IsDir() && !isSkippedDir(child, entry.Name()) {
			writePackages(text, child, importPath+"/"+entry.Name())
		}
	}
}
