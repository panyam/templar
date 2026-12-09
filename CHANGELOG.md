# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/). Releases before v0.1.3 are on the
GitHub Releases page and are not back-filled.

## [v0.1.7] - 2026-12-08

This release lets an include with `./` or `../` load from an `embed.FS`.

### Fixed

- An include with `./` or `../` in it now loads from an `embed.FS`. Before, `{{# include "./base.html" #}}` joined onto its folder as written, and `embed.FS` refuses a name with `.` or `..` elements, so the include failed with `template not found`. `FileSystemLoader` cleans the joined path before it reads the file, and the template's `Path` is the cleaned one.

## [v0.1.6] - 2026-12-08

This release fixes `extend` inside a namespaced file.

### Fixed

- An `extend` in a file loaded through `namespace` now names that namespace's templates. Before, `{{# extend "layout" "page" "body" "mine" #}}` in a file loaded as `P` looked for `layout` rather than `P:layout` and failed with `extend: source template not found: layout`. `Extension.InNamespace` applies the same rules `TransformName` applies to template calls.

## [v0.1.5] - 2026-12-06

This release only moves goutils to v0.1.17.

### Dependencies

- github.com/panyam/goutils v0.1.16 -> v0.1.17

## [v0.1.4] - 2026-11-29

This release raises the minimum Go version to 1.26 and moves templar to goutils v0.1.16. The library API is unchanged.

### Changed

- The `go` directive in go.mod moved from 1.25.0 to 1.26.0, so building templar needs Go 1.26 or later.
- go.mod pins the toolchain to go1.27.4.
- `go mod tidy` removed stale entries from go.sum.
- A weekly CI job now runs govulncheck through panyam/ci-actions/vulncheck.

### Dependencies

- github.com/panyam/goutils v0.1.14 -> v0.1.16

## [v0.1.3] - 2026-10-03

### Fixed

- `MemFS.ReadDir` now lists subdirectories, so `fs.WalkDir` over a MemFS
  reaches nested files (issue 9, PR 11).
- `MemFS` is safe for concurrent use. A write during a read used to crash with
  `concurrent map read and map write` (PR 11).

### Changed

- `MemFS` wraps `goutils/memfs.FS` (goutils v0.1.14), shared with goapplib and
  agni. `MkdirAll` creates real empty directories, `Remove` on a directory with
  entries fails with `memfs.ErrNotEmpty`, a path can't be both a file and a
  directory, `SetFile` panics on an invalid or colliding path, and `GetFile`
  returns a copy (issue 10, PR 11).
- The minimum Go version is now 1.25.0, because goutils v0.1.14 requires it.
