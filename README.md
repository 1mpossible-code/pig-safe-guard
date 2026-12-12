# Safe Guard

Ask before running risky commands or writing to protected paths in PiG.

**What it changes:** It adds approval prompts around PiG’s existing shell and file tools. It flags common destructive shell patterns and writes to protected paths; without a UI, flagged operations are blocked. It does not replace the tools, and its pattern checks are a guardrail, not a sandbox. `/danger` controls session-scoped approvals.

## Install

Requires PiG and Go 1.26 or newer. If you already load a local copy of `safe-guard`, remove that entry before installing this package to avoid duplicate registrations.

```sh
pig install git:https://github.com/1mpossible-code/pig-safe-guard.git
```

Restart PiG. To remove these prompts, run `pig remove git:https://github.com/1mpossible-code/pig-safe-guard.git` and restart. Any platform or tool-level protection still applies.

## Check a checkout

```sh
(cd extensions/safe-guard && GOWORK=off go test -mod=readonly ./...)
pig install --validate-only .
```
