package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	sdk "valetudo-plugins/sdk/go"
)

type Config struct {
	RockroboDir    string   `json:"rockrobo_dir"`
	BackupDir      string   `json:"backup_dir"`
	BackupPrefix   string   `json:"backup_prefix"`
	FilesPatterns  []string `json:"files_patterns"`
	RebootDelaySec int      `json:"reboot_delay_sec"`
}

type BackupItem struct {
	Filename  string `json:"filename"`
	Date      string `json:"date"`
	Timestamp string `json:"timestamp"`
	Size      int64  `json:"size"`
	sortKey   int64
}

type App struct {
	cfg Config
	mu  sync.Mutex
}

var dateFilenameRe = regexp.MustCompile(`(\d{4})(\d{2})(\d{2})-(\d{2})(\d{2})(?:(\d{2}))?`)

var defaultFullMapPatterns = []string{
	"last_map",
	"user_map*",
	"PersistData*",
	"appproxy.map",
	"ChargerPos.data",
	"StartPos.data",
	"slam_info.cfg",
	"Rotater.cfg",
	"robot.db",
}

var appCatalog = sdk.NewCatalog(map[string]map[string]string{
	"en": {
		"err.method_not_allowed": "method not allowed",
		"err.read_backup_dir":    "failed to read backup directory: {error}",
		"err.create_backup":      "failed to create backup: {error}",
		"err.invalid_json":       "invalid JSON",
		"err.restore_backup":     "failed to restore backup: {error}",
	},
	"pl": {
		"err.method_not_allowed": "niedozwolona metoda HTTP",
		"err.read_backup_dir":    "nie udało się odczytać katalogu kopii: {error}",
		"err.create_backup":      "błąd tworzenia kopii: {error}",
		"err.invalid_json":       "nieprawidłowy JSON",
		"err.restore_backup":     "błąd przywracania kopii: {error}",
	},
	"de": {
		"err.method_not_allowed": "Methode nicht erlaubt",
		"err.read_backup_dir":    "Sicherungsverzeichnis konnte nicht gelesen werden: {error}",
		"err.create_backup":      "Fehler beim Erstellen der Sicherung: {error}",
		"err.invalid_json":       "ungültiges JSON",
		"err.restore_backup":     "Fehler beim Wiederherstellen der Sicherung: {error}",
	},
	"es": {
		"err.method_not_allowed": "método no permitido",
		"err.read_backup_dir":    "no se pudo leer el directorio de copias: {error}",
		"err.create_backup":      "error al crear la copia de seguridad: {error}",
		"err.invalid_json":       "JSON no válido",
		"err.restore_backup":     "error al restaurar la copia de seguridad: {error}",
	},
	"fr": {
		"err.method_not_allowed": "méthode non autorisée",
		"err.read_backup_dir":    "impossible de lire le répertoire des sauvegardes : {error}",
		"err.create_backup":      "échec de la création de la sauvegarde : {error}",
		"err.invalid_json":       "JSON invalide",
		"err.restore_backup":     "échec de la restauration de la sauvegarde : {error}",
	},
	"zh": {
		"err.method_not_allowed": "不允许的请求方法",
		"err.read_backup_dir":    "读取备份目录失败：{error}",
		"err.create_backup":      "创建备份失败：{error}",
		"err.invalid_json":       "无效的 JSON",
		"err.restore_backup":     "恢复备份失败：{error}",
	},
	"ko": {
		"err.method_not_allowed": "허용되지 않는 메서드입니다",
		"err.read_backup_dir":    "백업 디렉터리를 읽지 못했습니다: {error}",
		"err.create_backup":      "백업 생성 실패: {error}",
		"err.invalid_json":       "잘못된 JSON입니다",
		"err.restore_backup":     "백업 복원 실패: {error}",
	},
	"ja": {
		"err.method_not_allowed": "許可されていないメソッドです",
		"err.read_backup_dir":    "バックアップディレクトリの読み取りに失敗しました: {error}",
		"err.create_backup":      "バックアップの作成に失敗しました: {error}",
		"err.invalid_json":       "無効な JSON です",
		"err.restore_backup":     "バックアップの復元に失敗しました: {error}",
	},
})

func loadConfig(path string) Config {
	cfg := Config{
		RockroboDir:    "/mnt/data/rockrobo",
		BackupDir:      "/mnt/data/valetudo-plugins/data/map-backup/backups",
		BackupPrefix:   "map_",
		FilesPatterns:  defaultFullMapPatterns,
		RebootDelaySec: 1,
	}
	if raw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(raw, &cfg)
	}
	if len(cfg.FilesPatterns) == 0 {
		cfg.FilesPatterns = defaultFullMapPatterns
	}
	if cfg.RebootDelaySec <= 0 {
		cfg.RebootDelaySec = 1
	}
	return cfg
}

func parseDateFromName(name string, fallback time.Time) (string, string, int64) {
	m := dateFilenameRe.FindStringSubmatch(name)
	if len(m) >= 6 {
		year, _ := strconv.Atoi(m[1])
		month, _ := strconv.Atoi(m[2])
		day, _ := strconv.Atoi(m[3])
		hour, _ := strconv.Atoi(m[4])
		min, _ := strconv.Atoi(m[5])
		sec := 0
		hasSec := false
		if len(m) >= 7 && m[6] != "" {
			sec, _ = strconv.Atoi(m[6])
			hasSec = true
		}
		t := time.Date(year, time.Month(month), day, hour, min, sec, 0, time.Local)
		if t.Year() == year && int(t.Month()) == month && t.Day() == day {
			if hasSec {
				return t.Format("2006-01-02 15:04:05"), t.Format("2006-01-02T15:04:05"), t.Unix()
			}
			return t.Format("2006-01-02 15:04"), t.Format("2006-01-02T15:04:05"), t.Unix()
		}
	}
	return fallback.Format("2006-01-02 15:04:05"), fallback.Format("2006-01-02T15:04:05"), fallback.Unix()
}

func (a *App) listBackups() ([]BackupItem, error) {
	if err := os.MkdirAll(a.cfg.BackupDir, 0755); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(a.cfg.BackupDir)
	if err != nil {
		return nil, err
	}
	items := make([]BackupItem, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".tar.gz") {
			continue
		}
		if a.cfg.BackupPrefix != "" && !strings.HasPrefix(name, a.cfg.BackupPrefix) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		displayDate, isoTS, sortKey := parseDateFromName(name, info.ModTime())
		items = append(items, BackupItem{
			Filename:  name,
			Date:      displayDate,
			Timestamp: isoTS,
			Size:      info.Size(),
			sortKey:   sortKey,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].sortKey != items[j].sortKey {
			return items[i].sortKey > items[j].sortKey
		}
		return items[i].Filename > items[j].Filename
	})
	return items, nil
}

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"plugin":       "map-backup",
		"rockrobo_dir": a.cfg.RockroboDir,
		"backup_dir":   a.cfg.BackupDir,
	})
}

func (a *App) handleBackups(w http.ResponseWriter, r *http.Request) {
	lang := sdk.RequestLang(r)
	switch r.Method {
	case http.MethodGet:
		items, err := a.listBackups()
		if err != nil {
			sdk.WriteError(w, http.StatusInternalServerError, appCatalog.T(lang, "err.read_backup_dir", sdk.Params{"error": err}))
			return
		}
		sdk.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":         true,
			"backup_dir": a.cfg.BackupDir,
			"backups":    items,
		})
	case http.MethodDelete:
		a.handleDelete(w, r)
	default:
		sdk.WriteError(w, http.StatusMethodNotAllowed, appCatalog.T(lang, "err.method_not_allowed", nil))
	}
}

func (a *App) handleCreate(w http.ResponseWriter, r *http.Request) {
	lang := sdk.RequestLang(r)
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, appCatalog.T(lang, "err.method_not_allowed", nil))
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	now := time.Now()
	name := fmt.Sprintf("%s%s.tar.gz", a.cfg.BackupPrefix, now.Format("20060102-1504"))
	archivePath := filepath.Join(a.cfg.BackupDir, name)
	if _, err := os.Stat(archivePath); err == nil {
		name = fmt.Sprintf("%s%s.tar.gz", a.cfg.BackupPrefix, now.Format("20060102-150405"))
		archivePath = filepath.Join(a.cfg.BackupDir, name)
	}

	files, err := sdk.BackupRockroboFiles(ctx, a.cfg.RockroboDir, archivePath, a.cfg.FilesPatterns)
	if err != nil {
		sdk.WriteError(w, http.StatusInternalServerError, appCatalog.T(lang, "err.create_backup", sdk.Params{"error": err}))
		return
	}

	items, _ := a.listBackups()
	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"filename": name,
		"files":    files,
		"backups":  items,
	})
}

func (a *App) handleRestore(w http.ResponseWriter, r *http.Request) {
	lang := sdk.RequestLang(r)
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, appCatalog.T(lang, "err.method_not_allowed", nil))
		return
	}
	var body struct {
		Filename string `json:"filename"`
	}
	if err := sdk.DecodeJSONLimit(r, &body, 4096); err != nil {
		sdk.WriteError(w, http.StatusBadRequest, appCatalog.T(lang, "err.invalid_json", nil))
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	full, err := sdk.ValidateSafeFileInDir(a.cfg.BackupDir, body.Filename, a.cfg.BackupPrefix, ".tar.gz")
	if err != nil {
		sdk.WriteError(w, http.StatusBadRequest, sdk.LocalizeError(lang, err))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	if err := sdk.RestoreRockroboArchive(ctx, a.cfg.RockroboDir, full, a.cfg.RebootDelaySec); err != nil {
		sdk.WriteError(w, http.StatusInternalServerError, appCatalog.T(lang, "err.restore_backup", sdk.Params{"error": err}))
		return
	}

	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"filename":  filepath.Base(full),
		"rebooting": true,
	})
}

func (a *App) handleDelete(w http.ResponseWriter, r *http.Request) {
	lang := sdk.RequestLang(r)
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		sdk.WriteError(w, http.StatusMethodNotAllowed, appCatalog.T(lang, "err.method_not_allowed", nil))
		return
	}
	filename := r.URL.Query().Get("filename")
	if filename == "" {
		var body struct {
			Filename string `json:"filename"`
		}
		_ = sdk.DecodeJSONLimit(r, &body, 4096)
		filename = body.Filename
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	full, err := sdk.ValidateSafeFileInDir(a.cfg.BackupDir, filename, a.cfg.BackupPrefix, ".tar.gz")
	if err != nil {
		sdk.WriteError(w, http.StatusBadRequest, sdk.LocalizeError(lang, err))
		return
	}
	if err := os.Remove(full); err != nil {
		sdk.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	items, _ := a.listBackups()
	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"deleted": filepath.Base(full),
		"backups": items,
	})
}

func main() {
	socketPath := flag.String("socket", "/var/run/valetudo-plugins/map-backup.sock", "Unix socket path")
	_ = flag.String("valetudo-api", "http://127.0.0.1:8080", "Valetudo API URL")
	_ = flag.String("plugin-dir", ".", "Plugin directory")
	configPath := flag.String("config", "config.json", "Config JSON path")
	flag.Parse()

	cfg := loadConfig(*configPath)
	_ = os.MkdirAll(cfg.BackupDir, 0755)

	app := &App{cfg: cfg}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", app.handleHealth)
	mux.HandleFunc("/api/backups", app.handleBackups)
	mux.HandleFunc("/api/backups/delete", app.handleDelete)
	mux.HandleFunc("/api/backup", app.handleCreate)
	mux.HandleFunc("/api/restore", app.handleRestore)

	if err := sdk.RunPluginUnixServer(*socketPath, mux); err != nil {
		log.Fatalf("map-backup-plugin error: %v", err)
	}
}
