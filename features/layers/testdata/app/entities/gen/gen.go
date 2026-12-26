// The check puts its report on this file, not on the generated aa_gen.go that sorts first.
// golangci-lint drops reports on generated files, so the report stays visible here.
package gen // want `only features/load_testing imports entities/gen: move it into features/load_testing, since an entity is what two or more of them share`
