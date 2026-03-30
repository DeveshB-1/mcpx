package main

import (
	"net/http"

	"github.com/DeveshB-1/mcpx/internal/registry"
	"github.com/DeveshB-1/mcpx/internal/store"
)

func buildRouter(s *store.Store) http.Handler {
	api := registry.New(s)
	return api.Router()
}

func seedDefaults(s *store.Store) error {
	defaults := []store.Server{
		{
			Name:        "polymarket",
			Description: "Polymarket prediction market data and trading",
			Author:      "DeveshB-1",
			Image:       "ghcr.io/deveshb-1/polymarket-mcp:latest",
			Tags:        []string{"finance", "trading", "prediction-markets"},
			Version:     "1.0.0",
		},
		{
			Name:        "filesystem",
			Description: "Read and write files on the local filesystem",
			Author:      "modelcontextprotocol",
			Image:       "ghcr.io/modelcontextprotocol/server-filesystem:latest",
			Tags:        []string{"files", "io"},
			Version:     "1.0.0",
		},
		{
			Name:        "github",
			Description: "Interact with GitHub repos, issues, and PRs",
			Author:      "modelcontextprotocol",
			Image:       "ghcr.io/modelcontextprotocol/server-github:latest",
			Tags:        []string{"github", "git", "code"},
			Version:     "1.0.0",
		},
		{
			Name:        "postgres",
			Description: "Query and manage PostgreSQL databases",
			Author:      "modelcontextprotocol",
			Image:       "ghcr.io/modelcontextprotocol/server-postgres:latest",
			Tags:        []string{"database", "sql", "postgres"},
			Version:     "1.0.0",
		},
		{
			Name:        "brave-search",
			Description: "Web search via Brave Search API",
			Author:      "modelcontextprotocol",
			Image:       "ghcr.io/modelcontextprotocol/server-brave-search:latest",
			Tags:        []string{"search", "web"},
			Version:     "1.0.0",
		},
	}

	for i := range defaults {
		_ = s.Publish(&defaults[i])
	}
	return nil
}
