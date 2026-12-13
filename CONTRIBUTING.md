# Contributing

Thanks for helping with the PulseCzar CLI. This page says what a pull request needs before it can merge.

## Review bar: strict

The CLI is a product with a set design. Reviews hold every pull request to a strict bar.

1. **Open an issue first.** Describe the change and wait for a 👍 from a maintainer before you start a pull request.
2. **Every change comes with tests.** Tests cover the new or changed behavior. A bug fix comes with a test that fails without the fix.
3. **No change to commands, flags or output format without agreement.** That includes the terminal, piped and `--json` output, error text and exit codes. Agree on the change in the issue first.
4. **One change per pull request.** Keep it to the scope of its issue.
5. **Tests pass.** `go test ./...` must pass. CI runs it on every pull request.

## What reviews request changes for

- Bugs.
- Missing tests.
- A design or interface change that was not agreed in the issue.
- Work outside the issue's scope.

## Run the tests

```sh
go test ./...                      # runs against a fake server; nothing calls production
go test ./internal/cli -update     # rewrite the golden files after a change you meant to make
```

A golden file change is an output change: it needs agreement in the issue (rule 3).
