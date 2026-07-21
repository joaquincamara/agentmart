# 2. MCP SDK and stdio transport for mcp-server

## Context

`mcp-server` needs to expose a tool (searching a product knowledge base) to
an MCP-speaking client (an LLM agent, or a debugging tool like
`@modelcontextprotocol/inspector`). We need to pick an SDK to implement the
MCP protocol and a transport for the server to communicate over.

## Decision

Use the official `github.com/modelcontextprotocol/go-sdk` and run the server
over the stdio transport (`mcp.StdioTransport`), launched as a subprocess by
the client.

## Alternatives considered

- **Hand-rolled JSON-RPC implementation.** Would demonstrate protocol
  understanding, but re-implements a well-specified, evolving protocol for no
  practical benefit; the official SDK is maintained by the Model Context
  Protocol project itself and is the reference for compatibility.
- **HTTP/SSE transport.** More representative of a network-deployed service
  and needed for services other clients connect to remotely, but adds a
  network layer (listener, auth, lifecycle management) that isn't necessary
  for a tool meant to be spawned locally by an agent process. Stdio is the
  standard transport for locally-spawned MCP tool servers and is what tools
  like `@modelcontextprotocol/inspector` expect out of the box.

## Consequences

- `mcp-server` is launched as a child process by its client (an agent, or the
  MCP inspector) and communicates over stdin/stdout; it is not a long-running
  network service.
- If a future service needs to expose MCP tools over the network (e.g. to be
  shared across multiple agent instances), that will need its own ADR
  evaluating the SDK's HTTP/SSE transport.
- Tool schemas are derived from Go structs via the SDK's generic `AddTool`,
  keeping the input/output contract next to the handler code instead of a
  hand-maintained JSON schema.
