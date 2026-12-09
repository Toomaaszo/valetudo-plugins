package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	sdk "valetudo-plugins/sdk/go"
)

type Config struct {
	ExampleOption string `json:"example_option"`
}

type App struct {
	cfg      Config
	valetudo *sdk.ValetudoClient
	mu       sync.Mutex
}

func loadConfig(path string) Config {
	cfg := Config{ExampleOption: "default"}
	if raw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(raw, &cfg)
	}
	return cfg
}

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"plugin": "template-plugin",
	})
}

func (a *App) handleStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	status, _, err := a.valetudo.FetchRobotStatus(ctx, r.Header.Get("Authorization"))
	if err != nil {
		status = "unknown"
	}
	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"robot_status": status,
	})
}

func (a *App) handleAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": "Akcja wykonana pomyślnie",
	})
}

func main() {
	socketPath := flag.String("socket", "/var/run/valetudo-plugins/template-plugin.sock", "Unix socket path")
	valetudoAPI := flag.String("valetudo-api", "http://127.0.0.1:8080", "Valetudo API URL")
	_ = flag.String("plugin-dir", ".", "Plugin directory")
	configPath := flag.String("config", "config.json", "Config JSON path")
	flag.Parse()

	app := &App{
		cfg:      loadConfig(*configPath),
		valetudo: sdk.NewValetudoClient(*valetudoAPI),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", app.handleHealth)
	mux.HandleFunc("/api/status", app.handleStatus)
	mux.HandleFunc("/api/action", app.handleAction)

	if err := sdk.RunPluginUnixServer(*socketPath, mux); err != nil {
		log.Fatalf("template-plugin error: %v", err)
	}
}
