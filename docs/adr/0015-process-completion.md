# ADR 0015: Process completion notification

| Field | Value |
|---|---|
| Status | Proposed |
| Date | 2026-12-11 |
| Deciders | Justus Perillieux |
| Supersedes | — |
| Related | ADR-0005, FR-EXEC-19 |

## Context

A supervisor may wait for a process alongside other events. Blocking on Wait
requires a separate goroutine and constructs a result even if the caller only
needs to know whether the process completed.

## Considered options

- Require Done on Process. All existing remote handles and test fakes would
  have to implement it, including backends without a completion signal.
- Provide an optional interface implemented by handles with a completion
  signal. Callers can discover the capability through a type assertion.

## Decision

Add ProcessWithDone as an optional Process interface. Done returns one stable
channel closed after the final Wait result is available, including failed
exits. It is safe to call concurrently with the other process methods.

Local handles return the existing reaper future's completion channel.
Starting a process and observing its completion retain their current context
ownership. Remote handles can implement the optional interface directly.

## Consequences

Supervisors can select on local process completion without creating more
goroutines. Existing Process implementations continue to satisfy their
interface.
