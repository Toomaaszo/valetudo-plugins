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

var appCatalog = sdk.NewCatalog(map[string]map[string]string{
	"en": {
		"err.method_not_allowed": "method not allowed",
		"msg.action_done":        "Action completed successfully",
	},
	"pl": {
		"err.method_not_allowed": "niedozwolona metoda HTTP",
		"msg.action_done":        "Akcja wykonana pomyślnie",
	},
	"de": {
		"err.method_not_allowed": "Methode nicht erlaubt",
		"msg.action_done":        "Aktion erfolgreich ausgeführt",
	},
	"es": {
		"err.method_not_allowed": "método no permitido",
		"msg.action_done":        "Acción completada correctamente",
	},
	"fr": {
		"err.method_not_allowed": "méthode non autorisée",
		"msg.action_done":        "Action exécutée avec succès",
	},
	"zh": {
		"err.method_not_allowed": "不允许的请求方法",
		"msg.action_done":        "操作已成功执行",
	},
	"ko": {
		"err.method_not_allowed": "허용되지 않는 메서드입니다",
		"msg.action_done":        "작업이 성공적으로 완료되었습니다",
	},
	"ja": {
		"err.method_not_allowed": "許可されていないメソッドです",
		"msg.action_done":        "アクションが正常に完了しました",
	},
})

func (a *App) handleAction(w http.ResponseWriter, r *http.Request) {
	lang := sdk.RequestLang(r)
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, appCatalog.T(lang, "err.method_not_allowed", nil))
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"message": appCatalog.T(lang, "msg.action_done", nil),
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
