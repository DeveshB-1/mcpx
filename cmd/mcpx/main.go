package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"text/tabwriter"

	"github.com/DeveshB-1/mcpx/internal/runner"
	"github.com/DeveshB-1/mcpx/internal/store"
	"github.com/spf13/cobra"
)

const defaultRegistry = "https://registry.mcpx.dev"

var registryURL string

func main() {
	root := &cobra.Command{
		Use:   "mcpx",
		Short: "The MCP server package manager",
		Long:  "mcpx - discover, install and run MCP servers in isolated containers.",
	}

	root.PersistentFlags().StringVar(&registryURL, "registry", envOr("MCPX_REGISTRY", defaultRegistry), "registry URL")

	root.AddCommand(
		searchCmd(),
		installCmd(),
		uninstallCmd(),
		runCmd(),
		publishCmd(),
		serveCmd(),
	)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func searchCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "search [query]",
		Short: "Search for MCP servers",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			q := ""
			if len(args) > 0 {
				q = args[0]
			}
			resp, err := http.Get(registryURL + "/v1/search?q=" + q)
			if err != nil {
				return fmt.Errorf("could not reach registry: %w", err)
			}
			defer resp.Body.Close()

			var servers []store.Server
			if err := json.NewDecoder(resp.Body).Decode(&servers); err != nil {
				return err
			}

			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tDESCRIPTION\tAUTHOR\tSTARS")
			for _, sv := range servers {
				fmt.Fprintf(w, "%s\t%s\t%s\t%d\n", sv.Name, sv.Description, sv.Author, sv.Stars)
			}
			return w.Flush()
		},
	}
}

func installCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "install <name>",
		Short: "Install an MCP server and add it to Claude Desktop",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			sv, err := fetchServer(name)
			if err != nil {
				return err
			}
			fmt.Printf("Installing %s (%s)...\n", sv.Name, sv.Image)
			return runner.Install(sv.Name, sv.Image)
		},
	}
}

func uninstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "uninstall <name>",
		Short: "Remove an MCP server from Claude Desktop",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runner.Uninstall(args[0])
		},
	}
}

func runCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "run <name>",
		Short: "Run an MCP server directly (without installing)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			sv, err := fetchServer(name)
			if err != nil {
				return err
			}
			return runner.Run(sv.Name, sv.Image)
		},
	}
}

func publishCmd() *cobra.Command {
	var image, description, author, version string
	var tags []string

	cmd := &cobra.Command{
		Use:   "publish <name>",
		Short: "Publish an MCP server to the registry",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			sv := store.Server{
				Name:        args[0],
				Image:       image,
				Description: description,
				Author:      author,
				Version:     version,
				Tags:        tags,
			}
			data, _ := json.Marshal(sv)
			resp, err := http.Post(registryURL+"/v1/servers", "application/json",
				jsonReader(data))
			if err != nil {
				return err
			}
			defer resp.Body.Close()
			if resp.StatusCode != http.StatusCreated {
				return fmt.Errorf("publish failed: %s", resp.Status)
			}
			fmt.Printf("Published %s successfully!\n", sv.Name)
			return nil
		},
	}

	cmd.Flags().StringVar(&image, "image", "", "container image (required)")
	cmd.Flags().StringVar(&description, "description", "", "short description")
	cmd.Flags().StringVar(&author, "author", "", "author name")
	cmd.Flags().StringVar(&version, "version", "0.1.0", "version")
	cmd.Flags().StringSliceVar(&tags, "tags", nil, "comma-separated tags")
	cmd.MarkFlagRequired("image")

	return cmd
}

func serveCmd() *cobra.Command {
	var addr, dbPath string

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run your own mcpx registry server",
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := store.New(dbPath)
			if err != nil {
				return fmt.Errorf("opening store: %w", err)
			}

			// seed with some well-known servers on first run
			_ = seedDefaults(s)

			// import here to avoid circular deps at build time
			import_registry := func() http.Handler {
				// inline to keep main simple
				return nil
			}
			_ = import_registry

			// We import registry at runtime via the build
			fmt.Printf("mcpx registry listening on %s\n", addr)
			return http.ListenAndServe(addr, buildRouter(s))
		},
	}

	cmd.Flags().StringVar(&addr, "addr", ":8080", "listen address")
	cmd.Flags().StringVar(&dbPath, "db", "mcpx.db", "SQLite database path")
	return cmd
}

func fetchServer(name string) (*store.Server, error) {
	resp, err := http.Get(registryURL + "/v1/servers/" + name)
	if err != nil {
		return nil, fmt.Errorf("could not reach registry: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return nil, fmt.Errorf("server %q not found in registry", name)
	}
	var sv store.Server
	return &sv, json.NewDecoder(resp.Body).Decode(&sv)
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func jsonReader(data []byte) *jsonBody {
	return &jsonBody{data: data, pos: 0}
}

type jsonBody struct {
	data []byte
	pos  int
}

func (j *jsonBody) Read(p []byte) (int, error) {
	if j.pos >= len(j.data) {
		return 0, fmt.Errorf("EOF")
	}
	n := copy(p, j.data[j.pos:])
	j.pos += n
	return n, nil
}
