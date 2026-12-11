package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	sdk "valetudo-plugins/sdk/go"
)

type HostConfig struct {
	ListenAddr       string `json:"listen_addr"`
	ValetudoUpstream string `json:"valetudo_upstream"`
	PluginsDir       string `json:"plugins_dir"`
	SDKDir           string `json:"sdk_dir"`
	ManagerUIPath    string `json:"manager_ui_path"`
	StatePath        string `json:"state_path"`
	SocketDir        string `json:"socket_dir"`
	LogDir           string `json:"log_dir"`
}

type BackendSpec struct {
	Type   string   `json:"type"`   // "http-daemon" | "none"
	Binary string   `json:"binary"` // relative to plugin dir
	Args   []string `json:"args"`
}

type PluginLocalizedText struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

type PluginManifest struct {
	ID          string                         `json:"id"`
	Name        string                         `json:"name"`
	Version     string                         `json:"version"`
	Description string                         `json:"description"`
	I18n        map[string]PluginLocalizedText `json:"i18n,omitempty"`
	Enabled     bool                           `json:"enabled"`
	Order       int                            `json:"order"`
	Routes      []string                       `json:"routes"`
	UIScript    string                         `json:"ui_script"`
	Backend     BackendSpec                    `json:"backend"`
}

type PluginStateFile struct {
	Enabled map[string]bool `json:"enabled"`
}

type ManagedPlugin struct {
	Manifest   PluginManifest
	Dir        string
	Enabled    bool
	SocketPath string

	mu        sync.Mutex
	cmd       *exec.Cmd
	running   bool
	lastError string
	proxy     *httputil.ReverseProxy
	stopCh    chan struct{}
}

type PluginStatusDTO struct {
	ID          string                         `json:"id"`
	Name        string                         `json:"name"`
	Version     string                         `json:"version"`
	Description string                         `json:"description"`
	I18n        map[string]PluginLocalizedText `json:"i18n,omitempty"`
	Enabled     bool                           `json:"enabled"`
	Order       int                            `json:"order"`
	Routes      []string                       `json:"routes"`
	HasUI       bool                           `json:"has_ui"`
	BackendType string                         `json:"backend_type"`
	Running     bool                           `json:"running"`
	LastError   string                         `json:"last_error,omitempty"`
}

var hostCatalog = sdk.NewCatalog(map[string]map[string]string{
	"en": {
		"err.backend_unreachable":        "plugin backend is not responding: {error}",
		"err.method_not_allowed":         "method not allowed",
		"err.invalid_request_body":       "invalid request body",
		"err.plugin_not_found":           "plugin not found",
		"err.plugin_disabled":            "plugin is disabled",
		"err.plugin_backend_not_running": "plugin backend is not running",
		"starting.title":                 "Valetudo is starting...",
		"starting.refresh":               "Refreshing in 3 seconds...",
	},
	"pl": {
		"err.backend_unreachable":        "backend pluginu nie odpowiada: {error}",
		"err.method_not_allowed":         "niedozwolona metoda HTTP",
		"err.invalid_request_body":       "nieprawidłowa treść zapytania",
		"err.plugin_not_found":           "nie znaleziono pluginu",
		"err.plugin_disabled":            "plugin jest wyłączony",
		"err.plugin_backend_not_running": "backend pluginu nie jest uruchomiony",
		"starting.title":                 "Valetudo uruchamia się...",
		"starting.refresh":               "Odświeżanie za 3 sekundy...",
	},
	"de": {
		"err.backend_unreachable":        "Plugin-Backend antwortet nicht: {error}",
		"err.method_not_allowed":         "Methode nicht erlaubt",
		"err.invalid_request_body":       "ungültiger Anfrageinhalt",
		"err.plugin_not_found":           "Plugin nicht gefunden",
		"err.plugin_disabled":            "Plugin ist deaktiviert",
		"err.plugin_backend_not_running": "Plugin-Backend läuft nicht",
		"starting.title":                 "Valetudo wird gestartet...",
		"starting.refresh":               "Aktualisierung in 3 Sekunden...",
	},
	"es": {
		"err.backend_unreachable":        "el backend del plugin no responde: {error}",
		"err.method_not_allowed":         "método no permitido",
		"err.invalid_request_body":       "cuerpo de solicitud no válido",
		"err.plugin_not_found":           "plugin no encontrado",
		"err.plugin_disabled":            "el plugin está desactivado",
		"err.plugin_backend_not_running": "el backend del plugin no se está ejecutando",
		"starting.title":                 "Valetudo se está iniciando...",
		"starting.refresh":               "Actualizando en 3 segundos...",
	},
	"fr": {
		"err.backend_unreachable":        "le backend du plugin ne répond pas : {error}",
		"err.method_not_allowed":         "méthode non autorisée",
		"err.invalid_request_body":       "corps de requête invalide",
		"err.plugin_not_found":           "plugin introuvable",
		"err.plugin_disabled":            "le plugin est désactivé",
		"err.plugin_backend_not_running": "le backend du plugin n'est pas en cours d'exécution",
		"starting.title":                 "Valetudo démarre...",
		"starting.refresh":               "Actualisation dans 3 secondes...",
	},
	"zh": {
		"err.backend_unreachable":        "插件后端无响应：{error}",
		"err.method_not_allowed":         "不允许的请求方法",
		"err.invalid_request_body":       "无效的请求体",
		"err.plugin_not_found":           "未找到插件",
		"err.plugin_disabled":            "插件已禁用",
		"err.plugin_backend_not_running": "插件后端未运行",
		"starting.title":                 "Valetudo 正在启动...",
		"starting.refresh":               "3 秒后自动刷新...",
	},
	"ko": {
		"err.backend_unreachable":        "플러그인 백엔드가 응답하지 않습니다: {error}",
		"err.method_not_allowed":         "허용되지 않는 메서드입니다",
		"err.invalid_request_body":       "잘못된 요청 본문입니다",
		"err.plugin_not_found":           "플러그인을 찾을 수 없습니다",
		"err.plugin_disabled":            "플러그인이 비활성화되어 있습니다",
		"err.plugin_backend_not_running": "플러그인 백엔드가 실행 중이 아닙니다",
		"starting.title":                 "Valetudo 시작 중...",
		"starting.refresh":               "3초 후 새로고침됩니다...",
	},
	"ja": {
		"err.backend_unreachable":        "プラグインのバックエンドが応答していません: {error}",
		"err.method_not_allowed":         "許可されていないメソッドです",
		"err.invalid_request_body":       "無効なリクエストボディです",
		"err.plugin_not_found":           "プラグインが見つかりません",
		"err.plugin_disabled":            "プラグインは無効になっています",
		"err.plugin_backend_not_running": "プラグインのバックエンドが実行されていません",
		"starting.title":                 "Valetudo を起動しています...",
		"starting.refresh":               "3秒後に自動更新します...",
	},
})

func resolveManifestText(m PluginManifest, lang string) (string, string) {
	name := m.Name
	desc := m.Description
	if len(m.I18n) > 0 {
		if enLoc, ok := m.I18n[sdk.DefaultLang]; ok {
			if enLoc.Name != "" {
				name = enLoc.Name
			}
			if enLoc.Description != "" {
				desc = enLoc.Description
			}
		}
		if loc, ok := m.I18n[lang]; ok {
			if loc.Name != "" {
				name = loc.Name
			}
			if loc.Description != "" {
				desc = loc.Description
			}
		}
	}
	return name, desc
}

type Host struct {
	cfg      HostConfig
	valetudo *sdk.ValetudoClient
	proxy    *httputil.ReverseProxy

	mu      sync.RWMutex
	plugins []*ManagedPlugin
	byID    map[string]*ManagedPlugin
	state   PluginStateFile
}

func defaultHostConfig() HostConfig {
	return HostConfig{
		ListenAddr:       ":80",
		ValetudoUpstream: "http://127.0.0.1:8080",
		PluginsDir:       "/mnt/data/valetudo-plugins/plugins",
		SDKDir:           "/mnt/data/valetudo-plugins/sdk/ui",
		ManagerUIPath:    "/mnt/data/valetudo-plugins/manager/manager-ui.js",
		StatePath:        "/mnt/data/valetudo-plugins/state.json",
		SocketDir:        "/var/run/valetudo-plugins",
		LogDir:           "/tmp/valetudo-plugins",
	}
}

func loadHostConfig(path string) (HostConfig, error) {
	cfg := defaultHostConfig()
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return cfg, err
	}
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = ":80"
	}
	if cfg.ValetudoUpstream == "" {
		cfg.ValetudoUpstream = "http://127.0.0.1:8080"
	}
	if cfg.PluginsDir == "" {
		cfg.PluginsDir = "/mnt/data/valetudo-plugins/plugins"
	}
	if cfg.SDKDir == "" {
		cfg.SDKDir = "/mnt/data/valetudo-plugins/sdk/ui"
	}
	if cfg.ManagerUIPath == "" {
		cfg.ManagerUIPath = "/mnt/data/valetudo-plugins/manager/manager-ui.js"
	}
	if cfg.StatePath == "" {
		cfg.StatePath = "/mnt/data/valetudo-plugins/state.json"
	}
	if cfg.SocketDir == "" {
		cfg.SocketDir = "/var/run/valetudo-plugins"
	}
	if cfg.LogDir == "" {
		cfg.LogDir = "/tmp/valetudo-plugins"
	}
	return cfg, nil
}

func loadStateFile(path string) PluginStateFile {
	st := PluginStateFile{Enabled: make(map[string]bool)}
	raw, err := os.ReadFile(path)
	if err != nil {
		return st
	}
	if err := json.Unmarshal(raw, &st); err != nil || st.Enabled == nil {
		st.Enabled = make(map[string]bool)
	}
	return st
}

func discoverPluginManifests(pluginsDir string) ([]struct {
	Manifest PluginManifest
	Dir      string
}, error) {
	if err := os.MkdirAll(pluginsDir, 0755); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(pluginsDir)
	if err != nil {
		return nil, err
	}
	results := make([]struct {
		Manifest PluginManifest
		Dir      string
	}, 0)

	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || strings.HasPrefix(e.Name(), "_") {
			continue
		}
		pDir := filepath.Join(pluginsDir, e.Name())
		mPath := filepath.Join(pDir, "plugin.json")
		raw, err := os.ReadFile(mPath)
		if err != nil {
			continue
		}
		var m PluginManifest
		m.Enabled = true
		m.Order = 100
		if err := json.Unmarshal(raw, &m); err != nil {
			log.Printf("skipping invalid plugin manifest %s: %v", mPath, err)
			continue
		}
		if strings.TrimSpace(m.ID) == "" {
			m.ID = e.Name()
		}
		if m.Backend.Type == "" {
			m.Backend.Type = "none"
		}
		results = append(results, struct {
			Manifest PluginManifest
			Dir      string
		}{Manifest: m, Dir: pDir})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Manifest.Order != results[j].Manifest.Order {
			return results[i].Manifest.Order < results[j].Manifest.Order
		}
		return results[i].Manifest.ID < results[j].Manifest.ID
	})
	return results, nil
}

func newUnixProxy(socketPath string) *httputil.ReverseProxy {
	target, _ := url.Parse("http://plugin.local")
	p := httputil.NewSingleHostReverseProxy(target)
	p.FlushInterval = -1
	p.Transport = &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", socketPath)
		},
		ResponseHeaderTimeout: 130 * time.Second,
	}
	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("plugin socket proxy error (%s %s): %v", r.Method, r.URL.Path, err)
		lang := sdk.RequestLang(r)
		sdk.WriteError(w, http.StatusBadGateway, hostCatalog.T(lang, "err.backend_unreachable", sdk.Params{"error": err.Error()}))
	}
	return p
}

func (mp *ManagedPlugin) start(cfg HostConfig) {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	if mp.Manifest.Backend.Type != "http-daemon" || mp.Manifest.Backend.Binary == "" {
		mp.running = false
		mp.lastError = ""
		return
	}
	if mp.stopCh != nil {
		return // already supervised
	}

	binPath := filepath.Join(mp.Dir, mp.Manifest.Backend.Binary)
	if _, err := os.Stat(binPath); err != nil {
		mp.lastError = fmt.Sprintf("missing binary %s", mp.Manifest.Backend.Binary)
		return
	}

	_ = os.MkdirAll(cfg.SocketDir, 0755)
	_ = os.MkdirAll(cfg.LogDir, 0755)

	stopCh := make(chan struct{})
	mp.stopCh = stopCh
	mp.proxy = newUnixProxy(mp.SocketPath)
	mp.lastError = ""

	go mp.superviseLoop(cfg, binPath, stopCh)
}

func (mp *ManagedPlugin) superviseLoop(cfg HostConfig, binPath string, stopCh chan struct{}) {
	backoff := 1 * time.Second
	for {
		select {
		case <-stopCh:
			return
		default:
		}

		args := []string{
			"-socket", mp.SocketPath,
			"-valetudo-api", cfg.ValetudoUpstream,
			"-plugin-dir", mp.Dir,
		}
		for _, a := range mp.Manifest.Backend.Args {
			if a == "config.json" {
				args = append(args, filepath.Join(mp.Dir, "config.json"))
			} else {
				args = append(args, a)
			}
		}

		logPath := filepath.Join(cfg.LogDir, mp.Manifest.ID+".log")
		logFile, _ := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)

		cmd := exec.Command(binPath, args...)
		cmd.Dir = mp.Dir
		if logFile != nil {
			cmd.Stdout = logFile
			cmd.Stderr = logFile
		}

		startedAt := time.Now()
		err := cmd.Start()
		if err != nil {
			if logFile != nil {
				_ = logFile.Close()
			}
			mp.mu.Lock()
			mp.running = false
			mp.lastError = err.Error()
			mp.mu.Unlock()
			log.Printf("failed to start plugin %s: %v", mp.Manifest.ID, err)
		} else {
			mp.mu.Lock()
			mp.cmd = cmd
			mp.running = true
			mp.lastError = ""
			mp.mu.Unlock()
			log.Printf("started plugin %s (pid=%d, socket=%s)", mp.Manifest.ID, cmd.Process.Pid, mp.SocketPath)

			waitErr := cmd.Wait()
			if logFile != nil {
				_ = logFile.Close()
			}

			mp.mu.Lock()
			mp.cmd = nil
			mp.running = false
			if waitErr != nil {
				mp.lastError = waitErr.Error()
			}
			mp.mu.Unlock()

			if time.Since(startedAt) > 15*time.Second {
				backoff = 1 * time.Second
			}
		}

		select {
		case <-stopCh:
			return
		case <-time.After(backoff):
			if backoff < 15*time.Second {
				backoff *= 2
			}
		}
	}
}

func (mp *ManagedPlugin) stop() {
	mp.mu.Lock()
	stopCh := mp.stopCh
	cmd := mp.cmd
	mp.stopCh = nil
	mp.running = false
	mp.mu.Unlock()

	if stopCh != nil {
		close(stopCh)
	}
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		done := make(chan struct{})
		go func() {
			_, _ = cmd.Process.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			_ = cmd.Process.Kill()
		}
	}
	if mp.SocketPath != "" {
		_ = os.Remove(mp.SocketPath)
	}
}

func newHost(cfg HostConfig) (*Host, error) {
	upURL, err := url.Parse(cfg.ValetudoUpstream)
	if err != nil {
		return nil, fmt.Errorf("invalid valetudo_upstream: %w", err)
	}

	h := &Host{
		cfg:      cfg,
		valetudo: sdk.NewValetudoClient(cfg.ValetudoUpstream),
		byID:     make(map[string]*ManagedPlugin),
		state:    loadStateFile(cfg.StatePath),
	}

	proxy := httputil.NewSingleHostReverseProxy(upURL)
	proxy.FlushInterval = -1

	origDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		origDirector(req)
		req.Host = upURL.Host
		if isHTMLRoute(req.URL.Path) {
			req.Header.Set("Accept-Encoding", "identity")
			req.Header.Del("If-None-Match")
			req.Header.Del("If-Modified-Since")
		}
	}

	proxy.ModifyResponse = func(resp *http.Response) error {
		if resp.StatusCode != http.StatusOK {
			return nil
		}
		ct := strings.ToLower(resp.Header.Get("Content-Type"))
		if !strings.Contains(ct, "text/html") {
			return nil
		}
		if resp.Request == nil || !isHTMLRoute(resp.Request.URL.Path) {
			return nil
		}

		body, err := readPossiblyGzipped(resp)
		if err != nil {
			return err
		}

		body = h.injectAssets(body)
		resp.Header.Del("Content-Encoding")
		resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
		resp.Header.Set("Cache-Control", "no-store")
		resp.ContentLength = int64(len(body))
		resp.Body = io.NopCloser(bytes.NewReader(body))
		return nil
	}

	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Printf("upstream error (%s %s): %v", r.Method, r.URL.Path, err)
		lang := sdk.RequestLang(r)
		title := html.EscapeString(hostCatalog.T(lang, "starting.title", nil))
		refresh := html.EscapeString(hostCatalog.T(lang, "starting.refresh", nil))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = fmt.Fprintf(w, `<!doctype html><html lang="%s"><head><meta charset="utf-8"><meta http-equiv="refresh" content="3"><title>%s</title></head><body style="font-family:sans-serif;background:#121212;color:#eee;padding:2rem;"><h2>%s</h2><p>%s</p></body></html>`, lang, title, title, refresh)
	}

	h.proxy = proxy
	return h, nil
}

func (h *Host) injectAssets(body []byte) []byte {
	var tags strings.Builder
	if !bytes.Contains(body, []byte("/plugins-sdk/sdk.css")) {
		tags.WriteString(`<link rel="stylesheet" href="/plugins-sdk/sdk.css">`)
	}
	if !bytes.Contains(body, []byte("/plugins-sdk/sdk.js")) {
		tags.WriteString(`<script defer="defer" src="/plugins-sdk/sdk.js"></script>`)
	}
	if !bytes.Contains(body, []byte("/plugins-manager/ui.js")) {
		tags.WriteString(`<script defer="defer" src="/plugins-manager/ui.js"></script>`)
	}

	h.mu.RLock()
	for _, mp := range h.plugins {
		if !mp.Enabled || strings.TrimSpace(mp.Manifest.UIScript) == "" {
			continue
		}
		src := fmt.Sprintf("/plugins/%s/ui.js", mp.Manifest.ID)
		if !bytes.Contains(body, []byte(src)) {
			tags.WriteString(fmt.Sprintf(`<script defer="defer" src="%s"></script>`, src))
		}
	}
	h.mu.RUnlock()

	injected := tags.String()
	if injected == "" {
		return body
	}
	idx := bytes.LastIndex(bytes.ToLower(body), []byte("</body>"))
	if idx == -1 {
		return append(body, []byte(injected)...)
	}
	var buf bytes.Buffer
	buf.Write(body[:idx])
	buf.WriteString(injected)
	buf.Write(body[idx:])
	return buf.Bytes()
}

func (h *Host) reloadPlugins() error {
	discovered, err := discoverPluginManifests(h.cfg.PluginsDir)
	if err != nil {
		return err
	}

	h.mu.Lock()
	oldByID := h.byID
	newList := make([]*ManagedPlugin, 0, len(discovered))
	newByID := make(map[string]*ManagedPlugin, len(discovered))

	for _, item := range discovered {
		id := item.Manifest.ID
		enabled := item.Manifest.Enabled
		if override, ok := h.state.Enabled[id]; ok {
			enabled = override
		}

		if prev, ok := oldByID[id]; ok {
			delete(oldByID, id)
			prev.Manifest = item.Manifest
			prev.Dir = item.Dir
			wasEnabled := prev.Enabled
			prev.Enabled = enabled
			if enabled && !wasEnabled {
				prev.start(h.cfg)
			} else if !enabled && wasEnabled {
				prev.stop()
			}
			newList = append(newList, prev)
			newByID[id] = prev
			continue
		}

		mp := &ManagedPlugin{
			Manifest:   item.Manifest,
			Dir:        item.Dir,
			Enabled:    enabled,
			SocketPath: filepath.Join(h.cfg.SocketDir, id+".sock"),
		}
		if enabled {
			mp.start(h.cfg)
		}
		newList = append(newList, mp)
		newByID[id] = mp
	}

	h.plugins = newList
	h.byID = newByID
	h.mu.Unlock()

	for _, removed := range oldByID {
		removed.stop()
	}
	return nil
}

func (h *Host) stopAllPlugins() {
	h.mu.RLock()
	list := append([]*ManagedPlugin(nil), h.plugins...)
	h.mu.RUnlock()
	for _, mp := range list {
		mp.stop()
	}
}

func (h *Host) listPluginStatuses(lang string) []PluginStatusDTO {
	h.mu.RLock()
	defer h.mu.RUnlock()

	out := make([]PluginStatusDTO, 0, len(h.plugins))
	for _, mp := range h.plugins {
		mp.mu.Lock()
		running := mp.running
		lastErr := mp.lastError
		mp.mu.Unlock()
		if mp.Manifest.Backend.Type == "none" {
			running = mp.Enabled
		}
		name, desc := resolveManifestText(mp.Manifest, lang)
		out = append(out, PluginStatusDTO{
			ID:          mp.Manifest.ID,
			Name:        name,
			Version:     mp.Manifest.Version,
			Description: desc,
			I18n:        mp.Manifest.I18n,
			Enabled:     mp.Enabled,
			Order:       mp.Manifest.Order,
			Routes:      mp.Manifest.Routes,
			HasUI:       strings.TrimSpace(mp.Manifest.UIScript) != "",
			BackendType: mp.Manifest.Backend.Type,
			Running:     running,
			LastError:   lastErr,
		})
	}
	return out
}

func serveStaticFile(w http.ResponseWriter, r *http.Request, fullPath, contentType string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(data)
	}
}

func (h *Host) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path

	switch p {
	case "/plugins-sdk/sdk.css":
		serveStaticFile(w, r, filepath.Join(h.cfg.SDKDir, "sdk.css"), "text/css; charset=utf-8")
		return
	case "/plugins-sdk/sdk.js":
		serveStaticFile(w, r, filepath.Join(h.cfg.SDKDir, "sdk.js"), "application/javascript; charset=utf-8")
		return
	case "/plugins-manager/ui.js":
		serveStaticFile(w, r, h.cfg.ManagerUIPath, "application/javascript; charset=utf-8")
		return
	case "/plugins-manager/api/health":
		if !h.valetudo.CheckAuth(w, r) {
			return
		}
		lang := sdk.RequestLang(r)
		sdk.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":                true,
			"listen_addr":       h.cfg.ListenAddr,
			"valetudo_upstream": h.cfg.ValetudoUpstream,
			"plugins":           h.listPluginStatuses(lang),
		})
		return
	case "/plugins-manager/api/plugins":
		lang := sdk.RequestLang(r)
		if r.Method != http.MethodGet {
			sdk.WriteError(w, http.StatusMethodNotAllowed, hostCatalog.T(lang, "err.method_not_allowed", nil))
			return
		}
		if !h.valetudo.CheckAuth(w, r) {
			return
		}
		sdk.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"plugins": h.listPluginStatuses(lang),
		})
		return
	case "/plugins-manager/api/plugins/toggle":
		lang := sdk.RequestLang(r)
		if r.Method != http.MethodPost {
			sdk.WriteError(w, http.StatusMethodNotAllowed, hostCatalog.T(lang, "err.method_not_allowed", nil))
			return
		}
		if !h.valetudo.CheckAuth(w, r) {
			return
		}
		var body struct {
			ID      string `json:"id"`
			Enabled bool   `json:"enabled"`
		}
		if err := sdk.DecodeJSONLimit(r, &body, 4096); err != nil || strings.TrimSpace(body.ID) == "" {
			sdk.WriteError(w, http.StatusBadRequest, hostCatalog.T(lang, "err.invalid_request_body", nil))
			return
		}
		h.mu.Lock()
		mp, ok := h.byID[body.ID]
		if !ok {
			h.mu.Unlock()
			sdk.WriteError(w, http.StatusNotFound, hostCatalog.T(lang, "err.plugin_not_found", nil))
			return
		}
		mp.Enabled = body.Enabled
		h.state.Enabled[body.ID] = body.Enabled
		_ = os.MkdirAll(filepath.Dir(h.cfg.StatePath), 0755)
		saveErr := sdk.WriteJSONFileAtomic(h.cfg.StatePath, h.state)
		h.mu.Unlock()

		if body.Enabled {
			mp.start(h.cfg)
		} else {
			mp.stop()
		}
		if saveErr != nil {
			sdk.WriteError(w, http.StatusInternalServerError, saveErr.Error())
			return
		}
		sdk.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"id":      body.ID,
			"enabled": body.Enabled,
			"plugins": h.listPluginStatuses(lang),
		})
		return
	case "/plugins-manager/api/plugins/reload":
		lang := sdk.RequestLang(r)
		if r.Method != http.MethodPost {
			sdk.WriteError(w, http.StatusMethodNotAllowed, hostCatalog.T(lang, "err.method_not_allowed", nil))
			return
		}
		if !h.valetudo.CheckAuth(w, r) {
			return
		}
		if err := h.reloadPlugins(); err != nil {
			sdk.WriteError(w, http.StatusInternalServerError, err.Error())
			return
		}
		sdk.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"plugins": h.listPluginStatuses(lang),
		})
		return
	}

	// Dynamic per-plugin routes: /plugins/<id>/ui.js and /plugins/<id>/api/...
	if strings.HasPrefix(p, "/plugins/") {
		rest := strings.TrimPrefix(p, "/plugins/")
		parts := strings.SplitN(rest, "/", 2)
		if len(parts) == 2 {
			pluginID := parts[0]
			subPath := "/" + parts[1]
			lang := sdk.RequestLang(r)

			h.mu.RLock()
			mp, ok := h.byID[pluginID]
			h.mu.RUnlock()

			if !ok {
				sdk.WriteError(w, http.StatusNotFound, hostCatalog.T(lang, "err.plugin_not_found", nil))
				return
			}
			if !mp.Enabled {
				sdk.WriteError(w, http.StatusServiceUnavailable, hostCatalog.T(lang, "err.plugin_disabled", nil))
				return
			}
			if subPath == "/ui.js" {
				if strings.TrimSpace(mp.Manifest.UIScript) == "" {
					http.Error(w, "Not Found", http.StatusNotFound)
					return
				}
				serveStaticFile(w, r, filepath.Join(mp.Dir, mp.Manifest.UIScript), "application/javascript; charset=utf-8")
				return
			}
			if strings.HasPrefix(subPath, "/api/") || subPath == "/api" {
				if !h.valetudo.CheckAuth(w, r) {
					return
				}
				mp.mu.Lock()
				px := mp.proxy
				mp.mu.Unlock()
				if px == nil {
					sdk.WriteError(w, http.StatusServiceUnavailable, hostCatalog.T(lang, "err.plugin_backend_not_running", nil))
					return
				}
				r2 := r.Clone(r.Context())
				r2.URL.Path = subPath
				r2.URL.RawPath = ""
				px.ServeHTTP(w, r2)
				return
			}
		}
	}

	h.proxy.ServeHTTP(w, r)
}

func isHTMLRoute(p string) bool {
	return p == "/" || p == "/index.html"
}

func readPossiblyGzipped(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	if strings.EqualFold(resp.Header.Get("Content-Encoding"), "gzip") {
		gz, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, err
		}
		defer gz.Close()
		return io.ReadAll(gz)
	}
	return io.ReadAll(resp.Body)
}

func main() {
	configPath := flag.String("config", "/mnt/data/valetudo-plugins/manager/config.json", "Path to host config JSON")
	findPortFlag := flag.Bool("find-free-port", false, "Find and print a free TCP port")
	portStart := flag.Int("start", 8080, "Start port for -find-free-port")
	portEnd := flag.Int("end", 8199, "End port for -find-free-port")
	portExclude := flag.String("exclude", "", "Comma-separated ports to skip")
	getValetudoPort := flag.String("get-valetudo-port", "", "Print webserver.port from Valetudo config JSON")
	patchValetudo := flag.String("patch-valetudo-config", "", "Patch Valetudo config JSON webserver port")
	patchPort := flag.Int("port", 8080, "Port to set in Valetudo config")
	patchListen := flag.String("patch-host-listen", "", "Patch host config JSON listen_addr")
	listenVal := flag.String("listen", ":80", "Listen addr to set")
	patchUpstream := flag.String("patch-host-upstream", "", "Patch host config JSON valetudo_upstream")
	upstreamVal := flag.String("upstream", "", "Valetudo upstream URL to set")
	flag.Parse()

	if *findPortFlag {
		p, err := sdk.FindFreePort(*portStart, *portEnd, *portExclude)
		if err != nil {
			log.Fatalf("%v", err)
		}
		fmt.Printf("%d\n", p)
		return
	}

	if *getValetudoPort != "" {
		raw, err := os.ReadFile(*getValetudoPort)
		if err != nil {
			log.Fatalf("read %s: %v", *getValetudoPort, err)
		}
		var doc map[string]any
		if err := json.Unmarshal(raw, &doc); err != nil {
			log.Fatalf("parse %s: %v", *getValetudoPort, err)
		}
		port := 80
		if ws, ok := doc["webserver"].(map[string]any); ok && ws != nil {
			if pv, ok := ws["port"].(float64); ok && pv > 0 {
				port = int(pv)
			}
		}
		fmt.Printf("%d\n", port)
		return
	}

	if *patchValetudo != "" {
		err := sdk.PatchJSONField(*patchValetudo, func(doc map[string]any) {
			ws, ok := doc["webserver"].(map[string]any)
			if !ok || ws == nil {
				ws = make(map[string]any)
			}
			ws["enabled"] = true
			ws["port"] = *patchPort
			doc["webserver"] = ws
		})
		if err != nil {
			log.Fatalf("patch valetudo config failed: %v", err)
		}
		fmt.Printf("Patched %s: webserver.port=%d\n", *patchValetudo, *patchPort)
		return
	}

	if *patchListen != "" {
		err := sdk.PatchJSONField(*patchListen, func(doc map[string]any) {
			doc["listen_addr"] = *listenVal
		})
		if err != nil {
			log.Fatalf("patch listen_addr failed: %v", err)
		}
		fmt.Printf("Patched %s: listen_addr=%s\n", *patchListen, *listenVal)
		return
	}

	if *patchUpstream != "" {
		if *upstreamVal == "" {
			log.Fatalf("missing -upstream value")
		}
		err := sdk.PatchJSONField(*patchUpstream, func(doc map[string]any) {
			doc["valetudo_upstream"] = *upstreamVal
		})
		if err != nil {
			log.Fatalf("patch valetudo_upstream failed: %v", err)
		}
		fmt.Printf("Patched %s: valetudo_upstream=%s\n", *patchUpstream, *upstreamVal)
		return
	}

	cfg, err := loadHostConfig(*configPath)
	if err != nil {
		log.Fatalf("failed to load host config %s: %v", *configPath, err)
	}

	host, err := newHost(cfg)
	if err != nil {
		log.Fatalf("failed to initialize plugin host: %v", err)
	}
	if err := host.reloadPlugins(); err != nil {
		log.Printf("warning: initial plugin discovery error: %v", err)
	}

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           host,
		ReadHeaderTimeout: 10 * time.Second,
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigCh
		log.Printf("received signal %v, stopping plugins and HTTP server...", sig)
		host.stopAllPlugins()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	log.Printf("valetudo-plugin-host listening on %s -> Valetudo %s (plugins_dir=%s)",
		cfg.ListenAddr, cfg.ValetudoUpstream, cfg.PluginsDir)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		host.stopAllPlugins()
		log.Fatalf("server error: %v", err)
	}
}
