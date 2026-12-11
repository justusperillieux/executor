# ADR 0014: Bounded waiting for inherited I/O pipes

| Field | Value |
|---|---|
| Status | Accepted |
| Date | 2026-12-11 |
| Deciders | Justus Perillieux |
| Supersedes | — |
| Related | PRD-0001 (FR-EXEC-01, FR-EXEC-18), ADR-0004, ADR-0006 |

## Context

A command can exit successfully while a descendant keeps the inherited
stdout or stderr pipe open, for example a daemon or a language server it
started. `os/exec` then waits for the pipes to close, so `Process.Wait`
blocks indefinitely even though the direct child is gone. Callers that run
agent CLIs and tooling under a supervisor need a bound. `os/exec` has offered
`Cmd.WaitDelay` for this since Go 1.20.

## Decision drivers

- D1 A supervisor must be able to bound `Wait` after the direct child exits.
- D2 Keep today's behaviour for every existing caller.
- D3 Report a forced pipe close without losing the child's result.

## Considered options

1. **`Command.WaitDelay`, forwarded to `exec.Cmd.WaitDelay`**
   - Pro: D1–D3; small, uses the standard library's semantics.
   - Con: the bound does not cover caller-supplied stream callbacks.
2. **A fixed internal delay for every command**
   - Pro: no new field.
   - Con: changes behaviour for every caller (violates D2); one value can't
     fit both short tools and long-running agents.
3. **Leave it to callers (close pipes or kill the group themselves)**
   - Pro: no API change.
   - Con: every caller re-implements it; the descendant still blocks
     `Wait` unless the group is killed.

## Decision

We will add `Command.WaitDelay`. A positive value is forwarded to
`exec.Cmd.WaitDelay`; zero keeps the unbounded wait and a negative value is
rejected by `Validate` with `ErrInvalidCommand`. When the delay expires for an
otherwise successful command, `Wait` returns the retained `Result` and an
`*ExitError` that matches `exec.ErrWaitDelay` through `errors.Is`.

## Consequences

### Positive
- Supervisors can bound waits without killing process groups.
- Existing callers are unaffected.

### Negative
- Output may be incomplete when the pipes are closed early.
- The delay neither stops descendants nor bounds blocked caller streams;
  callers must keep their own stream operations bounded.

### Follow-ups
- None.
