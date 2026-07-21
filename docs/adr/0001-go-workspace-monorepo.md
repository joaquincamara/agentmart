# 1. Go workspace monorepo

## Context

AgentMart is made up of several independent services (`mcp-server`,
`agent-service`, `rag-service`, `catalog-service`, `merchant-agent`) that will
be developed incrementally, one at a time. They need to be easy to build and
test together during local development, but each should remain independently
buildable, versionable, and deployable, since in a real system they would
ship as separate binaries/containers.

## Decision

Use a single repository containing all services, with each service under
`services/<name>/` owning its own `go.mod`. A root `go.work` file ties the
modules together for local development (shared tooling, cross-module
navigation, running `go build`/`go test` from the root without manual
`replace` directives).

## Alternatives considered

- **Separate repositories per service.** Mirrors a real multi-team
  organization more closely, but adds overhead (cross-repo versioning, CI
  wiring, dependency publishing) that isn't worth it for a single-author
  portfolio project and makes it harder to review the system as a whole.
- **Single Go module for the whole repo.** Simplest option, but collapses the
  service boundaries: any dependency added for one service leaks into the
  build graph of all others, and it's not representative of how independently
  deployable microservices are actually built in Go.

## Consequences

- Each service can be built, tested, and tagged independently
  (`cd services/<name> && go build ./...`).
- Local development across services stays convenient via `go.work`, without
  needing `replace` directives in each `go.mod`.
- `go.work` is a development-time convenience only; it is not required to
  build or run any individual service, and CI/deploy pipelines should build
  each service from its own `go.mod`.
