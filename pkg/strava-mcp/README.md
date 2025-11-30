# Strava MCP Server

A high-performance, dependency-free Model Context Protocol (MCP) server acting as a bridge between AI Agents and the
Strava API.

Built in Go using the standard library, this server is designed to be **stateless** and **extensible**.
It follows the "Stateless Tooling" pattern, where authentication context (Access Tokens) is provided by the Agent at
runtime,
allowing a single server instance to handle requests for thousands of distinct users simultaneously.

## Architecture

* **Language:** Go (Standard Lib only)
* **Transport:** Stdio (Standard Input/Output) via JSON-RPC 2.0.
* **Auth Strategy:** Stateless. The Agent retrieves the token (e.g., from a DB) and passes it as a tool argument.
* **Deployment:** Compiles to a single static binary. Zero runtime dependencies.

## Available Tools

The server currently implements the following Strava endpoints, with more planned for future release.

### 1\. `getAthleteLatestActivities`

Retrieves the most recent activities for the authenticated athlete. Maps to the Strava `GET /athlete/activities`
endpoint.

| Argument      | Type     | Required | Description                                  |
|:--------------|:---------|:---------|:---------------------------------------------|
| `accessToken` | `string` | **Yes**  | The user's Strava Bearer token.              |
| `limit`       | `int`    | No       | Number of activities to fetch (Default: 30). |
| `offset`      | `int`    | No       | Pagination offset (Default: 0).              |

-----

## Getting Started

### 1\. Build

```bash
go build -o strava-mcp main.go
```

### 2\. Configuration (Agent)

To use this with an MCP-compliant agent (like Claude Desktop or a custom Go/Python agent), configure it to spawn the
binary.

**Example `claude_desktop_config.json`:**

```json
{
  "mcpServers": {
    "strava-go": {
      "command": "/absolute/path/to/strava-mcp"
    }
  }
}
```

-----

## Testing (CLI)

Because this server operates over Stdio, you test it by piping JSON-RPC messages directly into the binary.

### 1\. Handshake (Initialize)

Verify the server speaks the MCP protocol and announces it supports tools.

```bash
echo '{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}' | ./bin/strava-mcp
```

*Expected Output:* `{"jsonrpc":"2.0","result":{"capabilities":{"tools":{}}, ...}}`

### 2\. List Tools (Discovery)

Ask the server what specific tools it offers. This confirms the schema for `getAthleteLatestActivities` is registered
correctly.

```bash
echo '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | ./bin/strava-mcp
```

*Expected Output:* A JSON object containing the `tools` array with the name, description, and input schema.

### 3\. Call Tool (Execution)

Replace `YOUR_TOKEN` with a real Strava Access Token to fetch live data.

**Single-line command:**

```bash
echo '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"getAthleteLatestActivities","arguments":{"accessToken":"YOUR_TOKEN","limit":2}}}' | ./bin/strava-mcp
```

**Multi-line command:**

```bash
echo '{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/call",
  "params": {
    "name": "getAthleteLatestActivities",
    "arguments": {
      "accessToken": "YOUR_TOKEN",
      "limit": 2
    }
  }
}' | ./bin/strava-mcp
```

-----

## Development & Extensibility

This server is architected to easily add new Strava endpoints (e.g., `getClubActivities`, `getRoute`, `getZones`)
without rewriting the core logic.

### How to add a new tool:

1. **Define the Schema:**
   In `handleRequest` -\> `tools/list`, add a new entry to the `Tools` slice defining the name and input arguments.

2. **Implement the Logic:**
   Create a new Go function (e.g., `func getClubActivities(...)`) that handles the HTTP request to Strava.

3. **Register the Handler:**
   In `handleRequest` -\> `tools/call`, add a new `if params.Name == "newToolName"` block to parse arguments and call
   your new function.

### Roadmap

- [x] Activities (`getAthleteLatestActivities`)
- [ ] Athletes (`getLoggedInAthlete`)
- [ ] Clubs (`getClubActivities`)
- [ ] Streams (`getActivityStreams`)
