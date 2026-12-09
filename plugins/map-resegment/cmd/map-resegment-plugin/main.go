package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"valetudo-plugins/plugins/map-resegment/internal/resegment"
	sdk "valetudo-plugins/sdk/go"
)

const (
	checkpointArchiveName  = "checkpoint_files.tar.gz"
	checkpointSnapshotName = "rooms_snapshot.json"
)

var defaultCheckpointFiles = []string{
	"PersistData_1.data",
	"appproxy.map",
	"robot.db",
}

type Config struct {
	RockroboDir        string   `json:"rockrobo_dir"`
	CheckpointDir      string   `json:"checkpoint_dir"`
	CheckpointFiles    []string `json:"checkpoint_files"`
	ManualSegmentQuirk string   `json:"manual_segment_quirk_id"`
	RebootDelaySec     int      `json:"reboot_delay_sec"`
}

type ValetudoMapJSON struct {
	MetaData struct {
		VendorMapID int `json:"vendorMapId"`
	} `json:"metaData"`
	Size struct {
		X int `json:"x"`
		Y int `json:"y"`
	} `json:"size"`
	PixelSize int `json:"pixelSize"`
	Layers    []struct {
		Type             string `json:"type"`
		CompressedPixels []int  `json:"compressedPixels"`
		MetaData         struct {
			Area      int    `json:"area"`
			SegmentID string `json:"segmentId"`
			Name      string `json:"name"`
		} `json:"metaData"`
	} `json:"layers"`
}

type CheckpointInfo struct {
	Exists       bool   `json:"exists"`
	HasArchive   bool   `json:"has_archive"`
	HasSnapshot  bool   `json:"has_snapshot"`
	Date         string `json:"date,omitempty"`
	Size         int64  `json:"size,omitempty"`
	SegmentCount int    `json:"segment_count,omitempty"`
	NamedCount   int    `json:"named_count,omitempty"`
	WallCount    int    `json:"wall_count,omitempty"`
	ZoneCount    int    `json:"zone_count,omitempty"`
}

type SegmentSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Area int    `json:"area"`
}

type TransferRequest struct {
	AutoSplit           *bool `json:"auto_split"`
	AutoMerge           *bool `json:"auto_merge"`
	AutoRename          *bool `json:"auto_rename"`
	RestoreRestrictions *bool `json:"restore_restrictions"`
}

type TransferReport struct {
	OK                    bool             `json:"ok"`
	SplitsPerformed       int              `json:"splits_performed"`
	MergesPerformed       int              `json:"merges_performed"`
	RenamedCount          int              `json:"renamed_count"`
	RestrictionsRestored  bool             `json:"restrictions_restored"`
	UnmatchedNewSegments  []SegmentSummary `json:"unmatched_new_segments"`
	Actions               []string         `json:"actions"`
	Warnings              []string         `json:"warnings"`
	ResultingSegmentCount int              `json:"resulting_segment_count"`
}

type App struct {
	cfg      Config
	valetudo *sdk.ValetudoClient
	mu       sync.Mutex
}

func loadConfig(path string) Config {
	cfg := Config{
		RockroboDir:        "/mnt/data/rockrobo",
		CheckpointDir:      "/mnt/data/valetudo-plugins/data/map-resegment/checkpoint",
		CheckpointFiles:    defaultCheckpointFiles,
		ManualSegmentQuirk: "3e467ac1-7d14-4e66-b09b-8d0554a3194e",
		RebootDelaySec:     1,
	}
	if raw, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(raw, &cfg)
	}
	if len(cfg.CheckpointFiles) == 0 {
		cfg.CheckpointFiles = defaultCheckpointFiles
	}
	if cfg.ManualSegmentQuirk == "" {
		cfg.ManualSegmentQuirk = "3e467ac1-7d14-4e66-b09b-8d0554a3194e"
	}
	if cfg.RebootDelaySec <= 0 {
		cfg.RebootDelaySec = 1
	}
	return cfg
}

func (a *App) archivePath() string {
	return filepath.Join(a.cfg.CheckpointDir, checkpointArchiveName)
}

func (a *App) snapshotPath() string {
	return filepath.Join(a.cfg.CheckpointDir, checkpointSnapshotName)
}

func (a *App) fetchMap(ctx context.Context, auth string) (ValetudoMapJSON, error) {
	var m ValetudoMapJSON
	_, err := a.valetudo.DoJSON(ctx, auth, http.MethodGet, "/api/v2/robot/state/map", nil, &m)
	return m, err
}

func (a *App) fetchRestrictions(ctx context.Context, auth string) (resegment.VirtualRestrictions, error) {
	var vr resegment.VirtualRestrictions
	_, err := a.valetudo.DoJSON(ctx, auth, http.MethodGet, "/api/v2/robot/capabilities/CombinedVirtualRestrictionsCapability", nil, &vr)
	return vr, err
}

func extractMapStats(m ValetudoMapJSON) ([]SegmentSummary, int) {
	segs := make([]SegmentSummary, 0)
	floorArea := 0
	for _, layer := range m.Layers {
		switch layer.Type {
		case "segment":
			segs = append(segs, SegmentSummary{
				ID:   layer.MetaData.SegmentID,
				Name: layer.MetaData.Name,
				Area: layer.MetaData.Area,
			})
		case "floor":
			floorArea += layer.MetaData.Area
		}
	}
	return segs, floorArea
}

func buildSnapshot(m ValetudoMapJSON, vr resegment.VirtualRestrictions) resegment.RoomSnapshot {
	snap := resegment.RoomSnapshot{
		CreatedAt:           time.Now().Format("2006-01-02 15:04:05"),
		VendorMapID:         m.MetaData.VendorMapID,
		PixelSize:           m.PixelSize,
		SizeX:               m.Size.X,
		SizeY:               m.Size.Y,
		Segments:            make([]resegment.SegmentPixels, 0),
		VirtualRestrictions: vr,
	}
	if snap.PixelSize <= 0 {
		snap.PixelSize = 5
	}
	for _, layer := range m.Layers {
		switch layer.Type {
		case "segment":
			snap.Segments = append(snap.Segments, resegment.SegmentPixels{
				ID:               layer.MetaData.SegmentID,
				Name:             layer.MetaData.Name,
				CompressedPixels: layer.CompressedPixels,
			})
		case "floor":
			snap.FloorPixels = append(snap.FloorPixels, layer.CompressedPixels...)
		}
	}
	return snap
}

func (a *App) getCheckpointInfo() CheckpointInfo {
	var info CheckpointInfo
	if st, err := os.Stat(a.archivePath()); err == nil && !st.IsDir() {
		info.HasArchive = true
		info.Size += st.Size()
		info.Date = st.ModTime().Format("2006-01-02 15:04:05")
	}
	if st, err := os.Stat(a.snapshotPath()); err == nil && !st.IsDir() {
		info.HasSnapshot = true
		info.Size += st.Size()
		if raw, err := os.ReadFile(a.snapshotPath()); err == nil {
			var snap resegment.RoomSnapshot
			if err := json.Unmarshal(raw, &snap); err == nil {
				info.SegmentCount = len(snap.Segments)
				for _, s := range snap.Segments {
					if strings.TrimSpace(s.Name) != "" {
						info.NamedCount++
					}
				}
				info.WallCount = len(snap.VirtualRestrictions.VirtualWalls)
				info.ZoneCount = len(snap.VirtualRestrictions.RestrictedZones)
				if snap.CreatedAt != "" {
					info.Date = snap.CreatedAt
				}
			}
		}
		if info.Date == "" {
			info.Date = st.ModTime().Format("2006-01-02 15:04:05")
		}
	}
	info.Exists = info.HasArchive || info.HasSnapshot
	return info
}

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"plugin":         "map-resegment",
		"checkpoint_dir": a.cfg.CheckpointDir,
	})
}

func (a *App) handleStatus(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Get("Authorization")
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()

	robotStatus, robotFlag, statusErr := a.valetudo.FetchRobotStatus(ctx, auth)
	m, mapErr := a.fetchMap(ctx, auth)
	segs, floorArea := extractMapStats(m)
	cp := a.getCheckpointInfo()

	warnings := make([]string, 0)
	for _, err := range []error{statusErr, mapErr} {
		if err != nil {
			warnings = append(warnings, err.Error())
		}
	}

	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"robot_status":  robotStatus,
		"robot_flag":    robotFlag,
		"docked":        robotStatus == "docked",
		"vendor_map_id": m.MetaData.VendorMapID,
		"segment_count": len(segs),
		"segments":      segs,
		"floor_area":    floorArea,
		"checkpoint":    cp,
		"warnings":      warnings,
	})
}

func (a *App) handleCheckpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodDelete {
		a.handleDeleteCheckpoint(w, r)
		return
	}
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	auth := r.Header.Get("Authorization")
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	m, err := a.fetchMap(ctx, auth)
	if err != nil {
		sdk.WriteError(w, http.StatusBadGateway, fmt.Sprintf("nie udało się pobrać bieżącej mapy: %v", err))
		return
	}
	vr, err := a.fetchRestrictions(ctx, auth)
	if err != nil {
		log.Printf("warning: failed to fetch virtual restrictions: %v", err)
	}
	snap := buildSnapshot(m, vr)
	if len(snap.Segments) == 0 {
		sdk.WriteError(w, http.StatusConflict, "bieżąca mapa nie ma żadnych pokoi (0 segmentów) — nie można utworzyć kopii roboczej podziału")
		return
	}

	if err := os.MkdirAll(a.cfg.CheckpointDir, 0755); err != nil {
		sdk.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Backup ONLY segmentation-related files (PersistData_1.data, appproxy.map, robot.db) without touching last_map
	files, err := sdk.BackupRockroboFiles(ctx, a.cfg.RockroboDir, a.archivePath(), a.cfg.CheckpointFiles)
	if err != nil {
		sdk.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("błąd pakowania plików podziału: %v", err))
		return
	}

	if err := sdk.WriteJSONFileAtomic(a.snapshotPath(), snap); err != nil {
		sdk.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("błąd zapisu układu pokoi: %v", err))
		return
	}

	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"files":      files,
		"checkpoint": a.getCheckpointInfo(),
	})
}

func (a *App) handleRestoreCheckpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if _, err := os.Stat(a.archivePath()); err != nil {
		sdk.WriteError(w, http.StatusNotFound, "brak zapisanej kopii roboczej podziału")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	if err := sdk.RestoreRockroboArchive(ctx, a.cfg.RockroboDir, a.archivePath(), a.cfg.RebootDelaySec); err != nil {
		sdk.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("błąd przywracania kopii roboczej: %v", err))
		return
	}

	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"rebooting": true,
	})
}

func (a *App) handleDeleteCheckpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		sdk.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	removed := 0
	for _, p := range []string{a.archivePath(), a.snapshotPath()} {
		if err := os.Remove(p); err == nil {
			removed++
		}
	}
	if removed == 0 {
		sdk.WriteError(w, http.StatusNotFound, "brak kopii roboczej do usunięcia")
		return
	}

	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"removed":    removed,
		"checkpoint": a.getCheckpointInfo(),
	})
}

func (a *App) handlePrepare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	// Strict 1B enforcement: checkpoint must be created first!
	cp := a.getCheckpointInfo()
	if !cp.HasArchive || !cp.HasSnapshot {
		sdk.WriteError(w, http.StatusConflict, "najpierw utwórz kopię roboczą podziału (przycisk „Utwórz” powyżej)")
		return
	}

	auth := r.Header.Get("Authorization")
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	robotStatus, _, err := a.valetudo.FetchRobotStatus(ctx, auth)
	if err == nil && robotStatus != "docked" && robotStatus != "idle" && robotStatus != "paused" {
		sdk.WriteError(w, http.StatusConflict, fmt.Sprintf("odkurzacz musi być w stacji lub bezczynny (aktualny stan: %s)", robotStatus))
		return
	}

	if m, err := a.fetchMap(ctx, auth); err == nil {
		segs, _ := extractMapStats(m)
		if len(segs) == 0 {
			sdk.WriteError(w, http.StatusConflict, "mapa nie ma już pokoi (jest niebieska) — użyj „2. Podziel mapę”")
			return
		}
	}

	// Remove ONLY PersistData_1.data and appproxy.map, keeping last_map with newly scanned blue zones
	if err := sdk.RemoveRockroboFiles(ctx, a.cfg.RockroboDir, "last_map", []string{"PersistData_1.data", "appproxy.map"}, a.cfg.RebootDelaySec); err != nil {
		sdk.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("błąd czyszczenia podziału mapy: %v", err))
		return
	}

	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"rebooting": true,
	})
}

func (a *App) handleTriggerSegment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	auth := r.Header.Get("Authorization")
	ctx, cancel := context.WithTimeout(r.Context(), 35*time.Second)
	defer cancel()

	robotStatus, _, err := a.valetudo.FetchRobotStatus(ctx, auth)
	if err == nil && robotStatus != "docked" {
		sdk.WriteError(w, http.StatusConflict, fmt.Sprintf("do podziału mapy odkurzacz musi stać w stacji dokującej (stan: %s)", robotStatus))
		return
	}

	if m, err := a.fetchMap(ctx, auth); err == nil {
		segs, _ := extractMapStats(m)
		if len(segs) > 0 {
			sdk.WriteError(w, http.StatusConflict, "mapa ma już pokoje — najpierw wykonaj „1. Wyczyść podział”")
			return
		}
	}

	payload := map[string]string{
		"id":    a.cfg.ManualSegmentQuirk,
		"value": "trigger",
	}
	if _, err := a.valetudo.DoJSON(ctx, auth, http.MethodPut, "/api/v2/robot/capabilities/QuirksCapability", payload, nil); err != nil {
		sdk.WriteError(w, http.StatusBadGateway, fmt.Sprintf("błąd wywołania manual_segment_map: %v", err))
		return
	}

	var segs []SegmentSummary
	var floorArea int
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(1200 * time.Millisecond)
		m, err := a.fetchMap(ctx, auth)
		if err != nil {
			continue
		}
		segs, floorArea = extractMapStats(m)
		if len(segs) > 0 {
			break
		}
	}

	if len(segs) == 0 {
		sdk.WriteJSON(w, http.StatusOK, map[string]any{
			"ok":            true,
			"segment_count": 0,
			"floor_area":    floorArea,
			"warning":       "Komenda manual_segment_map została wysłana, ale firmware jeszcze nie zwrócił pokoi. Odśwież status za kilka sekund.",
		})
		return
	}
	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"segment_count": len(segs),
		"segments":      segs,
		"floor_area":    floorArea,
	})
}

func boolDefaultTrue(b *bool) bool {
	if b == nil {
		return true
	}
	return *b
}

func labelOrID(name, id string) string {
	if strings.TrimSpace(name) != "" {
		return name
	}
	return "#" + id
}

func mapSignature(m ValetudoMapJSON) string {
	segs, _ := extractMapStats(m)
	sort.Slice(segs, func(i, j int) bool { return segs[i].ID < segs[j].ID })
	var sb strings.Builder
	sb.WriteString(strconv.Itoa(m.MetaData.VendorMapID))
	sb.WriteByte('|')
	for _, s := range segs {
		sb.WriteString(s.ID)
		sb.WriteByte(':')
		sb.WriteString(strconv.Itoa(s.Area))
		sb.WriteByte(',')
	}
	return sb.String()
}

func (a *App) pollUntilMapChanges(ctx context.Context, auth, prevSig string, timeout time.Duration) (ValetudoMapJSON, bool) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		time.Sleep(700 * time.Millisecond)
		m, err := a.fetchMap(ctx, auth)
		if err != nil {
			continue
		}
		if mapSignature(m) != prevSig {
			return m, true
		}
	}
	m, _ := a.fetchMap(ctx, auth)
	return m, false
}

type builtNewSegment struct {
	ID   string
	Name string
	Area int
	Set  map[uint32]struct{}
}

func buildNewSegmentSets(m ValetudoMapJSON) []builtNewSegment {
	res := make([]builtNewSegment, 0)
	for _, layer := range m.Layers {
		if layer.Type != "segment" {
			continue
		}
		res = append(res, builtNewSegment{
			ID:   layer.MetaData.SegmentID,
			Name: layer.MetaData.Name,
			Area: layer.MetaData.Area,
			Set:  resegment.DecompressPixelsToSet(layer.CompressedPixels),
		})
	}
	return res
}

func areSegmentsAdjacent(a, b map[uint32]struct{}) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	for k := range a {
		x, y := resegment.UnpackPixelKey(k)
		for dx := -3; dx <= 3; dx++ {
			for dy := -3; dy <= 3; dy++ {
				if dx*dx+dy*dy > 10 {
					continue
				}
				if _, ok := b[resegment.PixelKey(x+dx, y+dy)]; ok {
					return true
				}
			}
		}
	}
	return false
}

func (a *App) handleTransfer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req TransferRequest
	_ = sdk.DecodeJSONLimit(r, &req, 8192)

	a.mu.Lock()
	defer a.mu.Unlock()

	auth := r.Header.Get("Authorization")
	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()

	robotStatus, _, err := a.valetudo.FetchRobotStatus(ctx, auth)
	if err == nil && robotStatus != "docked" {
		sdk.WriteError(w, http.StatusConflict, fmt.Sprintf("przywracanie pokoi wymaga zadokowania odkurzacza (stan: %s)", robotStatus))
		return
	}

	snapRaw, err := os.ReadFile(a.snapshotPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			sdk.WriteError(w, http.StatusNotFound, "brak zapisanej kopii roboczej układu pokoi")
			return
		}
		sdk.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var snap resegment.RoomSnapshot
	if err := json.Unmarshal(snapRaw, &snap); err != nil || len(snap.Segments) == 0 {
		sdk.WriteError(w, http.StatusBadRequest, "uszkodzony lub pusty plik układu pokoi w kopii roboczej")
		return
	}

	oldSets := make([]map[uint32]struct{}, len(snap.Segments))
	for i, s := range snap.Segments {
		oldSets[i] = resegment.DecompressPixelsToSet(s.CompressedPixels)
	}

	report := TransferReport{
		OK:                   true,
		UnmatchedNewSegments: make([]SegmentSummary, 0),
		Actions:              make([]string, 0),
		Warnings:             make([]string, 0),
	}

	curMap, err := a.fetchMap(ctx, auth)
	if err != nil {
		sdk.WriteError(w, http.StatusBadGateway, err.Error())
		return
	}
	curSegs := buildNewSegmentSets(curMap)
	if len(curSegs) == 0 {
		sdk.WriteError(w, http.StatusConflict, "obecna mapa nie ma jeszcze pokoi — wykonaj najpierw „2. Podziel mapę”")
		return
	}

	pixelSize := curMap.PixelSize
	if pixelSize <= 0 {
		pixelSize = snap.PixelSize
	}
	if pixelSize <= 0 {
		pixelSize = 5
	}

	if boolDefaultTrue(req.AutoSplit) {
		attemptedSplits := make(map[string]bool)
		for iter := 0; iter < 15; iter++ {
			didSplit := false
			for _, ns := range curSegs {
				matches := resegment.ComputeOverlaps(ns.Set, snap.Segments, oldSets)
				significant := make([]resegment.OverlapMatch, 0)
				for _, m := range matches {
					oldLen := len(oldSets[m.OldIndex])
					minReq := oldLen / 4
					if minReq > 40 {
						minReq = 40
					}
					if minReq < 15 {
						minReq = 15
					}
					if m.Overlap >= minReq && m.FracNew >= 0.08 {
						significant = append(significant, m)
					}
				}
				if len(significant) < 2 {
					continue
				}
				for i := 0; i < len(significant) && !didSplit; i++ {
					for j := i + 1; j < len(significant) && !didSplit; j++ {
						mA, mB := significant[i], significant[j]
						pairKey := fmt.Sprintf("%s:%s:%s", ns.ID, mA.OldID, mB.OldID)
						if attemptedSplits[pairKey] {
							continue
						}
						attemptedSplits[pairKey] = true
						pA, pB, ok := resegment.ComputeSplitLine(ns.Set, oldSets[mA.OldIndex], oldSets[mB.OldIndex], pixelSize)
						if !ok {
							continue
						}
						prevSig := mapSignature(curMap)
						splitBody := map[string]any{
							"action":     "split_segment",
							"segment_id": ns.ID,
							"pA":         pA,
							"pB":         pB,
						}
						if _, err := a.valetudo.DoJSON(ctx, auth, http.MethodPut, "/api/v2/robot/capabilities/MapSegmentEditCapability", splitBody, nil); err != nil {
							report.Warnings = append(report.Warnings, fmt.Sprintf("Split %s (%s / %s) odrzucony: %v", ns.ID, mA.OldName, mB.OldName, err))
							continue
						}
						nextMap, changed := a.pollUntilMapChanges(ctx, auth, prevSig, 7*time.Second)
						if changed {
							curMap = nextMap
							curSegs = buildNewSegmentSets(curMap)
							report.SplitsPerformed++
							report.Actions = append(report.Actions, fmt.Sprintf("Podzielono segment %s między '%s' i '%s'", ns.ID, labelOrID(mA.OldName, mA.OldID), labelOrID(mB.OldName, mB.OldID)))
							didSplit = true
						} else {
							report.Warnings = append(report.Warnings, fmt.Sprintf("Podział segmentu %s (%s / %s) nie zmienił mapy", ns.ID, labelOrID(mA.OldName, mA.OldID), labelOrID(mB.OldName, mB.OldID)))
						}
					}
				}
				if didSplit {
					break
				}
			}
			if !didSplit {
				break
			}
		}
	}

	if boolDefaultTrue(req.AutoMerge) {
		attemptedMerges := make(map[string]bool)
		for iter := 0; iter < 20; iter++ {
			groups := make(map[int][]builtNewSegment)
			for _, ns := range curSegs {
				matches := resegment.ComputeOverlaps(ns.Set, snap.Segments, oldSets)
				if len(matches) == 0 {
					continue
				}
				best := matches[0]
				if best.FracNew >= 0.55 && best.Overlap >= 15 {
					groups[best.OldIndex] = append(groups[best.OldIndex], ns)
				}
			}
			didMerge := false
			for oldIdx, frags := range groups {
				if len(frags) < 2 {
					continue
				}
				sort.Slice(frags, func(i, j int) bool { return frags[i].Area > frags[j].Area })
				for i := 0; i < len(frags) && !didMerge; i++ {
					for j := i + 1; j < len(frags) && !didMerge; j++ {
						fa, fb := frags[i], frags[j]
						key := fa.ID + ":" + fb.ID
						if fa.ID > fb.ID {
							key = fb.ID + ":" + fa.ID
						}
						if attemptedMerges[key] || !areSegmentsAdjacent(fa.Set, fb.Set) {
							continue
						}
						attemptedMerges[key] = true
						prevSig := mapSignature(curMap)
						mergeBody := map[string]any{
							"action":       "join_segments",
							"segment_a_id": fa.ID,
							"segment_b_id": fb.ID,
						}
						if _, err := a.valetudo.DoJSON(ctx, auth, http.MethodPut, "/api/v2/robot/capabilities/MapSegmentEditCapability", mergeBody, nil); err != nil {
							report.Warnings = append(report.Warnings, fmt.Sprintf("Łączenie %s+%s dla '%s' odrzucone: %v", fa.ID, fb.ID, labelOrID(snap.Segments[oldIdx].Name, snap.Segments[oldIdx].ID), err))
							continue
						}
						nextMap, changed := a.pollUntilMapChanges(ctx, auth, prevSig, 7*time.Second)
						if changed {
							curMap = nextMap
							curSegs = buildNewSegmentSets(curMap)
							report.MergesPerformed++
							report.Actions = append(report.Actions, fmt.Sprintf("Połączono segmenty %s + %s (pokój '%s')", fa.ID, fb.ID, labelOrID(snap.Segments[oldIdx].Name, snap.Segments[oldIdx].ID)))
							didMerge = true
						}
					}
				}
				if didMerge {
					break
				}
			}
			if !didMerge {
				break
			}
		}
	}

	if latest, err := a.fetchMap(ctx, auth); err == nil {
		curMap = latest
		curSegs = buildNewSegmentSets(curMap)
	}
	report.ResultingSegmentCount = len(curSegs)

	if boolDefaultTrue(req.AutoRename) {
		type candidate struct {
			newIdx  int
			oldIdx  int
			overlap int
		}
		candidates := make([]candidate, 0)
		for ni, ns := range curSegs {
			matches := resegment.ComputeOverlaps(ns.Set, snap.Segments, oldSets)
			if len(matches) == 0 || matches[0].Overlap < 15 || matches[0].FracNew < 0.25 {
				report.UnmatchedNewSegments = append(report.UnmatchedNewSegments, SegmentSummary{ID: ns.ID, Name: ns.Name, Area: ns.Area})
				continue
			}
			candidates = append(candidates, candidate{newIdx: ni, oldIdx: matches[0].OldIndex, overlap: matches[0].Overlap})
		}
		sort.Slice(candidates, func(i, j int) bool { return candidates[i].overlap > candidates[j].overlap })

		usedOld := make(map[int]bool)
		for _, c := range candidates {
			if usedOld[c.oldIdx] {
				ns := curSegs[c.newIdx]
				report.UnmatchedNewSegments = append(report.UnmatchedNewSegments, SegmentSummary{ID: ns.ID, Name: ns.Name, Area: ns.Area})
				continue
			}
			usedOld[c.oldIdx] = true
			targetName := strings.TrimSpace(snap.Segments[c.oldIdx].Name)
			if targetName == "" {
				continue
			}
			segID := curSegs[c.newIdx].ID
			renameBody := map[string]any{
				"action":     "rename_segment",
				"segment_id": segID,
				"name":       targetName,
			}
			if _, err := a.valetudo.DoJSON(ctx, auth, http.MethodPut, "/api/v2/robot/capabilities/MapSegmentRenameCapability", renameBody, nil); err != nil {
				time.Sleep(1500 * time.Millisecond)
				if _, err2 := a.valetudo.DoJSON(ctx, auth, http.MethodPut, "/api/v2/robot/capabilities/MapSegmentRenameCapability", renameBody, nil); err2 != nil {
					report.Warnings = append(report.Warnings, fmt.Sprintf("Nie udało się nazwać segmentu %s -> '%s': %v", segID, targetName, err2))
					continue
				}
			}
			report.RenamedCount++
			report.Actions = append(report.Actions, fmt.Sprintf("Nazwano segment %s -> '%s'", segID, targetName))
			time.Sleep(200 * time.Millisecond)
		}
	}

	if boolDefaultTrue(req.RestoreRestrictions) &&
		(len(snap.VirtualRestrictions.VirtualWalls) > 0 || len(snap.VirtualRestrictions.RestrictedZones) > 0) {
		vrPayload := snap.VirtualRestrictions
		if vrPayload.VirtualWalls == nil {
			vrPayload.VirtualWalls = []resegment.VirtualWall{}
		}
		if vrPayload.RestrictedZones == nil {
			vrPayload.RestrictedZones = []resegment.RestrictedZone{}
		}
		if _, err := a.valetudo.DoJSON(ctx, auth, http.MethodPut, "/api/v2/robot/capabilities/CombinedVirtualRestrictionsCapability", vrPayload, nil); err != nil {
			report.Warnings = append(report.Warnings, fmt.Sprintf("Nie udało się przywrócić wirtualnych ścian/stref: %v", err))
		} else {
			report.RestrictionsRestored = true
			report.Actions = append(report.Actions, fmt.Sprintf("Przywrócono ograniczenia (ściany: %d, strefy: %d)", len(vrPayload.VirtualWalls), len(vrPayload.RestrictedZones)))
		}
	}

	sdk.WriteJSON(w, http.StatusOK, report)
}

func main() {
	socketPath := flag.String("socket", "/var/run/valetudo-plugins/map-resegment.sock", "Unix socket path")
	valetudoAPI := flag.String("valetudo-api", "http://127.0.0.1:8080", "Valetudo API URL")
	_ = flag.String("plugin-dir", ".", "Plugin directory")
	configPath := flag.String("config", "config.json", "Config JSON path")
	flag.Parse()

	cfg := loadConfig(*configPath)
	_ = os.MkdirAll(cfg.CheckpointDir, 0755)

	app := &App{
		cfg:      cfg,
		valetudo: sdk.NewValetudoClient(*valetudoAPI),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", app.handleHealth)
	mux.HandleFunc("/api/status", app.handleStatus)
	mux.HandleFunc("/api/checkpoint", app.handleCheckpoint)
	mux.HandleFunc("/api/checkpoint/restore", app.handleRestoreCheckpoint)
	mux.HandleFunc("/api/checkpoint/delete", app.handleDeleteCheckpoint)
	mux.HandleFunc("/api/prepare", app.handlePrepare)
	mux.HandleFunc("/api/trigger-segment", app.handleTriggerSegment)
	mux.HandleFunc("/api/transfer", app.handleTransfer)

	if err := sdk.RunPluginUnixServer(*socketPath, mux); err != nil {
		log.Fatalf("map-resegment-plugin error: %v", err)
	}
}
