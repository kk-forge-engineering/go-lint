package coverage_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/kk-forge-engineering/go-lint/v6/features/coverage"
)

func TestMeasuredExcludesOnlyTheParentsTestKit(t *testing.T) {
	packages := []string{"example.com/app/load_testing", "example.com/app/load/load_testing"}
	got := coverage.New(coverage.Options{}).Measured(packages)
	if !slices.Equal(got, packages[:1]) {
		t.Errorf("Measured = %v, want only %s", got, packages[0])
	}
}

func TestTotalRoundsLikeGoCover(t *testing.T) {
	profile := "mode: set\na.go:1.1,2.1 321 1\na.go:3.1,4.1 79 0\n"
	got, err := coverage.New(coverage.Options{}).Total(strings.NewReader(profile))
	if err != nil {
		t.Fatal(err)
	}
	if got != 80.2 {
		t.Errorf("Total = %v, want 80.2", got)
	}
}
