# mcpx

**The package manager for MCP servers.**

Install any MCP server with one command. Runs in an isolated container, auto-configures Claude Desktop.

```bash
mcpx install github
mcpx install postgres
mcpx install brave-search
```

That's it. Restart Claude Desktop and it works.

---

## Install

```bash
# macOS / Linux
curl -fsSL https://mcpx.dev/install.sh | sh

# or build from source
go install github.com/DeveshB-1/mcpx/cmd/mcpx@latest
```

## Usage

```bash
# search the registry
mcpx search finance

# install a server (pulls container + updates Claude Desktop config)
mcpx install polymarket

# run a server directly without installing
mcpx run filesystem

# uninstall
mcpx uninstall polymarket

# publish your own MCP server
mcpx publish my-server --image ghcr.io/you/my-mcp-server:latest \
  --description "Does something useful" \
  --tags "finance,data"
```

## How it works

Each MCP server in the registry has an associated container image. `mcpx install` does three things:

1. Pulls the container image via Docker or Podman
2. Adds the server to your Claude Desktop `claude_desktop_config.json`
3. Prints a reminder to restart Claude Desktop

No Python environments, no npm, no version conflicts. Each server runs fully isolated.

## Self-hosting the registry

```bash
mcpx serve --addr :8080 --db ./mcpx.db
```

The registry is a single Go binary with an embedded SQLite database. Point your clients at it with:

```bash
export MCPX_REGISTRY=http://your-registry:8080
mcpx search ...
```

## Publishing your MCP server

1. Package your server as a container image and push it to any public registry (ghcr.io, Docker Hub, etc.)
2. Run `mcpx publish`

```bash
mcpx publish my-tool \
  --image ghcr.io/yourname/my-tool:latest \
  --description "Short description" \
  --tags "category,keyword"
```

## Registry API

The public registry exposes a simple REST API:

```
GET  /v1/servers          # list all servers
GET  /v1/servers/:name    # get a server
GET  /v1/search?q=query   # search
POST /v1/servers          # publish a server
POST /v1/servers/:name/star  # star a server
```

## Contributing

Issues and PRs welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT
