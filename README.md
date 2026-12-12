# Safe Guard

Ask before running risky commands or writing to protected paths in PiG.

Flags common destructive shell patterns and writes to protected paths. Without a UI, flagged operations are blocked. Its pattern checks are a guardrail, not a sandbox. `/danger` controls session-scoped approvals.

## Install

Requires PiG and Go 1.26 or newer. If you already load a local copy of `safe-guard`, remove that entry before installing this package to avoid duplicate registrations.

```sh
pig install git:https://github.com/1mpossible-code/pig-safe-guard.git
```

## Check a checkout

```sh
(cd extensions/safe-guard && GOWORK=off go test -mod=readonly ./...)
pig install --validate-only .
```
