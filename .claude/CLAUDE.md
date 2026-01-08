# Swarm Development Instructions

## Building and Testing

Use the Makefile for all build and test operations:

```bash
make build          # build binary
make test           # run unit tests
make test-integration  # integration tests (requires tmux)
make check          # fmt + lint + test
```

Write tests for all new functionality. Prefer table-driven tests.

## Getting Context

After context compaction or when starting fresh:

1. Check the current git branch for phase information
2. Run `/pull-context swarm` to get specs and progress from the vault
3. Run `make test` to understand existing test coverage

## When Uncertain

1. Check specs via `/pull-context swarm`
2. Ask clarifying questions
3. If still unsure, fire off a research task to find the best approach

Do not guess. Research the proper solution.

## Testing Location

Run integration tests and manual testing in `/private/tmp/swarm-test` to keep the main repo clean.

## Updating Progress

When an increment or phase is completed, update the overview doc in the vault to reflect progress.
