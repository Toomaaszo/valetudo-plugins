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

var resegmentCatalog = sdk.NewCatalog(map[string]map[string]string{
	"en": {
		"err.method_not_allowed":   "method not allowed",
		"err.fetch_map":            "failed to fetch current map: {error}",
		"err.no_segments_for_cp":   "current map has no rooms (0 segments) — cannot create working segmentation backup",
		"err.pack_cp":              "failed to archive segmentation files: {error}",
		"err.save_snapshot":        "failed to save room layout: {error}",
		"err.no_cp":                "no saved working segmentation backup",
		"err.restore_cp":           "failed to restore working backup: {error}",
		"err.no_cp_delete":         "no working backup to delete",
		"err.cp_required":          "create a working segmentation backup first (\"Create\" button above)",
		"err.must_dock_or_idle":    "vacuum must be docked or idle (current state: {state})",
		"err.already_blue":         "map already has no rooms (blue map) — use \"2. Segment map\"",
		"err.clear_seg":            "failed to clear map segmentation: {error}",
		"err.must_dock_segment":    "vacuum must be docked to segment the map (state: {state})",
		"err.already_segmented":    "map already has rooms — run \"1. Clear segmentation\" first",
		"err.trigger_quirk":        "failed to trigger manual_segment_map: {error}",
		"warn.segment_pending":     "manual_segment_map command was sent, but the firmware has not returned rooms yet. Refresh status in a few seconds.",
		"err.must_dock_transfer":   "vacuum must be docked to restore rooms (state: {state})",
		"err.no_snapshot":          "no saved working room layout backup",
		"err.corrupt_snapshot":     "corrupted or empty room layout file in working backup",
		"err.no_rooms_transfer":    "current map has no rooms yet — run \"2. Segment map\" first",
		"warn.split_rejected":      "Split {id} ({a} / {b}) rejected: {error}",
		"act.split_done":           "Split segment {id} between '{a}' and '{b}'",
		"warn.split_no_change":     "Splitting segment {id} ({a} / {b}) did not change the map",
		"warn.merge_rejected":      "Merge {a}+{b} for '{room}' rejected: {error}",
		"act.merge_done":           "Merged segments {a} + {b} (room '{room}')",
		"warn.rename_failed":       "Failed to rename segment {id} -> '{name}': {error}",
		"act.rename_done":          "Renamed segment {id} -> '{name}'",
		"warn.restrictions_failed": "Failed to restore virtual walls/zones: {error}",
		"act.restrictions_done":    "Restored restrictions (walls: {walls}, zones: {zones})",
	},
	"pl": {
		"err.method_not_allowed":   "niedozwolona metoda HTTP",
		"err.fetch_map":            "nie udało się pobrać bieżącej mapy: {error}",
		"err.no_segments_for_cp":   "bieżąca mapa nie ma żadnych pokoi (0 segmentów) — nie można utworzyć kopii roboczej podziału",
		"err.pack_cp":              "błąd pakowania plików podziału: {error}",
		"err.save_snapshot":        "błąd zapisu układu pokoi: {error}",
		"err.no_cp":                "brak zapisanej kopii roboczej podziału",
		"err.restore_cp":           "błąd przywracania kopii roboczej: {error}",
		"err.no_cp_delete":         "brak kopii roboczej do usunięcia",
		"err.cp_required":          "najpierw utwórz kopię roboczą podziału (przycisk „Utwórz” powyżej)",
		"err.must_dock_or_idle":    "odkurzacz musi być w stacji lub bezczynny (aktualny stan: {state})",
		"err.already_blue":         "mapa nie ma już pokoi (jest niebieska) — użyj „2. Podziel mapę”",
		"err.clear_seg":            "błąd czyszczenia podziału mapy: {error}",
		"err.must_dock_segment":    "do podziału mapy odkurzacz musi stać w stacji dokującej (stan: {state})",
		"err.already_segmented":    "mapa ma już pokoje — najpierw wykonaj „1. Wyczyść podział”",
		"err.trigger_quirk":        "błąd wywołania manual_segment_map: {error}",
		"warn.segment_pending":     "Komenda manual_segment_map została wysłana, ale firmware jeszcze nie zwrócił pokoi. Odśwież status za kilka sekund.",
		"err.must_dock_transfer":   "przywracanie pokoi wymaga zadokowania odkurzacza (stan: {state})",
		"err.no_snapshot":          "brak zapisanej kopii roboczej układu pokoi",
		"err.corrupt_snapshot":     "uszkodzony lub pusty plik układu pokoi w kopii roboczej",
		"err.no_rooms_transfer":    "obecna mapa nie ma jeszcze pokoi — wykonaj najpierw „2. Podziel mapę”",
		"warn.split_rejected":      "Podział {id} ({a} / {b}) odrzucony: {error}",
		"act.split_done":           "Podzielono segment {id} między '{a}' i '{b}'",
		"warn.split_no_change":     "Podział segmentu {id} ({a} / {b}) nie zmienił mapy",
		"warn.merge_rejected":      "Łączenie {a}+{b} dla '{room}' odrzucone: {error}",
		"act.merge_done":           "Połączono segmenty {a} + {b} (pokój '{room}')",
		"warn.rename_failed":       "Nie udało się nazwać segmentu {id} -> '{name}': {error}",
		"act.rename_done":          "Nazwano segment {id} -> '{name}'",
		"warn.restrictions_failed": "Nie udało się przywrócić wirtualnych ścian/stref: {error}",
		"act.restrictions_done":    "Przywrócono ograniczenia (ściany: {walls}, strefy: {zones})",
	},
	"de": {
		"err.method_not_allowed":   "Methode nicht erlaubt",
		"err.fetch_map":            "aktuelle Karte konnte nicht abgerufen werden: {error}",
		"err.no_segments_for_cp":   "aktuelle Karte hat keine Räume (0 Segmente) — Arbeitskopie der Aufteilung kann nicht erstellt werden",
		"err.pack_cp":              "Fehler beim Archivieren der Aufteilungsdateien: {error}",
		"err.save_snapshot":        "Fehler beim Speichern des Raumlayouts: {error}",
		"err.no_cp":                "keine gespeicherte Arbeitskopie der Aufteilung vorhanden",
		"err.restore_cp":           "Fehler beim Wiederherstellen der Arbeitskopie: {error}",
		"err.no_cp_delete":         "keine Arbeitskopie zum Löschen vorhanden",
		"err.cp_required":          "erstellen Sie zuerst eine Arbeitskopie der Aufteilung (Schaltfläche „Erstellen“ oben)",
		"err.must_dock_or_idle":    "Saugroboter muss angedockt oder im Leerlauf sein (aktueller Status: {state})",
		"err.already_blue":         "Karte hat bereits keine Räume mehr (blaue Karte) — verwenden Sie „2. Karte aufteilen“",
		"err.clear_seg":            "Fehler beim Zurücksetzen der Kartenaufteilung: {error}",
		"err.must_dock_segment":    "zum Aufteilen der Karte muss der Saugroboter in der Ladestation stehen (Status: {state})",
		"err.already_segmented":    "Karte hat bereits Räume — führen Sie zuerst „1. Aufteilung löschen“ aus",
		"err.trigger_quirk":        "Fehler beim Auslösen von manual_segment_map: {error}",
		"warn.segment_pending":     "Befehl manual_segment_map wurde gesendet, aber die Firmware hat noch keine Räume zurückgegeben. Aktualisieren Sie den Status in einigen Sekunden.",
		"err.must_dock_transfer":   "zum Wiederherstellen der Räume muss der Saugroboter angedockt sein (Status: {state})",
		"err.no_snapshot":          "keine gespeicherte Arbeitskopie des Raumlayouts vorhanden",
		"err.corrupt_snapshot":     "beschädigte oder leere Raumlayout-Datei in der Arbeitskopie",
		"err.no_rooms_transfer":    "aktuelle Karte hat noch keine Räume — führen Sie zuerst „2. Karte aufteilen“ aus",
		"warn.split_rejected":      "Teilung {id} ({a} / {b}) abgelehnt: {error}",
		"act.split_done":           "Segment {id} zwischen '{a}' und '{b}' geteilt",
		"warn.split_no_change":     "Teilung von Segment {id} ({a} / {b}) hat die Karte nicht verändert",
		"warn.merge_rejected":      "Zusammenführen {a}+{b} für '{room}' abgelehnt: {error}",
		"act.merge_done":           "Segmente {a} + {b} zusammengeführt (Raum '{room}')",
		"warn.rename_failed":       "Umbenennen von Segment {id} -> '{name}' fehlgeschlagen: {error}",
		"act.rename_done":          "Segment {id} -> '{name}' umbenannt",
		"warn.restrictions_failed": "Virtuelle Wände/Sperrzonen konnten nicht wiederhergestellt werden: {error}",
		"act.restrictions_done":    "Einschränkungen wiederhergestellt (Wände: {walls}, Zonen: {zones})",
	},
	"es": {
		"err.method_not_allowed":   "método no permitido",
		"err.fetch_map":            "no se pudo obtener el mapa actual: {error}",
		"err.no_segments_for_cp":   "el mapa actual no tiene habitaciones (0 segmentos) — no se puede crear la copia de trabajo",
		"err.pack_cp":              "error al empaquetar los archivos de segmentación: {error}",
		"err.save_snapshot":        "error al guardar la distribución de habitaciones: {error}",
		"err.no_cp":                "no hay copia de trabajo de segmentación guardada",
		"err.restore_cp":           "error al restaurar la copia de trabajo: {error}",
		"err.no_cp_delete":         "no hay copia de trabajo para eliminar",
		"err.cp_required":          "primero crea una copia de trabajo de la segmentación (botón «Crear» arriba)",
		"err.must_dock_or_idle":    "el robot debe estar en la base o inactivo (estado actual: {state})",
		"err.already_blue":         "el mapa ya no tiene habitaciones (mapa azul) — usa «2. Segmentar mapa»",
		"err.clear_seg":            "error al borrar la segmentación del mapa: {error}",
		"err.must_dock_segment":    "para segmentar el mapa el robot debe estar en la base de carga (estado: {state})",
		"err.already_segmented":    "el mapa ya tiene habitaciones — ejecuta primero «1. Borrar segmentación»",
		"err.trigger_quirk":        "error al ejecutar manual_segment_map: {error}",
		"warn.segment_pending":     "Se envió el comando manual_segment_map, pero el firmware aún no ha devuelto habitaciones. Actualiza el estado en unos segundos.",
		"err.must_dock_transfer":   "la restauración de habitaciones requiere que el robot esté en la base (estado: {state})",
		"err.no_snapshot":          "no hay copia de trabajo de distribución de habitaciones guardada",
		"err.corrupt_snapshot":     "archivo de distribución de habitaciones dañado o vacío en la copia de trabajo",
		"err.no_rooms_transfer":    "el mapa actual aún no tiene habitaciones — ejecuta primero «2. Segmentar mapa»",
		"warn.split_rejected":      "División de {id} ({a} / {b}) rechazada: {error}",
		"act.split_done":           "Segmento {id} dividido entre '{a}' y '{b}'",
		"warn.split_no_change":     "La división del segmento {id} ({a} / {b}) no modificó el mapa",
		"warn.merge_rejected":      "Unión {a}+{b} para '{room}' rechazada: {error}",
		"act.merge_done":           "Segmentos {a} + {b} unidos (habitación '{room}')",
		"warn.rename_failed":       "No se pudo renombrar el segmento {id} -> '{name}': {error}",
		"act.rename_done":          "Segmento {id} renombrado -> '{name}'",
		"warn.restrictions_failed": "No se pudieron restaurar paredes/zonas virtuales: {error}",
		"act.restrictions_done":    "Restricciones restauradas (paredes: {walls}, zonas: {zones})",
	},
	"fr": {
		"err.method_not_allowed":   "méthode non autorisée",
		"err.fetch_map":            "impossible de récupérer la carte actuelle : {error}",
		"err.no_segments_for_cp":   "la carte actuelle ne comporte aucune pièce (0 segment) — impossible de créer la sauvegarde de travail",
		"err.pack_cp":              "échec de l'archivage des fichiers de segmentation : {error}",
		"err.save_snapshot":        "échec de l'enregistrement de la disposition des pièces : {error}",
		"err.no_cp":                "aucune sauvegarde de travail de segmentation enregistrée",
		"err.restore_cp":           "échec de la restauration de la sauvegarde de travail : {error}",
		"err.no_cp_delete":         "aucune sauvegarde de travail à supprimer",
		"err.cp_required":          "créez d'abord une sauvegarde de travail de la segmentation (bouton « Créer » ci-dessus)",
		"err.must_dock_or_idle":    "l'aspirateur doit être sur sa base ou en attente (état actuel : {state})",
		"err.already_blue":         "la carte n'a déjà plus de pièces (carte bleue) — utilisez « 2. Segmenter la carte »",
		"err.clear_seg":            "échec de l'effacement de la segmentation de la carte : {error}",
		"err.must_dock_segment":    "l'aspirateur doit être sur sa station de charge pour segmenter la carte (état : {state})",
		"err.already_segmented":    "la carte comporte déjà des pièces — exécutez d'abord « 1. Effacer la segmentation »",
		"err.trigger_quirk":        "échec de l'exécution de manual_segment_map : {error}",
		"warn.segment_pending":     "La commande manual_segment_map a été envoyée, mais le firmware n'a pas encore renvoyé de pièces. Actualisez l'état dans quelques secondes.",
		"err.must_dock_transfer":   "l'aspirateur doit être sur sa base pour restaurer les pièces (état : {state})",
		"err.no_snapshot":          "aucune sauvegarde de travail de la disposition des pièces",
		"err.corrupt_snapshot":     "fichier de disposition des pièces corrompu ou vide dans la sauvegarde de travail",
		"err.no_rooms_transfer":    "la carte actuelle n'a pas encore de pièces — exécutez d'abord « 2. Segmenter la carte »",
		"warn.split_rejected":      "Division de {id} ({a} / {b}) refusée : {error}",
		"act.split_done":           "Segment {id} divisé entre '{a}' et '{b}'",
		"warn.split_no_change":     "La division du segment {id} ({a} / {b}) n'a pas modifié la carte",
		"warn.merge_rejected":      "Fusion {a}+{b} pour '{room}' refusée : {error}",
		"act.merge_done":           "Segments {a} + {b} fusionnés (pièce '{room}')",
		"warn.rename_failed":       "Échec du renommage du segment {id} -> '{name}' : {error}",
		"act.rename_done":          "Segment {id} renommé -> '{name}'",
		"warn.restrictions_failed": "Impossible de restaurer les murs/zones virtuels : {error}",
		"act.restrictions_done":    "Restrictions restaurées (murs : {walls}, zones : {zones})",
	},
	"zh": {
		"err.method_not_allowed":   "不允许的请求方法",
		"err.fetch_map":            "获取当前地图失败：{error}",
		"err.no_segments_for_cp":   "当前地图没有任何房间（0 个分区）— 无法创建分区工作备份",
		"err.pack_cp":              "打包分区文件失败：{error}",
		"err.save_snapshot":        "保存房间布局失败：{error}",
		"err.no_cp":                "没有已保存的分区工作备份",
		"err.restore_cp":           "恢复工作备份失败：{error}",
		"err.no_cp_delete":         "没有可删除的工作备份",
		"err.cp_required":          "请先创建分区工作备份（点击上方的“创建”按钮）",
		"err.must_dock_or_idle":    "扫地机器人必须处于充电座上或空闲状态（当前状态：{state}）",
		"err.already_blue":         "地图已无房间分区（蓝色地图）— 请使用“2. 划分地图”",
		"err.clear_seg":            "清除地图分区失败：{error}",
		"err.must_dock_segment":    "划分地图需要扫地机器人位于充电座上（当前状态：{state}）",
		"err.already_segmented":    "地图已有房间分区 — 请先执行“1. 清除分区”",
		"err.trigger_quirk":        "调用 manual_segment_map 失败：{error}",
		"warn.segment_pending":     "已发送 manual_segment_map 命令，但固件尚未返回房间分区。请几秒后刷新状态。",
		"err.must_dock_transfer":   "恢复房间需要扫地机器人位于充电座上（当前状态：{state}）",
		"err.no_snapshot":          "没有已保存的房间布局工作备份",
		"err.corrupt_snapshot":     "工作备份中的房间布局文件已损坏或为空",
		"err.no_rooms_transfer":    "当前地图尚无房间分区 — 请先执行“2. 划分地图”",
		"warn.split_rejected":      "分割 {id}（{a} / {b}）被拒绝：{error}",
		"act.split_done":           "已将分区 {id} 在 '{a}' 与 '{b}' 之间分割",
		"warn.split_no_change":     "分割分区 {id}（{a} / {b}）未改变地图",
		"warn.merge_rejected":      "合并 '{room}' 的 {a}+{b} 被拒绝：{error}",
		"act.merge_done":           "已合并分区 {a} + {b}（房间 '{room}'）",
		"warn.rename_failed":       "重命名分区 {id} -> '{name}' 失败：{error}",
		"act.rename_done":          "已重命名分区 {id} -> '{name}'",
		"warn.restrictions_failed": "恢复虚拟墙/禁区失败：{error}",
		"act.restrictions_done":    "已恢复限制区域（虚拟墙：{walls}，禁区：{zones}）",
	},
	"ko": {
		"err.method_not_allowed":   "허용되지 않는 메서드입니다",
		"err.fetch_map":            "현재 맵을 가져오지 못했습니다: {error}",
		"err.no_segments_for_cp":   "현재 맵에 방이 없습니다 (세그먼트 0개) — 분할 작업 백업을 생성할 수 없습니다",
		"err.pack_cp":              "분할 파일 압축 실패: {error}",
		"err.save_snapshot":        "방 레이아웃 저장 실패: {error}",
		"err.no_cp":                "저장된 분할 작업 백업이 없습니다",
		"err.restore_cp":           "작업 백업 복원 실패: {error}",
		"err.no_cp_delete":         "삭제할 작업 백업이 없습니다",
		"err.cp_required":          "먼저 분할 작업 백업을 생성하세요 (위의 “생성” 버튼)",
		"err.must_dock_or_idle":    "로봇청소기가 충전 독에 있거나 대기 상태여야 합니다 (현재 상태: {state})",
		"err.already_blue":         "맵에 이미 방이 없습니다 (파란색 맵) — “2. 맵 분할”을 사용하세요",
		"err.clear_seg":            "맵 분할 초기화 실패: {error}",
		"err.must_dock_segment":    "맵을 분할하려면 로봇청소기가 충전 독에 있어야 합니다 (상태: {state})",
		"err.already_segmented":    "맵에 이미 방이 있습니다 — 먼저 “1. 분할 초기화”를 실행하세요",
		"err.trigger_quirk":        "manual_segment_map 실행 실패: {error}",
		"warn.segment_pending":     "manual_segment_map 명령을 보냈지만 펌웨어가 아직 방 정보를 반환하지 않았습니다. 몇 초 후 상태를 새로고침하세요.",
		"err.must_dock_transfer":   "방을 복원하려면 로봇청소기가 충전 독에 있어야 합니다 (상태: {state})",
		"err.no_snapshot":          "저장된 방 레이아웃 작업 백업이 없습니다",
		"err.corrupt_snapshot":     "작업 백업의 방 레이아웃 파일이 손상되었거나 비어 있습니다",
		"err.no_rooms_transfer":    "현재 맵에 아직 방이 없습니다 — 먼저 “2. 맵 분할”을 실행하세요",
		"warn.split_rejected":      "세그먼트 {id} ({a} / {b}) 분할 거부됨: {error}",
		"act.split_done":           "세그먼트 {id}을(를) '{a}' 및 '{b}' 사이에서 분할했습니다",
		"warn.split_no_change":     "세그먼트 {id} ({a} / {b}) 분할이 맵을 변경하지 않았습니다",
		"warn.merge_rejected":      "'{room}'에 대한 {a}+{b} 병합 거부됨: {error}",
		"act.merge_done":           "세그먼트 {a} + {b} 병합 완료 (방 '{room}')",
		"warn.rename_failed":       "세그먼트 {id} -> '{name}' 이름 변경 실패: {error}",
		"act.rename_done":          "세그먼트 {id} -> '{name}' 이름 변경 완료",
		"warn.restrictions_failed": "가상 벽/금지 구역 복원 실패: {error}",
		"act.restrictions_done":    "제한 구역 복원 완료 (가상 벽: {walls}, 금지 구역: {zones})",
	},
	"ja": {
		"err.method_not_allowed":   "許可されていないメソッドです",
		"err.fetch_map":            "現在のマップの取得に失敗しました: {error}",
		"err.no_segments_for_cp":   "現在のマップに部屋がありません（0 セグメント）— 作業用バックアップを作成できません",
		"err.pack_cp":              "分割ファイルのアーカイブに失敗しました: {error}",
		"err.save_snapshot":        "部屋レイアウトの保存に失敗しました: {error}",
		"err.no_cp":                "保存された作業用バックアップがありません",
		"err.restore_cp":           "作業用バックアップの復元に失敗しました: {error}",
		"err.no_cp_delete":         "削除する作業用バックアップがありません",
		"err.cp_required":          "先に分割の作業用バックアップを作成してください（上の「作成」ボタン）",
		"err.must_dock_or_idle":    "ロボット掃除機がドックにあるか待機中である必要があります（現在の状態: {state}）",
		"err.already_blue":         "マップにはすでに部屋がありません（青マップ）—「2. マップを分割」を使用してください",
		"err.clear_seg":            "マップ分割のクリアに失敗しました: {error}",
		"err.must_dock_segment":    "マップを分割するにはロボット掃除機が充電ドックにある必要があります（状態: {state}）",
		"err.already_segmented":    "マップにはすでに部屋があります — 先に「1. 分割をクリア」を実行してください",
		"err.trigger_quirk":        "manual_segment_map の呼び出しに失敗しました: {error}",
		"warn.segment_pending":     "manual_segment_map コマンドを送信しましたが、ファームウェアがまだ部屋を返していません。数秒後に状態を更新してください。",
		"err.must_dock_transfer":   "部屋を復元するにはロボット掃除機が充電ドックにある必要があります（状態: {state}）",
		"err.no_snapshot":          "保存された部屋レイアウトの作業用バックアップがありません",
		"err.corrupt_snapshot":     "作業用バックアップ内の部屋レイアウトファイルが破損しているか空です",
		"err.no_rooms_transfer":    "現在のマップにはまだ部屋がありません — 先に「2. マップを分割」を実行してください",
		"warn.split_rejected":      "セグメント {id}（{a} / {b}）の分割が拒否されました: {error}",
		"act.split_done":           "セグメント {id} を '{a}' と '{b}' に分割しました",
		"warn.split_no_change":     "セグメント {id}（{a} / {b}）の分割でマップが変化しませんでした",
		"warn.merge_rejected":      "'{room}' の {a}+{b} 結合が拒否されました: {error}",
		"act.merge_done":           "セグメント {a} + {b} を結合しました（部屋 '{room}'）",
		"warn.rename_failed":       "セグメント {id} -> '{name}' の名前変更に失敗しました: {error}",
		"act.rename_done":          "セグメント {id} -> '{name}' に名前を変更しました",
		"warn.restrictions_failed": "バーチャルウォール／進入禁止エリアの復元に失敗しました: {error}",
		"act.restrictions_done":    "制限エリアを復元しました（壁: {walls}、ゾーン: {zones}）",
	},
})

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
	lang := sdk.RequestLang(r)
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, resegmentCatalog.T(lang, "err.method_not_allowed", nil))
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	auth := r.Header.Get("Authorization")
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	m, err := a.fetchMap(ctx, auth)
	if err != nil {
		sdk.WriteError(w, http.StatusBadGateway, resegmentCatalog.T(lang, "err.fetch_map", sdk.Params{"error": err}))
		return
	}
	vr, err := a.fetchRestrictions(ctx, auth)
	if err != nil {
		log.Printf("warning: failed to fetch virtual restrictions: %v", err)
	}
	snap := buildSnapshot(m, vr)
	if len(snap.Segments) == 0 {
		sdk.WriteError(w, http.StatusConflict, resegmentCatalog.T(lang, "err.no_segments_for_cp", nil))
		return
	}

	if err := os.MkdirAll(a.cfg.CheckpointDir, 0755); err != nil {
		sdk.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Backup ONLY segmentation-related files (PersistData_1.data, appproxy.map, robot.db) without touching last_map
	files, err := sdk.BackupRockroboFiles(ctx, a.cfg.RockroboDir, a.archivePath(), a.cfg.CheckpointFiles)
	if err != nil {
		sdk.WriteError(w, http.StatusInternalServerError, resegmentCatalog.T(lang, "err.pack_cp", sdk.Params{"error": err}))
		return
	}

	if err := sdk.WriteJSONFileAtomic(a.snapshotPath(), snap); err != nil {
		sdk.WriteError(w, http.StatusInternalServerError, resegmentCatalog.T(lang, "err.save_snapshot", sdk.Params{"error": err}))
		return
	}

	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"files":      files,
		"checkpoint": a.getCheckpointInfo(),
	})
}

func (a *App) handleRestoreCheckpoint(w http.ResponseWriter, r *http.Request) {
	lang := sdk.RequestLang(r)
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, resegmentCatalog.T(lang, "err.method_not_allowed", nil))
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if _, err := os.Stat(a.archivePath()); err != nil {
		sdk.WriteError(w, http.StatusNotFound, resegmentCatalog.T(lang, "err.no_cp", nil))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	if err := sdk.RestoreRockroboArchive(ctx, a.cfg.RockroboDir, a.archivePath(), a.cfg.RebootDelaySec); err != nil {
		sdk.WriteError(w, http.StatusInternalServerError, resegmentCatalog.T(lang, "err.restore_cp", sdk.Params{"error": err}))
		return
	}

	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"rebooting": true,
	})
}

func (a *App) handleDeleteCheckpoint(w http.ResponseWriter, r *http.Request) {
	lang := sdk.RequestLang(r)
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		sdk.WriteError(w, http.StatusMethodNotAllowed, resegmentCatalog.T(lang, "err.method_not_allowed", nil))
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
		sdk.WriteError(w, http.StatusNotFound, resegmentCatalog.T(lang, "err.no_cp_delete", nil))
		return
	}

	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"removed":    removed,
		"checkpoint": a.getCheckpointInfo(),
	})
}

func (a *App) handlePrepare(w http.ResponseWriter, r *http.Request) {
	lang := sdk.RequestLang(r)
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, resegmentCatalog.T(lang, "err.method_not_allowed", nil))
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	// Strict 1B enforcement: checkpoint must be created first!
	cp := a.getCheckpointInfo()
	if !cp.HasArchive || !cp.HasSnapshot {
		sdk.WriteError(w, http.StatusConflict, resegmentCatalog.T(lang, "err.cp_required", nil))
		return
	}

	auth := r.Header.Get("Authorization")
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	robotStatus, _, err := a.valetudo.FetchRobotStatus(ctx, auth)
	if err == nil && robotStatus != "docked" && robotStatus != "idle" && robotStatus != "paused" {
		sdk.WriteError(w, http.StatusConflict, resegmentCatalog.T(lang, "err.must_dock_or_idle", sdk.Params{"state": robotStatus}))
		return
	}

	if m, err := a.fetchMap(ctx, auth); err == nil {
		segs, _ := extractMapStats(m)
		if len(segs) == 0 {
			sdk.WriteError(w, http.StatusConflict, resegmentCatalog.T(lang, "err.already_blue", nil))
			return
		}
	}

	// Remove ONLY PersistData_1.data and appproxy.map, keeping last_map with newly scanned blue zones
	if err := sdk.RemoveRockroboFiles(ctx, a.cfg.RockroboDir, "last_map", []string{"PersistData_1.data", "appproxy.map"}, a.cfg.RebootDelaySec); err != nil {
		sdk.WriteError(w, http.StatusInternalServerError, resegmentCatalog.T(lang, "err.clear_seg", sdk.Params{"error": err}))
		return
	}

	sdk.WriteJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"rebooting": true,
	})
}

func (a *App) handleTriggerSegment(w http.ResponseWriter, r *http.Request) {
	lang := sdk.RequestLang(r)
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, resegmentCatalog.T(lang, "err.method_not_allowed", nil))
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()

	auth := r.Header.Get("Authorization")
	ctx, cancel := context.WithTimeout(r.Context(), 35*time.Second)
	defer cancel()

	robotStatus, _, err := a.valetudo.FetchRobotStatus(ctx, auth)
	if err == nil && robotStatus != "docked" {
		sdk.WriteError(w, http.StatusConflict, resegmentCatalog.T(lang, "err.must_dock_segment", sdk.Params{"state": robotStatus}))
		return
	}

	if m, err := a.fetchMap(ctx, auth); err == nil {
		segs, _ := extractMapStats(m)
		if len(segs) > 0 {
			sdk.WriteError(w, http.StatusConflict, resegmentCatalog.T(lang, "err.already_segmented", nil))
			return
		}
	}

	payload := map[string]string{
		"id":    a.cfg.ManualSegmentQuirk,
		"value": "trigger",
	}
	if _, err := a.valetudo.DoJSON(ctx, auth, http.MethodPut, "/api/v2/robot/capabilities/QuirksCapability", payload, nil); err != nil {
		sdk.WriteError(w, http.StatusBadGateway, resegmentCatalog.T(lang, "err.trigger_quirk", sdk.Params{"error": err}))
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
			"warning":       resegmentCatalog.T(lang, "warn.segment_pending", nil),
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
	lang := sdk.RequestLang(r)
	if r.Method != http.MethodPost {
		sdk.WriteError(w, http.StatusMethodNotAllowed, resegmentCatalog.T(lang, "err.method_not_allowed", nil))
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
		sdk.WriteError(w, http.StatusConflict, resegmentCatalog.T(lang, "err.must_dock_transfer", sdk.Params{"state": robotStatus}))
		return
	}

	snapRaw, err := os.ReadFile(a.snapshotPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			sdk.WriteError(w, http.StatusNotFound, resegmentCatalog.T(lang, "err.no_snapshot", nil))
			return
		}
		sdk.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var snap resegment.RoomSnapshot
	if err := json.Unmarshal(snapRaw, &snap); err != nil || len(snap.Segments) == 0 {
		sdk.WriteError(w, http.StatusBadRequest, resegmentCatalog.T(lang, "err.corrupt_snapshot", nil))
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
		sdk.WriteError(w, http.StatusConflict, resegmentCatalog.T(lang, "err.no_rooms_transfer", nil))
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
						labelA := labelOrID(mA.OldName, mA.OldID)
						labelB := labelOrID(mB.OldName, mB.OldID)
						if _, err := a.valetudo.DoJSON(ctx, auth, http.MethodPut, "/api/v2/robot/capabilities/MapSegmentEditCapability", splitBody, nil); err != nil {
							report.Warnings = append(report.Warnings, resegmentCatalog.T(lang, "warn.split_rejected", sdk.Params{"id": ns.ID, "a": labelA, "b": labelB, "error": err}))
							continue
						}
						nextMap, changed := a.pollUntilMapChanges(ctx, auth, prevSig, 7*time.Second)
						if changed {
							curMap = nextMap
							curSegs = buildNewSegmentSets(curMap)
							report.SplitsPerformed++
							report.Actions = append(report.Actions, resegmentCatalog.T(lang, "act.split_done", sdk.Params{"id": ns.ID, "a": labelA, "b": labelB}))
							didSplit = true
						} else {
							report.Warnings = append(report.Warnings, resegmentCatalog.T(lang, "warn.split_no_change", sdk.Params{"id": ns.ID, "a": labelA, "b": labelB}))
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
						roomLabel := labelOrID(snap.Segments[oldIdx].Name, snap.Segments[oldIdx].ID)
						if _, err := a.valetudo.DoJSON(ctx, auth, http.MethodPut, "/api/v2/robot/capabilities/MapSegmentEditCapability", mergeBody, nil); err != nil {
							report.Warnings = append(report.Warnings, resegmentCatalog.T(lang, "warn.merge_rejected", sdk.Params{"a": fa.ID, "b": fb.ID, "room": roomLabel, "error": err}))
							continue
						}
						nextMap, changed := a.pollUntilMapChanges(ctx, auth, prevSig, 7*time.Second)
						if changed {
							curMap = nextMap
							curSegs = buildNewSegmentSets(curMap)
							report.MergesPerformed++
							report.Actions = append(report.Actions, resegmentCatalog.T(lang, "act.merge_done", sdk.Params{"a": fa.ID, "b": fb.ID, "room": roomLabel}))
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
					report.Warnings = append(report.Warnings, resegmentCatalog.T(lang, "warn.rename_failed", sdk.Params{"id": segID, "name": targetName, "error": err2}))
					continue
				}
			}
			report.RenamedCount++
			report.Actions = append(report.Actions, resegmentCatalog.T(lang, "act.rename_done", sdk.Params{"id": segID, "name": targetName}))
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
			report.Warnings = append(report.Warnings, resegmentCatalog.T(lang, "warn.restrictions_failed", sdk.Params{"error": err}))
		} else {
			report.RestrictionsRestored = true
			report.Actions = append(report.Actions, resegmentCatalog.T(lang, "act.restrictions_done", sdk.Params{"walls": len(vrPayload.VirtualWalls), "zones": len(vrPayload.RestrictedZones)}))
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
