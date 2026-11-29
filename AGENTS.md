# Qorvyx

Qorvyx is a standalone controller that calculates concurrency limits for application task groups.

- Keep observations, decisions, validation, and control policies in `internal/control`. The core uses concrete Go types and is independent of transport.
- The adapter observes its task group and applies the returned limit to its executor. The transport delivers observations and decisions. Future controller state can be scoped by application, instance, and task group.
- Keep the demo in `cmd/controller` deterministic and in memory. Keep HTTP handlers and JSON types in `internal/transport/httpapi`. The first adaptive policy belongs to a later stage.
- Prefer idiomatic Go, the standard library, and small concrete types. Add interfaces when a caller needs substitution. Use English for identifiers, comments, and repository documentation. Explain idiomatic Go decisions in Portuguese when they help the user learn.
- Run `make build check` or verify that `gofmt -l .` prints no paths, then run `go build ./...`, `go vet ./...`, and `go test ./...`. Run `go test -race ./...` where supported.

## Version control

- Use `main` as the integration branch and short, English kebab-case branch names such as `feat/fixed-baseline`, `fix/observation-validation`, and `docs/update-readme`.
- Use Conventional Commits in English with an imperative subject, such as `feat(control): add fixed baseline` or `ci: verify the Go build`.
- Keep each commit focused on one logical change. Include the tests and documentation needed by that change. Review staged changes before committing and keep unrelated work in separate commits.
