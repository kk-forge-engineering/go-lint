# Changelog

Versions 6.0.0 and 6.0.1 have lightweight Git tags without dated GitHub Releases.

## [Unreleased]

### Fixed

- `go_lint cover` rounds coverage totals the same way as `go tool cover`.

## [6.0.1]

### Changed

- `go_lint cover` runs `go test` directly and no longer writes a SonarQube test report.

## [6.0.0]

### Added

- Added the coverage command and the documentation comment analyzer. Update the Go module and install path to v6.

[Unreleased]: https://github.com/kk-forge-engineering/go-lint/compare/v6.0.1...HEAD
[6.0.1]: https://github.com/kk-forge-engineering/go-lint/compare/v6.0.0...v6.0.1
[6.0.0]: https://github.com/kk-forge-engineering/go-lint/compare/v5.0.0...v6.0.0
