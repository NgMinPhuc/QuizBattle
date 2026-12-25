---
name: release-notes
description: Collect commits since the last tag, suggest a version number and write the CHANGELOG. Use when the user asks what is new in a version or prepares a release.
---
> Not in use: the project is local, no commits. Delete this line to start using it.

# Release notes

1. Run `bash .claude/skills/release-notes/collect.sh`, or add `v1.4.0` to start from a tag. The script prints the current version, the suggested version and commits by group.
2. Add a new entry at the top of `CHANGELOG.md`:

```
## [X.Y.Z] - YYYY-MM-DD
### Added
### Changed
### Removed
### Fixed
### Security
```

- Write for users: what changes for them, not how it was done. Drop empty sections.
- Leave out `chore`, `ci`, `test`, `build` and `docs` commits unless users notice them.
- Breaking changes come first, with how to migrate.

Version number: a breaking change bumps the first number, `feat` the middle one, anything else the last. While at `0.x`, a breaking change bumps only the middle number.

Show the user the draft. The user creates the tag and pushes.
