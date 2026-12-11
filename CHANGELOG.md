# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
While the major version is `0`, a minor release may break the API.

## [Unreleased]

## [0.4.0] - 2026-12-11

### Added

- Local process handles implement the optional `ProcessWithDone` interface.

## [0.3.0] - 2026-12-11

### Added

- `Command.WaitDelay` bounds waiting for a canceled child and for inherited
  I/O pipes after the child exits; an expired pipe wait returns the retained
  `Result` with an `*ExitError` matching `exec.ErrWaitDelay` (ADR-0014).

## [0.2.0] - 2026-12-11

### Changed

- The module path is now `github.com/justusperillieux/executor`. Update imports
  from `github.com/justusschock/executor`.
- Requires `github.com/justusperillieux/concurrency` v0.2.0 and `github.com/justusperillieux/lifecycle` v0.2.0, their first releases at the new path.

## [0.1.0] - 2026-10-18

First public release.

### Added

- `Command` contract: path, arguments, working directory, inherited or
  cleared (`ClearEnv`) environment, optional standard streams, `Validate`
  and `Clone`.
- `Executor`, `Process` and `Result` contracts; `Process` offers repeatable
  `Wait`, `Signal`, `Kill` and `Export`.
- Package `local`: `local.New()` runs commands with `os/exec`, streams
  output while capturing it, and reports exit code, timing and resource
  `Usage`.
- Process groups (`ProcessGroup`) and graceful stop (`KillGrace`: `TERM`,
  then `KILL` after a grace period).
- `Shell` and `ShellWith`: scripts through the platform shell or a chosen
  interpreter, in their own process group.
- Bounded capture through `MaxStdoutBytes` and `MaxStderrBytes`, while
  writers still receive every byte.
- `RunAll`: bounded-concurrency batches with results in input order that
  stop on the first failure.
- `NewPrefixWriter`: line-prefixed output that never interleaves lines from
  concurrent commands.
- `NewRemote`: turns any one-method `Starter` into an `Executor`.
- Non-zero exits return the populated `Result` together with an
  `*ExitError`.
- Requirements and architecture decision records under `docs/`.

Requires Go 1.25 or newer.

[Unreleased]: https://github.com/justusperillieux/executor/compare/v0.4.0...HEAD
[0.4.0]: https://github.com/justusperillieux/executor/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/justusperillieux/executor/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/justusperillieux/executor/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/justusperillieux/executor/releases/tag/v0.1.0
