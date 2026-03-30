<div align="center">

# oh-my-mcp

**The missing package manager for MCP servers.**

Install any MCP server in one command. Runs isolated in a container. Auto-configures Claude Desktop.

```bash
oh-my-mcp install github
oh-my-mcp install postgres
oh-my-mcp install brave-search
```

Restart Claude. Done.

<br />

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Report Card](https://goreportcard.com/badge/github.com/DeveshB-1/mcpx)](https://goreportcard.com/report/github.com/DeveshB-1/mcpx)
[![Stars](https://img.shields.io/github/stars/DeveshB-1/mcpx?style=flat)](https://github.com/DeveshB-1/mcpx/stargazers)

</div>

---

## The problem

You want to add an MCP server to Claude. So you:

1. Find a repo on GitHub
2. Clone it
3. Figure out if it needs Node, Python, or Deno
4. Install dependencies
5. Find where Claude's config file lives
6. Hand-edit the JSON
7. Pray you got the path right

**There has to be a better way.**

---

## The solution

```bash
oh-my-mcp install github
```

That's the whole thing. It pulls a container, writes your config, and you're done. No Python environments. No npm. No JSON editing. Each server runs fully isolated — one server can't break another.

---

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/DeveshB-1/mcpx/main/install.sh | sh
```

Or with Go:

```bash
go install github.com/DeveshB-1/mcpx/cmd/mcpx@latest
```

Requires Docker or Podman.

---

## Commands

```bash
# discover servers
oh-my-mcp search finance
oh-my-mcp search "web scraping"

# install (pulls container + updates Claude Desktop config)
oh-my-mcp install polymarket

# uninstall
oh-my-mcp uninstall polymarket

# run without installing (useful for testing)
oh-my-mcp run filesystem

# publish your own MCP server to the registry
oh-my-mcp publish my-server \
  --image ghcr.io/you/my-server:latest \
  --description "Does something cool" \
  --tags "data,api"
```

---

## Available servers

| Name | Description | Author |
|------|-------------|--------|
| `github` | GitHub repos, issues, PRs | modelcontextprotocol |
| `postgres` | Query PostgreSQL databases | modelcontextprotocol |
| `filesystem` | Read and write local files | modelcontextprotocol |
| `brave-search` | Web search via Brave | modelcontextprotocol |
| `polymarket` | Prediction market data | DeveshB-1 |

Browse the full registry at **[oh-my-mcp.dev](https://oh-my-mcp.dev)** (coming soon)

---

## How it works

Every server in the registry has a container image. `install` does exactly three things:

1. Pulls the image (`docker pull` or `podman pull`)
2. Writes the entry to `claude_desktop_config.json`
3. Tells you to restart Claude

```json
{
  "mcpServers": {
    "github": {
      "command": "docker",
      "args": ["run", "--rm", "-i", "ghcr.io/modelcontextprotocol/server-github:latest"]
    }
  }
}
```

---

## Self-host the registry

Run your own private registry for your team or company:

```bash
oh-my-mcp serve --addr :8080 --db ./registry.db
```

Then point clients at it:

```bash
export OH_MY_MCP_REGISTRY=http://your-server:8080
oh-my-mcp search ...
```

Single binary, SQLite-backed, no external dependencies.

---

## Publish your MCP server

1. Package your server as a container image
2. Push it to any public registry (ghcr.io, Docker Hub, etc.)
3. Run:

```bash
oh-my-mcp publish my-tool \
  --image ghcr.io/yourname/my-tool:latest \
  --description "What it does" \
  --tags "category,tag"
```

---

## Contributing

PRs welcome — especially new server submissions. See [CONTRIBUTING.md](CONTRIBUTING.md).

If this saved you 20 minutes of config editing, consider giving it a star.

---

<div align="center">
Made by <a href="https://github.com/DeveshB-1">DeveshB-1</a> · MIT License
</div>
