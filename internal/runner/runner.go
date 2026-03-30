package runner

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// ClaudeConfig represents the Claude Desktop MCP config file.
type ClaudeConfig struct {
	MCPServers map[string]MCPServerEntry `json:"mcpServers"`
}

type MCPServerEntry struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
}

// Run pulls and starts an MCP server container.
func Run(name, image string) error {
	fmt.Printf("Pulling %s...\n", image)
	pull := exec.Command("docker", "pull", image)
	pull.Stdout = os.Stdout
	pull.Stderr = os.Stderr
	if err := pull.Run(); err != nil {
		// fall back to podman
		pull = exec.Command("podman", "pull", image)
		pull.Stdout = os.Stdout
		pull.Stderr = os.Stderr
		if err := pull.Run(); err != nil {
			return fmt.Errorf("could not pull image %s: %w", image, err)
		}
	}
	fmt.Printf("Running %s...\n", name)
	run := exec.Command("docker", "run", "--rm", "-i", "--name", "mcpx-"+name, image)
	run.Stdout = os.Stdout
	run.Stderr = os.Stderr
	run.Stdin = os.Stdin
	return run.Run()
}

// Install pulls the image and registers the server in Claude Desktop config.
func Install(name, image string) error {
	fmt.Printf("Pulling %s...\n", image)
	containerCmd := "docker"
	pull := exec.Command(containerCmd, "pull", image)
	pull.Stdout = os.Stdout
	pull.Stderr = os.Stderr
	if err := pull.Run(); err != nil {
		containerCmd = "podman"
		pull = exec.Command(containerCmd, "pull", image)
		pull.Stdout = os.Stdout
		pull.Stderr = os.Stderr
		if err := pull.Run(); err != nil {
			return fmt.Errorf("could not pull image %s: %w", image, err)
		}
	}

	configPath := claudeConfigPath()
	cfg := &ClaudeConfig{MCPServers: map[string]MCPServerEntry{}}

	if data, err := os.ReadFile(configPath); err == nil {
		_ = json.Unmarshal(data, cfg)
	}
	if cfg.MCPServers == nil {
		cfg.MCPServers = map[string]MCPServerEntry{}
	}

	cfg.MCPServers[name] = MCPServerEntry{
		Command: containerCmd,
		Args:    []string{"run", "--rm", "-i", image},
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return err
	}

	fmt.Printf("\nInstalled! Restart Claude Desktop to use '%s'.\n", name)
	fmt.Printf("Config updated: %s\n", configPath)
	return nil
}

// Uninstall removes a server from Claude Desktop config.
func Uninstall(name string) error {
	configPath := claudeConfigPath()
	cfg := &ClaudeConfig{}
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("could not read Claude config: %w", err)
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return err
	}
	delete(cfg.MCPServers, name)
	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath, out, 0644)
}

func claudeConfigPath() string {
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(os.Getenv("HOME"), "Library", "Application Support", "Claude", "claude_desktop_config.json")
	case "windows":
		return filepath.Join(os.Getenv("APPDATA"), "Claude", "claude_desktop_config.json")
	default:
		return filepath.Join(os.Getenv("HOME"), ".config", "Claude", "claude_desktop_config.json")
	}
}
