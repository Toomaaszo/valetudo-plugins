package sdk

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

// DefaultLang is the fallback language when the browser language is unsupported.
const DefaultLang = "en"

// SupportedLangs lists all built-in UI and backend languages.
var SupportedLangs = []string{"en", "pl", "de", "es", "fr", "zh", "ko", "ja"}

// Params holds named placeholder values for translation templates (e.g. "{name}").
type Params map[string]any

// FormatTemplate substitutes "{key}" placeholders in tpl using values from params
// in a single pass (preventing recursive substitution if parameter values contain braces).
func FormatTemplate(tpl string, params Params) string {
	if len(params) == 0 || !strings.Contains(tpl, "{") {
		return tpl
	}
	var sb strings.Builder
	sb.Grow(len(tpl) + 16)

	n := len(tpl)
	i := 0
	for i < n {
		openIdx := strings.IndexByte(tpl[i:], '{')
		if openIdx < 0 {
			sb.WriteString(tpl[i:])
			break
		}
		openPos := i + openIdx
		sb.WriteString(tpl[i:openPos])

		closeOff := strings.IndexByte(tpl[openPos+1:], '}')
		if closeOff < 0 {
			sb.WriteString(tpl[openPos:])
			break
		}
		closePos := openPos + 1 + closeOff
		key := tpl[openPos+1 : closePos]
		if isPlaceholderKey(key) {
			if val, ok := params[key]; ok {
				sb.WriteString(fmt.Sprint(val))
				i = closePos + 1
				continue
			}
		}
		sb.WriteByte('{')
		i = openPos + 1
	}
	return sb.String()
}

func isPlaceholderKey(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		isAlphaNum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_'
		if !isAlphaNum {
			return false
		}
	}
	return true
}

type langCandidate struct {
	tag   string
	q     float64
	order int
}

// ResolveLang parses an HTTP Accept-Language header (or single language tag)
// against SupportedLangs and returns the best supported language code,
// falling back to DefaultLang ("en").
func ResolveLang(acceptLanguage string) string {
	return ResolveLangFrom(acceptLanguage, SupportedLangs)
}

// ResolveLangFrom resolves an Accept-Language header against a custom list of supported codes,
// falling back to DefaultLang ("en").
func ResolveLangFrom(acceptLanguage string, supported []string) string {
	if strings.TrimSpace(acceptLanguage) == "" || len(supported) == 0 {
		return DefaultLang
	}

	canonical := make(map[string]string, len(supported))
	for _, code := range supported {
		norm := normalizeLangTag(code)
		if norm != "" {
			canonical[norm] = code
		}
	}

	parts := strings.Split(acceptLanguage, ",")
	candidates := make([]langCandidate, 0, len(parts))
	for idx, raw := range parts {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		segments := strings.Split(raw, ";")
		tag := normalizeLangTag(segments[0])
		if tag == "" {
			continue
		}
		q := 1.0
		valid := true
		for _, seg := range segments[1:] {
			seg = strings.TrimSpace(seg)
			if strings.HasPrefix(seg, "q=") || strings.HasPrefix(seg, "Q=") {
				parsed, err := strconv.ParseFloat(strings.TrimSpace(seg[2:]), 64)
				if err != nil || parsed <= 0 || parsed > 1 {
					valid = false
					break
				}
				q = parsed
			}
		}
		if !valid {
			continue
		}
		candidates = append(candidates, langCandidate{tag: tag, q: q, order: idx})
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].q > candidates[j].q
	})

	for _, cand := range candidates {
		if cand.tag == "*" {
			continue
		}
		if code, ok := canonical[cand.tag]; ok {
			return code
		}
		primary := cand.tag
		if dash := strings.IndexByte(primary, '-'); dash > 0 {
			primary = primary[:dash]
		}
		if code, ok := canonical[primary]; ok {
			return code
		}
	}

	return DefaultLang
}

func normalizeLangTag(tag string) string {
	t := strings.ToLower(strings.TrimSpace(tag))
	return strings.ReplaceAll(t, "_", "-")
}

// RequestLang extracts the preferred supported language from r's Accept-Language header,
// falling back to DefaultLang ("en").
func RequestLang(r *http.Request) string {
	if r == nil {
		return DefaultLang
	}
	return ResolveLang(r.Header.Get("Accept-Language"))
}

// Catalog stores localized message templates grouped by language code (lang -> key -> template).
type Catalog struct {
	translations map[string]map[string]string
	supported    []string
}

// NewCatalog creates a translation catalog from a map of lang -> key -> template.
func NewCatalog(translations map[string]map[string]string) *Catalog {
	langs := make([]string, 0, len(translations))
	for l := range translations {
		langs = append(langs, l)
	}
	sort.Strings(langs)
	return &Catalog{
		translations: translations,
		supported:    langs,
	}
}

// Translations returns the underlying map (useful for completeness tests).
func (c *Catalog) Translations() map[string]map[string]string {
	return c.translations
}

// T formats the localized string for lang and key, falling back to DefaultLang ("en") and then key.
func (c *Catalog) T(lang, key string, params Params) string {
	if c == nil || c.translations == nil {
		return FormatTemplate(key, params)
	}
	resolved := lang
	if _, ok := c.translations[resolved]; !ok {
		resolved = ResolveLangFrom(lang, c.supported)
	}

	var tpl string
	if dict, ok := c.translations[resolved]; ok {
		tpl = dict[key]
	}
	if tpl == "" {
		if enDict, ok := c.translations[DefaultLang]; ok {
			tpl = enDict[key]
		}
	}
	if tpl == "" {
		tpl = key
	}

	if len(params) == 0 {
		return tpl
	}
	localizedParams := make(Params, len(params))
	for k, v := range params {
		if errVal, ok := v.(error); ok {
			localizedParams[k] = LocalizeError(resolved, errVal)
		} else {
			localizedParams[k] = v
		}
	}
	return FormatTemplate(tpl, localizedParams)
}

// Err creates an *I18nError backed by this catalog.
func (c *Catalog) Err(key string, params Params, cause error) *I18nError {
	return &I18nError{
		Catalog: c,
		Key:     key,
		Params:  params,
		Cause:   cause,
	}
}

// I18nError is an error whose message can be rendered in any supported language.
// Its Error() method returns the English fallback message for logs and standard Go callers.
type I18nError struct {
	Catalog *Catalog
	Key     string
	Params  Params
	Cause   error
}

func (e *I18nError) Error() string {
	return e.Localize(DefaultLang)
}

func (e *I18nError) Unwrap() error {
	return e.Cause
}

func (e *I18nError) Localize(lang string) string {
	if e == nil {
		return ""
	}
	if e.Catalog == nil {
		return FormatTemplate(e.Key, e.Params)
	}
	return e.Catalog.T(lang, e.Key, e.Params)
}

// LocalizeError renders err in lang if it is an *I18nError, otherwise returns err.Error().
func LocalizeError(lang string, err error) string {
	if err == nil {
		return ""
	}
	if ie, ok := err.(*I18nError); ok {
		return ie.Localize(lang)
	}
	return err.Error()
}

// ExtractPlaceholders returns sorted unique "{key}" placeholder names found in tpl.
func ExtractPlaceholders(tpl string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0)
	n := len(tpl)
	i := 0
	for i < n {
		openOff := strings.IndexByte(tpl[i:], '{')
		if openOff < 0 {
			break
		}
		openPos := i + openOff
		closeOff := strings.IndexByte(tpl[openPos+1:], '}')
		if closeOff < 0 {
			break
		}
		closePos := openPos + 1 + closeOff
		key := tpl[openPos+1 : closePos]
		if isPlaceholderKey(key) {
			if !seen[key] {
				seen[key] = true
				out = append(out, key)
			}
			i = closePos + 1
			continue
		}
		i = openPos + 1
	}
	sort.Strings(out)
	return out
}

// ValidateCatalog checks that every language in requiredLangs exists in c and has
// exact non-empty key parity and "{placeholder}" parity with DefaultLang ("en").
func ValidateCatalog(c *Catalog, requiredLangs []string) error {
	if c == nil || len(c.translations) == 0 {
		return fmt.Errorf("catalog is empty")
	}
	enDict, ok := c.translations[DefaultLang]
	if !ok || len(enDict) == 0 {
		return fmt.Errorf("catalog missing default language %q", DefaultLang)
	}
	for k, v := range enDict {
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("empty %q value for key %q", DefaultLang, k)
		}
	}

	for _, lang := range requiredLangs {
		dict, ok := c.translations[lang]
		if !ok {
			return fmt.Errorf("missing language %q", lang)
		}
		for k, enVal := range enDict {
			val, exists := dict[k]
			if !exists || strings.TrimSpace(val) == "" {
				return fmt.Errorf("lang %q missing or empty key %q", lang, k)
			}
			wantPH := strings.Join(ExtractPlaceholders(enVal), ",")
			gotPH := strings.Join(ExtractPlaceholders(val), ",")
			if wantPH != gotPH {
				return fmt.Errorf("lang %q key %q placeholder mismatch: got [%s], want [%s]", lang, k, gotPH, wantPH)
			}
		}
		for k := range dict {
			if _, exists := enDict[k]; !exists {
				return fmt.Errorf("lang %q has extra key %q not in %q", lang, k, DefaultLang)
			}
		}
	}
	return nil
}

var sdkCatalog = NewCatalog(map[string]map[string]string{
	"en": {
		"rockrobo.dir_not_found":       "directory {dir} does not exist",
		"rockrobo.no_matching_files":   "no matching map files found in {dir}",
		"rockrobo.backup_not_found":    "backup file does not exist: {error}",
		"rockrobo.corrupt_archive":     "corrupted backup archive: {error} ({output})",
		"rockrobo.extract_failed":      "failed to extract backup: {error} ({output})",
		"rockrobo.missing_keep_file":   "missing required file {file} in {dir} — aborted for map safety",
		"rockrobo.no_files_to_remove":  "no files specified for removal",
		"path.invalid_filename":        "invalid filename",
		"path.invalid_prefix":          "filename does not match required prefix",
		"path.invalid_extension":       "invalid file extension",
		"path.invalid_path":            "invalid path",
		"path.file_not_found":          "file not found",
		"path.target_is_dir":           "target is a directory",
	},
	"pl": {
		"rockrobo.dir_not_found":       "katalog {dir} nie istnieje",
		"rockrobo.no_matching_files":   "nie znaleziono pasujących plików mapy w {dir}",
		"rockrobo.backup_not_found":    "plik kopii nie istnieje: {error}",
		"rockrobo.corrupt_archive":     "uszkodzone archiwum kopii: {error} ({output})",
		"rockrobo.extract_failed":      "błąd rozpakowywania kopii: {error} ({output})",
		"rockrobo.missing_keep_file":   "brak wymaganego pliku {file} w {dir} — przerwano dla bezpieczeństwa mapy",
		"rockrobo.no_files_to_remove":  "brak plików do usunięcia",
		"path.invalid_filename":        "nieprawidłowa nazwa pliku",
		"path.invalid_prefix":          "nazwa pliku nie pasuje do wymaganego prefiksu",
		"path.invalid_extension":       "nieprawidłowe rozszerzenie pliku",
		"path.invalid_path":            "nieprawidłowa ścieżka",
		"path.file_not_found":          "nie znaleziono pliku",
		"path.target_is_dir":           "wskazana ścieżka jest katalogiem",
	},
	"de": {
		"rockrobo.dir_not_found":       "Verzeichnis {dir} existiert nicht",
		"rockrobo.no_matching_files":   "keine passenden Kartendateien in {dir} gefunden",
		"rockrobo.backup_not_found":    "Sicherungsdatei existiert nicht: {error}",
		"rockrobo.corrupt_archive":     "beschädigtes Sicherungsarchiv: {error} ({output})",
		"rockrobo.extract_failed":      "Fehler beim Entpacken der Sicherung: {error} ({output})",
		"rockrobo.missing_keep_file":   "erforderliche Datei {file} fehlt in {dir} — zur Sicherheit der Karte abgebrochen",
		"rockrobo.no_files_to_remove":  "keine zu entfernenden Dateien angegeben",
		"path.invalid_filename":        "ungültiger Dateiname",
		"path.invalid_prefix":          "Dateiname entspricht nicht dem erforderlichen Präfix",
		"path.invalid_extension":       "ungültige Dateiendung",
		"path.invalid_path":            "ungültiger Pfad",
		"path.file_not_found":          "Datei nicht gefunden",
		"path.target_is_dir":           "Ziel ist ein Verzeichnis",
	},
	"es": {
		"rockrobo.dir_not_found":       "el directorio {dir} no existe",
		"rockrobo.no_matching_files":   "no se encontraron archivos de mapa coincidentes en {dir}",
		"rockrobo.backup_not_found":    "el archivo de copia de seguridad no existe: {error}",
		"rockrobo.corrupt_archive":     "archivo de copia de seguridad dañado: {error} ({output})",
		"rockrobo.extract_failed":      "error al extraer la copia de seguridad: {error} ({output})",
		"rockrobo.missing_keep_file":   "falta el archivo requerido {file} en {dir} — cancelado por seguridad del mapa",
		"rockrobo.no_files_to_remove":  "no se especificaron archivos para eliminar",
		"path.invalid_filename":        "nombre de archivo no válido",
		"path.invalid_prefix":          "el nombre de archivo no coincide con el prefijo requerido",
		"path.invalid_extension":       "extensión de archivo no válida",
		"path.invalid_path":            "ruta no válida",
		"path.file_not_found":          "archivo no encontrado",
		"path.target_is_dir":           "el destino es un directorio",
	},
	"fr": {
		"rockrobo.dir_not_found":       "le répertoire {dir} n'existe pas",
		"rockrobo.no_matching_files":   "aucun fichier de carte correspondant trouvé dans {dir}",
		"rockrobo.backup_not_found":    "le fichier de sauvegarde n'existe pas : {error}",
		"rockrobo.corrupt_archive":     "archive de sauvegarde corrompue : {error} ({output})",
		"rockrobo.extract_failed":      "échec de l'extraction de la sauvegarde : {error} ({output})",
		"rockrobo.missing_keep_file":   "fichier requis {file} introuvable dans {dir} — annulé par sécurité pour la carte",
		"rockrobo.no_files_to_remove":  "aucun fichier à supprimer spécifié",
		"path.invalid_filename":        "nom de fichier invalide",
		"path.invalid_prefix":          "le nom de fichier ne correspond pas au préfixe requis",
		"path.invalid_extension":       "extension de fichier invalide",
		"path.invalid_path":            "chemin invalide",
		"path.file_not_found":          "fichier introuvable",
		"path.target_is_dir":           "la cible est un répertoire",
	},
	"zh": {
		"rockrobo.dir_not_found":       "目录 {dir} 不存在",
		"rockrobo.no_matching_files":   "在 {dir} 中未找到匹配的地图文件",
		"rockrobo.backup_not_found":    "备份文件不存在：{error}",
		"rockrobo.corrupt_archive":     "备份归档已损坏：{error} ({output})",
		"rockrobo.extract_failed":      "解压备份失败：{error} ({output})",
		"rockrobo.missing_keep_file":   "{dir} 中缺少必需文件 {file} — 为保护地图安全已中止",
		"rockrobo.no_files_to_remove":  "未指定要删除的文件",
		"path.invalid_filename":        "无效的文件名",
		"path.invalid_prefix":          "文件名与所需前缀不匹配",
		"path.invalid_extension":       "无效的文件扩展名",
		"path.invalid_path":            "无效的路径",
		"path.file_not_found":          "未找到文件",
		"path.target_is_dir":           "目标是目录",
	},
	"ko": {
		"rockrobo.dir_not_found":       "디렉터리 {dir}이(가) 존재하지 않습니다",
		"rockrobo.no_matching_files":   "{dir}에서 일치하는 맵 파일을 찾을 수 없습니다",
		"rockrobo.backup_not_found":    "백업 파일이 존재하지 않습니다: {error}",
		"rockrobo.corrupt_archive":     "손상된 백업 아카이브: {error} ({output})",
		"rockrobo.extract_failed":      "백업 압축 해제 실패: {error} ({output})",
		"rockrobo.missing_keep_file":   "{dir}에 필수 파일 {file}이(가) 없습니다 — 맵 안전을 위해 중단됨",
		"rockrobo.no_files_to_remove":  "삭제할 파일이 지정되지 않았습니다",
		"path.invalid_filename":        "잘못된 파일 이름",
		"path.invalid_prefix":          "파일 이름이 필요한 접두사와 일치하지 않습니다",
		"path.invalid_extension":       "잘못된 파일 확장자",
		"path.invalid_path":            "잘못된 경로",
		"path.file_not_found":          "파일을 찾을 수 없습니다",
		"path.target_is_dir":           "대상이 디렉터리입니다",
	},
	"ja": {
		"rockrobo.dir_not_found":       "ディレクトリ {dir} が存在しません",
		"rockrobo.no_matching_files":   "{dir} に一致するマップファイルが見つかりませんでした",
		"rockrobo.backup_not_found":    "バックアップファイルが存在しません: {error}",
		"rockrobo.corrupt_archive":     "破損したバックアップアーカイブ: {error} ({output})",
		"rockrobo.extract_failed":      "バックアップの展開に失敗しました: {error} ({output})",
		"rockrobo.missing_keep_file":   "{dir} に必須ファイル {file} がありません — マップ保護のため中止しました",
		"rockrobo.no_files_to_remove":  "削除するファイルが指定されていません",
		"path.invalid_filename":        "無効なファイル名です",
		"path.invalid_prefix":          "ファイル名が必須プレフィックスと一致しません",
		"path.invalid_extension":       "無効なファイル拡張子です",
		"path.invalid_path":            "無効なパスです",
		"path.file_not_found":          "ファイルが見つかりません",
		"path.target_is_dir":           "対象はディレクトリです",
	},
})
