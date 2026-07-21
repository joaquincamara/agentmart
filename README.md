# AgentMart

AgentMart is a portfolio project: a shopping-assistant platform built as a set
of Go microservices. Its purpose is to demonstrate, with real working code,
production-style Go and the architectural and agentic patterns that come up
in modern AI-assisted products — microservices, RAG, autonomous agents, model
orchestration, MCP, A2A, and AP2/UCP.

This README is written to be read top to bottom by someone who is comfortable
with Go basics but new to this codebase (or to some of these patterns). It
explains not just *what* each piece is, but *why* it's built that way, so the
reasoning is defensible in a technical interview, not just the code.

## Table of contents

- [The big picture](#the-big-picture)
- [Why these technology choices](#why-these-technology-choices)
- [Repository layout: every root file and folder](#repository-layout-every-root-file-and-folder)
- [The layering convention, and why](#the-layering-convention-and-why)
- [Deep dive: the `mcp-server` service](#deep-dive-the-mcp-server-service)
  - [What it does](#what-it-does)
  - [Folder by folder](#folder-by-folder)
  - [Request flow, step by step](#request-flow-step-by-step)
  - [Why the code is structured this way](#why-the-code-is-structured-this-way)
- [Architecture Decision Records](#architecture-decision-records)
- [Running and testing locally](#running-and-testing-locally)
- [Roadmap](#roadmap)

## The big picture

AgentMart simulates an agentic shopping assistant: a user talks to an
`agent-service`, which reasons about what the user wants and calls out to
other services to get things done — searching a product knowledge base
through `mcp-server`, retrieving relevant documents through `rag-service`,
looking up catalog/pricing data through `catalog-service`, and even
negotiating directly with a merchant's own agent through `merchant-agent`
using agent-to-agent (A2A) and agentic-payment (AP2/UCP) protocols.

```mermaid
graph LR
    U[User] --> AS[agent-service]
    AS --> RAG[rag-service]
    AS --> MCP[mcp-server]
    MCP --> CAT[catalog-service]
    AS -- A2A --> MA[merchant-agent]
    MA -- AP2/UCP --> AS
```

| Service            | Status         | What it demonstrates                      |
| ------------------ | -------------- | ------------------------------------------ |
| `mcp-server`        | in progress    | MCP, tool exposure                        |
| `agent-service`      | not started    | Autonomous agent, model orchestration     |
| `rag-service`        | not started    | RAG                                       |
| `catalog-service`    | not started    | REST, OAuth2/OIDC, OpenAPI                |
| `merchant-agent`     | not started    | A2A, AP2, UCP                             |

Only `mcp-server` exists today. The rest of this document mixes project-wide
conventions (which every future service will follow) with a full walkthrough
of `mcp-server` as the concrete example of those conventions in practice.

## Why these technology choices

- **Go.** Statically typed, compiles to a single binary per service, has
  first-class concurrency primitives, and is a common choice for
  infrastructure-style microservices — a reasonable stand-in for what a
  backend/platform team would actually ship.
- **Microservices, not a monolith.** Each capability (tool exposure, RAG,
  orchestration, catalog, merchant negotiation) is independently deployable
  and independently testable. This mirrors how these systems are built in
  practice: an LLM-orchestration service and a REST catalog service have very
  different scaling and reliability needs, and shouldn't share a deploy
  lifecycle.
- **Model Context Protocol (MCP)** as the interface between an agent and its
  tools, instead of a bespoke RPC format. MCP is an open, model-agnostic
  standard specifically for this purpose, backed by an official Go SDK — using
  it instead of inventing a custom protocol demonstrates familiarity with the
  actual tooling used in agentic systems today.
- **Go workspaces** to keep all services in one repository without collapsing
  them into a single Go module (details in [ADR 0001](docs/adr/0001-go-workspace-monorepo.md)).

## Repository layout: every root file and folder

```
agentmart/
├── go.work            # Go workspace file — ties services together for local dev
├── go.work.sum         # Checksums for go.work's dependency resolution
├── README.md           # This file
├── docs/
│   └── adr/            # Architecture Decision Records (see below)
└── services/
    └── mcp-server/      # First service — see the deep dive section
```

- **`go.work`** — declares which service modules are part of the local
  development workspace (currently just `./services/mcp-server`). It lets you
  run `go build`/`go test`/`go vet` against a service's code while resolving
  imports across modules, without adding `replace` directives to each
  service's `go.mod`. It is a *development-time convenience only* — it is not
  required to build, test, or deploy any individual service, and CI/deploy
  pipelines build each service from its own `go.mod` as if `go.work` didn't
  exist. See [ADR 0001](docs/adr/0001-go-workspace-monorepo.md) for the full
  reasoning.
- **`go.work.sum`** — like a `go.sum`, but for the workspace as a whole; Go
  generates and maintains it automatically (via `go work sync` or any `go`
  command run in workspace mode). You should never hand-edit it.
- **`README.md`** — project-level documentation (this file).
- **`docs/adr/`** — short Architecture Decision Records. Each one documents a
  single significant technical decision: the context that forced the
  decision, the decision itself, the alternatives that were considered and
  rejected (with *why*), and the consequences of the choice. This is the
  place to look to understand *why* the code is shaped the way it is, instead
  of guessing from the code alone.
- **`services/`** — one subdirectory per microservice. Each subdirectory is
  its own Go module (own `go.mod`/`go.sum`) and can be built, tested, and
  deployed independently of the others.

## The layering convention, and why

Every service in this repository — not just `mcp-server` — follows the same
internal layering:

```
services/<name>/
├── cmd/<name>/          # Executable entry point: wiring only
└── internal/
    ├── handler/          # Adapter for the inbound protocol (MCP, HTTP, ...)
    ├── domain/            # Business logic — the actual "brain" of the service
    └── repository/        # Data access (files, databases, external APIs)
```

The dependency direction always points *inward*, toward `domain`:

```
handler ──depends on──▶ domain ◀──depends on── repository
   ▲                                                 ▲
   └──────────────── wired together in cmd/ ─────────┘
```

- **`domain` depends on nothing external.** No MCP SDK, no file I/O, no
  database driver — just the standard library and its own types. This is the
  layer that expresses *what the service actually does*, as behavior on
  well-named domain types (hence `domain`, not `model`: a `model` package
  usually just means "structs with no behavior"; here the types have methods
  and functions that encode real business rules). Because it has no external
  dependencies, it's trivial to unit test with plain table-driven tests and
  no mocking — which is why the project's TDD rule specifically targets this
  layer.
- **`repository` depends on domain, and on the outside world** (the
  filesystem, a database, a third-party API). Its only job is fetching and
  shaping data into domain types. It contains no business rules — it doesn't
  decide *what* to do with the data, only how to load it.
- **`handler` depends on domain, and on the inbound protocol's SDK** (the MCP
  SDK, an HTTP router, etc). Its only job is translating protocol-shaped
  input into a domain call, and translating the domain's result back into
  the protocol's response shape. It contains no business rules either.
- **`cmd` depends on everything**, but only to wire concrete instances
  together (construct a repository, hand its data to a handler, register the
  handler with a server, start the server). It has no logic worth unit
  testing beyond "does the program start."

The payoff: `domain` — where the actual product logic lives — can be read,
reasoned about, and tested in complete isolation from *how* requests arrive
(MCP today, maybe HTTP or a message queue in another service tomorrow) and
*where* data comes from (flat files today, maybe Postgres tomorrow). Swapping
either of those only touches `handler` or `repository`; `domain` doesn't
change.

## Deep dive: the `mcp-server` service

### What it does

`mcp-server` exposes one MCP tool, `search_product_knowledge`, that searches
a small local knowledge base (product FAQs and store policies, as plain
`.txt` files) for lines matching a text query. It's meant to be launched as a
subprocess by an MCP client — an LLM agent (like the future `agent-service`)
or a debugging tool like the MCP Inspector — and communicates with that
client over stdin/stdout using the MCP protocol (JSON-RPC 2.0 messages,
newline-delimited).

### Folder by folder

```
services/mcp-server/
├── go.mod, go.sum
├── cmd/mcp-server/
│   └── main.go                          # Wiring + process entry point
├── internal/domain/
│   ├── knowledge.go                      # SearchProductKnowledge — the actual logic
│   └── knowledge_test.go                 # Table-driven tests for the above
├── internal/repository/
│   └── knowledge_file_store.go           # Reads .txt files from disk
├── internal/handler/
│   └── knowledge_tool.go                 # MCP tool adapter
└── knowledgebase/
    ├── product_faq.txt                    # Sample product FAQ content
    ├── return_policy.txt                  # Sample store policy content
    └── shipping_info.txt                  # Sample store policy content
```

- **`go.mod` / `go.sum`** — this service's own Go module definition and
  dependency checksums. The one direct dependency is
  `github.com/modelcontextprotocol/go-sdk`; everything else (`jsonschema-go`,
  `uritemplate`, etc.) is a transitive dependency pulled in by that SDK.
- **`cmd/mcp-server/main.go`** — the only file allowed to know about *all*
  the other layers at once. It parses a `-knowledge-dir` flag (default:
  `knowledgebase`), builds a `repository.KnowledgeFileStore` pointed at that
  directory, loads the knowledge base entries, hands them to a
  `handler.KnowledgeTool`, registers that tool on an `mcp.Server`, and runs
  the server over `mcp.StdioTransport{}`. No business logic lives here.
- **`internal/domain/knowledge.go`** — the business logic, and the only
  package with genuinely interesting code:
  - `KnowledgeEntry{Source, Content}` — one loaded document (e.g. one `.txt`
    file's contents).
  - `KnowledgeMatch{Source, Line}` — one line that matched a search.
  - `SearchProductKnowledge(entries []KnowledgeEntry, query string) []KnowledgeMatch`
    — a pure function: splits each entry into lines, does a case-insensitive
    substring match against `query`, and returns every matching line tagged
    with which entry it came from. Blank lines never match; an empty or
    whitespace-only query returns no matches (rather than "matching
    everything," which would be a confusing default). Being a pure function
    of its inputs — no I/O, no globals — is exactly what makes it trivial to
    table-test.
- **`internal/domain/knowledge_test.go`** — table-driven tests covering:
  single-entry matches, case-insensitivity, matches spanning multiple
  entries, multiple matches within one entry, no matches, an empty query, a
  whitespace-only query, and no entries at all. Each case is a row in a
  `[]struct{ name, entries, query, want }` table run through `t.Run`, which
  is the idiomatic Go pattern for this — it keeps every case's inputs and
  expected output next to each other and gives isolated, individually
  reportable subtests.
- **`internal/repository/knowledge_file_store.go`** — `KnowledgeFileStore`,
  constructed with `NewKnowledgeFileStore(dir)`. Its one method,
  `LoadEntries()`, globs every `*.txt` file in `dir` and reads each one into
  a `domain.KnowledgeEntry`, with `Source` set to the file's base name. It
  has no idea what the entries will be used for — that's `domain`'s job — and
  no idea it's feeding an MCP tool — that's `handler`'s job.
- **`internal/handler/knowledge_tool.go`** — the thin MCP adapter:
  - `SearchProductKnowledgeInput{Query string}` and
    `SearchProductKnowledgeOutput{Matches []KnowledgeMatchOutput}` — Go
    structs whose `json` and `jsonschema` struct tags double as the tool's
    input/output JSON Schema (see [technologies](#why-these-technology-choices)
    below on schema inference).
  - `KnowledgeTool{entries}` — holds the knowledge base entries loaded once
    at startup.
  - `Register(server *mcp.Server)` — calls the SDK's generic `mcp.AddTool`
    to register `search_product_knowledge` on the server.
  - `searchProductKnowledge(...)` — the actual handler function: calls
    `domain.SearchProductKnowledge`, maps the resulting `[]domain.KnowledgeMatch`
    into the output struct, and builds a short human-readable summary string
    for the tool result's text content. This function does no searching
    itself — it only translates.
- **`knowledgebase/*.txt`** — sample content for a fictional AgentMart store
  (a wireless earbuds product FAQ, a return policy, and shipping
  information), used as the default knowledge base both when running the
  service locally and in the smoke tests described below. Domain-specific
  content on purpose, instead of generic placeholder text, to keep the demo
  realistic.

### Request flow, step by step

This is what happens between an MCP client sending a `tools/call` request and
it receiving a response, tracing top to bottom through the layers described
above:

1. **Startup** (`cmd/mcp-server/main.go`, once): `KnowledgeFileStore.LoadEntries()`
   reads all three `.txt` files in `knowledgebase/` into `[]domain.KnowledgeEntry`.
   These are handed to a new `handler.KnowledgeTool`, which is registered on a
   fresh `mcp.Server`. The server starts listening on `mcp.StdioTransport{}`
   (i.e. reading newline-delimited JSON-RPC messages from stdin, writing
   responses to stdout).
2. **Client → server**: the MCP client (agent, or the Inspector) sends an
   `initialize` request, then a `tools/call` request naming
   `search_product_knowledge` with `{"query": "battery"}` as arguments.
3. **SDK → handler**: the go-sdk's generic `mcp.AddTool` machinery unmarshals
   the raw JSON arguments into a `handler.SearchProductKnowledgeInput`,
   validates it against the inferred input schema, and calls
   `KnowledgeTool.searchProductKnowledge(ctx, req, input)`.
4. **handler → domain**: the handler calls
   `domain.SearchProductKnowledge(t.entries, input.Query)` — this is the only
   point where control crosses from the protocol adapter into the actual
   business logic.
5. **Inside domain**: `SearchProductKnowledge` iterates every entry, splits
   its content into lines, and case-insensitively checks each non-blank line
   against `"battery"`, collecting `[]domain.KnowledgeMatch`.
6. **domain → handler**: the handler maps each `domain.KnowledgeMatch` into a
   `handler.KnowledgeMatchOutput`, wraps the list in a
   `SearchProductKnowledgeOutput`, and builds an `mcp.CallToolResult` with a
   short text summary (`"Found N match(es) for \"battery\"."`).
7. **SDK → client**: the go-sdk serializes the returned `(*mcp.CallToolResult,
   SearchProductKnowledgeOutput, error)` into a JSON-RPC response — the
   struct becomes `structuredContent`, and the SDK also fills in `content`
   from it if the handler hadn't set any — and writes it to stdout.
8. **Client**: receives a response containing both a human-readable summary
   and machine-readable `structuredContent.matches`, ready for an agent to
   reason over or a human to read in the Inspector.

### Why the code is structured this way

A few decisions worth being able to explain out loud:

- **The tool name is `search_product_knowledge` (snake_case), and the domain
  function is `SearchProductKnowledge` (PascalCase).** Same concept, each
  spelled the idiomatic way for its context — snake_case is the MCP/JSON-RPC
  convention (matches how tools are named across the MCP ecosystem), PascalCase
  exported Go. Naming both after the actual domain concept (searching
  *product knowledge*), instead of something generic like "search" or
  "query", keeps the tool self-descriptive to an LLM client choosing which
  tool to call — and to a human reading the code.
- **Schemas come from Go structs, not hand-written JSON.** The SDK's generic
  `mcp.AddTool[In, Out]` infers the tool's input/output JSON Schema from the
  `In`/`Out` type parameters via `github.com/google/jsonschema-go`, using
  `json` tags for field names and `jsonschema` tags for descriptions. This
  keeps the contract next to the code that implements it — there's no
  separate schema file that can drift out of sync with the Go types.
  Domain-facing this trades a small amount of schema flexibility (you're
  constrained by what a Go struct can express) for a contract that can never
  silently drift from the code that fulfills it.
- **The repository loads all entries once, at startup, into memory** — there
  is no per-request file I/O. For a handful of small `.txt` files this is
  the simplest correct option; it would need to change (e.g. re-load on
  demand, or move to an actual datastore) only if the knowledge base grew
  large or needed to change without restarting the process, and that's
  exactly the kind of change the layering isolates to `repository` alone.
- **Errors from loading the knowledge base are fatal at startup**
  (`log.Fatal` in `main.go`), not swallowed or retried — if the tool can't
  read its own knowledge base, serving requests with an empty/partial one
  would silently give wrong answers, which is worse than failing loudly
  before the server ever starts accepting connections.

## Architecture Decision Records

Full ADRs live in [`docs/adr/`](docs/adr/); short version of each:

- **[0001 — Go workspace monorepo](docs/adr/0001-go-workspace-monorepo.md).**
  One repository, one `go.mod` per service under `services/<name>/`, tied
  together for local dev by a root `go.work`. Chosen over separate
  repositories per service (too much cross-repo overhead for a single-author
  project) and over one shared Go module for everything (collapses service
  boundaries — a dependency added for one service would leak into every
  other service's build graph).
- **[0002 — MCP SDK and stdio transport](docs/adr/0002-mcp-server-transport-and-sdk.md).**
  Use the official `github.com/modelcontextprotocol/go-sdk` instead of a
  hand-rolled JSON-RPC implementation (no benefit to reinventing an
  already-specified, evolving protocol), and run over the stdio transport
  instead of HTTP/SSE, since `mcp-server` is meant to be spawned locally by
  its client (an agent process, or the MCP Inspector) rather than accept
  network connections. A future service that needs to expose MCP tools over
  a network would need its own ADR evaluating the SDK's HTTP/SSE transport.

## Running and testing locally

```sh
# From the repository root: keeps go.work.sum in sync with the workspace's modules.
go work sync

# From here on, work inside the service you're touching — each service
# builds, tests, and runs independently of the others.
cd services/mcp-server

# Fetch/tidy this service's own dependencies.
go mod tidy

# Run the domain layer's table-driven tests.
go test ./...

# Optional: static analysis.
go vet ./...

# Run the server itself. It will block, waiting for MCP JSON-RPC messages on
# stdin — that's expected; it has no interactive output of its own.
go run ./cmd/mcp-server
```

To actually interact with the tool instead of just starting the process, use
the official MCP Inspector, which gives you a web UI to call
`search_product_knowledge` with a query and see the response:

```sh
cd services/mcp-server
npx @modelcontextprotocol/inspector go run ./cmd/mcp-server
```

Open the URL it prints, go to the **Tools** tab, select
`search_product_knowledge`, and try a query like `"battery"`, `"return"`, or
`"shipping"`.

## Roadmap

`agent-service`, `rag-service`, `catalog-service`, and `merchant-agent` are
not started yet. Each will follow the same `cmd/` /
`internal/{handler,domain,repository}/` layering and get its own ADRs for any
significant technical decisions, and this README will grow a "deep dive"
section for each one as it's built, the same way it does for `mcp-server`
today.
