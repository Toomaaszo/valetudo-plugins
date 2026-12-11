(function () {
  "use strict";

  var SDK = window.ValetudoPluginsSDK;
  if (!SDK) return;

  var API = "/plugins/map-backup/api";
  var ICON_SAVE = "M17 3H5c-1.11 0-2 .9-2 2v14c0 1.1.89 2 2 2h14c1.1 0 2-.9 2-2V7zm-5 16c-1.66 0-3-1.34-3-3s1.34-3 3-3 3 1.34 3 3-1.34 3-3 3m3-10H5V5h10z";

  var t = SDK.i18n.use("map-backup", {
    en: {
      "panel.title": "Map Backup & Restore",
      "panel.subtitle": "Full 1:1 map archive (multi-version)",
      "control.title": "Full map backups",
      "control.description": "Complete 1:1 set: last_map, user_map*, PersistData*, appproxy.map, ChargerPos/StartPos, slam_info/Rotater, robot.db",
      "control.select_aria": "Select full map backup",
      "control.empty_list": "-- No full map backups --",
      "control.select_placeholder": "-- Select a backup from archive --",
      "progress.creating": "Creating full 1:1 map backup...",
      "status.creating": "Creating full backup...",
      "status.created": "Created full 1:1 map backup: {filename}",
      "confirm.restore_title": "Restore full 1:1 map?",
      "confirm.restore_body": "Are you sure you want to restore the full map from \"{filename}\"? The vacuum will reboot.",
      "status.restoring": "Restoring full map and rebooting vacuum...",
      "status.restored": "Restored \"{filename}\". Vacuum is rebooting...",
      "confirm.delete_title": "Delete backup from archive?",
      "confirm.delete_body": "Are you sure you want to permanently delete backup \"{filename}\"?",
      "progress.deleting": "Deleting backup...",
      "status.deleted": "Deleted backup: {filename}",
      "error.load": "Failed to load backup list: {error}",
      "error.create": "Failed to create backup: {error}",
      "error.restore": "Failed to restore backup: {error}",
      "error.delete": "Failed to delete backup: {error}"
    },
    pl: {
      "panel.title": "Kopie zapasowe i przywracanie mapy",
      "panel.subtitle": "Pełne archiwum mapy 1:1 (wiele wersji)",
      "control.title": "Kopie zapasowe pełnej mapy",
      "control.description": "Komplet 1:1: last_map, user_map*, PersistData*, appproxy.map, ChargerPos/StartPos, slam_info/Rotater, robot.db",
      "control.select_aria": "Wybór kopii zapasowej pełnej mapy",
      "control.empty_list": "-- Brak kopii pełnej mapy --",
      "control.select_placeholder": "-- Wybierz kopię z archiwum --",
      "progress.creating": "Tworzenie pełnej kopii zapasowej mapy 1:1...",
      "status.creating": "Tworzenie pełnej kopii zapasowej...",
      "status.created": "Utworzono pełną kopię mapy 1:1: {filename}",
      "confirm.restore_title": "Przywrócić pełną mapę 1:1?",
      "confirm.restore_body": "Czy na pewno chcesz przywrócić pełną mapę z pliku „{filename}”? Odkurzacz uruchomi się ponownie.",
      "status.restoring": "Przywracanie pełnej mapy i restartowanie odkurzacza...",
      "status.restored": "Przywrócono „{filename}”. Odkurzacz uruchamia się ponownie...",
      "confirm.delete_title": "Usunąć kopię z archiwum?",
      "confirm.delete_body": "Czy na pewno chcesz trwale usunąć kopię „{filename}”?",
      "progress.deleting": "Usuwanie kopii zapasowej...",
      "status.deleted": "Usunięto kopię zapasową: {filename}",
      "error.load": "Błąd odczytu listy kopii: {error}",
      "error.create": "Błąd tworzenia kopii: {error}",
      "error.restore": "Błąd przywracania kopii: {error}",
      "error.delete": "Błąd usuwania kopii: {error}"
    },
    de: {
      "panel.title": "Kartensicherung & Wiederherstellung",
      "panel.subtitle": "Vollständiges 1:1-Kartenarchiv (mehrere Versionen)",
      "control.title": "Vollständige Kartensicherungen",
      "control.description": "Komplettes 1:1-Set: last_map, user_map*, PersistData*, appproxy.map, ChargerPos/StartPos, slam_info/Rotater, robot.db",
      "control.select_aria": "Vollständige Kartensicherung auswählen",
      "control.empty_list": "-- Keine vollständigen Kartensicherungen --",
      "control.select_placeholder": "-- Sicherung aus dem Archiv wählen --",
      "progress.creating": "Vollständige 1:1-Kartensicherung wird erstellt...",
      "status.creating": "Vollständige Sicherung wird erstellt...",
      "status.created": "Vollständige 1:1-Kartensicherung erstellt: {filename}",
      "confirm.restore_title": "Vollständige 1:1-Karte wiederherstellen?",
      "confirm.restore_body": "Möchten Sie die vollständige Karte aus „{filename}“ wirklich wiederherstellen? Der Saugroboter wird neu gestartet.",
      "status.restoring": "Vollständige Karte wird wiederhergestellt und Saugroboter neu gestartet...",
      "status.restored": "„{filename}“ wiederhergestellt. Saugroboter startet neu...",
      "confirm.delete_title": "Sicherung aus dem Archiv löschen?",
      "confirm.delete_body": "Möchten Sie die Sicherung „{filename}“ wirklich dauerhaft löschen?",
      "progress.deleting": "Sicherung wird gelöscht...",
      "status.deleted": "Sicherung gelöscht: {filename}",
      "error.load": "Sicherungsliste konnte nicht geladen werden: {error}",
      "error.create": "Fehler beim Erstellen der Sicherung: {error}",
      "error.restore": "Fehler beim Wiederherstellen der Sicherung: {error}",
      "error.delete": "Fehler beim Löschen der Sicherung: {error}"
    },
    es: {
      "panel.title": "Copia de seguridad y restauración del mapa",
      "panel.subtitle": "Archivo completo 1:1 del mapa (múltiples versiones)",
      "control.title": "Copias de seguridad del mapa completo",
      "control.description": "Conjunto completo 1:1: last_map, user_map*, PersistData*, appproxy.map, ChargerPos/StartPos, slam_info/Rotater, robot.db",
      "control.select_aria": "Seleccionar copia de seguridad del mapa completo",
      "control.empty_list": "-- Sin copias del mapa completo --",
      "control.select_placeholder": "-- Selecciona una copia del archivo --",
      "progress.creating": "Creando copia de seguridad completa 1:1 del mapa...",
      "status.creating": "Creando copia de seguridad completa...",
      "status.created": "Copia de seguridad completa 1:1 del mapa creada: {filename}",
      "confirm.restore_title": "¿Restaurar mapa completo 1:1?",
      "confirm.restore_body": "¿Seguro que deseas restaurar el mapa completo desde «{filename}»? El robot aspirador se reiniciará.",
      "status.restoring": "Restaurando el mapa completo y reiniciando el robot...",
      "status.restored": "«{filename}» restaurado. El robot aspirador se está reiniciando...",
      "confirm.delete_title": "¿Eliminar copia del archivo?",
      "confirm.delete_body": "¿Seguro que deseas eliminar permanentemente la copia «{filename}»?",
      "progress.deleting": "Eliminando copia de seguridad...",
      "status.deleted": "Copia de seguridad eliminada: {filename}",
      "error.load": "Error al cargar la lista de copias: {error}",
      "error.create": "Error al crear la copia de seguridad: {error}",
      "error.restore": "Error al restaurar la copia de seguridad: {error}",
      "error.delete": "Error al eliminar la copia de seguridad: {error}"
    },
    fr: {
      "panel.title": "Sauvegarde et restauration de la carte",
      "panel.subtitle": "Archive complète 1:1 de la carte (versions multiples)",
      "control.title": "Sauvegardes complètes de la carte",
      "control.description": "Ensemble complet 1:1 : last_map, user_map*, PersistData*, appproxy.map, ChargerPos/StartPos, slam_info/Rotater, robot.db",
      "control.select_aria": "Sélectionner une sauvegarde complète de la carte",
      "control.empty_list": "-- Aucune sauvegarde de carte complète --",
      "control.select_placeholder": "-- Sélectionner une sauvegarde dans l'archive --",
      "progress.creating": "Création de la sauvegarde complète 1:1 de la carte...",
      "status.creating": "Création de la sauvegarde complète...",
      "status.created": "Sauvegarde complète 1:1 de la carte créée : {filename}",
      "confirm.restore_title": "Restaurer la carte complète 1:1 ?",
      "confirm.restore_body": "Voulez-vous vraiment restaurer la carte complète depuis « {filename} » ? L'aspirateur va redémarrer.",
      "status.restoring": "Restauration de la carte complète et redémarrage de l'aspirateur...",
      "status.restored": "« {filename} » restaurée. L'aspirateur redémarre...",
      "confirm.delete_title": "Supprimer la sauvegarde de l'archive ?",
      "confirm.delete_body": "Voulez-vous vraiment supprimer définitivement la sauvegarde « {filename} » ?",
      "progress.deleting": "Suppression de la sauvegarde...",
      "status.deleted": "Sauvegarde supprimée : {filename}",
      "error.load": "Impossible de charger la liste des sauvegardes : {error}",
      "error.create": "Échec de la création de la sauvegarde : {error}",
      "error.restore": "Échec de la restauration de la sauvegarde : {error}",
      "error.delete": "Échec de la suppression de la sauvegarde : {error}"
    },
    zh: {
      "panel.title": "地图备份与恢复",
      "panel.subtitle": "完整 1:1 地图归档（多版本）",
      "control.title": "完整地图备份",
      "control.description": "完整 1:1 文件集：last_map, user_map*, PersistData*, appproxy.map, ChargerPos/StartPos, slam_info/Rotater, robot.db",
      "control.select_aria": "选择完整地图备份",
      "control.empty_list": "-- 暂无完整地图备份 --",
      "control.select_placeholder": "-- 从归档中选择备份 --",
      "progress.creating": "正在创建完整 1:1 地图备份...",
      "status.creating": "正在创建完整备份...",
      "status.created": "已创建完整 1:1 地图备份：{filename}",
      "confirm.restore_title": "恢复完整 1:1 地图？",
      "confirm.restore_body": "确定要从“{filename}”恢复完整地图吗？扫地机器人将会重启。",
      "status.restoring": "正在恢复完整地图并重启扫地机器人...",
      "status.restored": "已恢复“{filename}”，扫地机器人正在重启...",
      "confirm.delete_title": "从归档中删除备份？",
      "confirm.delete_body": "确定要永久删除备份“{filename}”吗？",
      "progress.deleting": "正在删除备份...",
      "status.deleted": "已删除备份：{filename}",
      "error.load": "读取备份列表失败：{error}",
      "error.create": "创建备份失败：{error}",
      "error.restore": "恢复备份失败：{error}",
      "error.delete": "删除备份失败：{error}"
    },
    ko: {
      "panel.title": "맵 백업 및 복원",
      "panel.subtitle": "전체 1:1 맵 아카이브 (다중 버전)",
      "control.title": "전체 맵 백업",
      "control.description": "전체 1:1 세트: last_map, user_map*, PersistData*, appproxy.map, ChargerPos/StartPos, slam_info/Rotater, robot.db",
      "control.select_aria": "전체 맵 백업 선택",
      "control.empty_list": "-- 전체 맵 백업 없음 --",
      "control.select_placeholder": "-- 아카이브에서 백업 선택 --",
      "progress.creating": "전체 1:1 맵 백업 생성 중...",
      "status.creating": "전체 백업 생성 중...",
      "status.created": "전체 1:1 맵 백업이 생성되었습니다: {filename}",
      "confirm.restore_title": "전체 1:1 맵을 복원하시겠습니까?",
      "confirm.restore_body": "“{filename}”에서 전체 맵을 복원하시겠습니까? 로봇청소기가 재부팅됩니다.",
      "status.restoring": "전체 맵 복원 및 로봇청소기 재부팅 중...",
      "status.restored": "“{filename}” 복원 완료. 로봇청소기가 재부팅 중입니다...",
      "confirm.delete_title": "아카이브에서 백업을 삭제하시겠습니까?",
      "confirm.delete_body": "백업 “{filename}”을(를) 영구적으로 삭제하시겠습니까?",
      "progress.deleting": "백업 삭제 중...",
      "status.deleted": "백업이 삭제되었습니다: {filename}",
      "error.load": "백업 목록을 불러오지 못했습니다: {error}",
      "error.create": "백업 생성 실패: {error}",
      "error.restore": "백업 복원 실패: {error}",
      "error.delete": "백업 삭제 실패: {error}"
    },
    ja: {
      "panel.title": "マップのバックアップと復元",
      "panel.subtitle": "完全な 1:1 マップアーカイブ（複数バージョン）",
      "control.title": "完全なマップバックアップ",
      "control.description": "完全な 1:1 セット: last_map, user_map*, PersistData*, appproxy.map, ChargerPos/StartPos, slam_info/Rotater, robot.db",
      "control.select_aria": "完全なマップバックアップを選択",
      "control.empty_list": "-- 完全なマップバックアップはありません --",
      "control.select_placeholder": "-- アーカイブからバックアップを選択 --",
      "progress.creating": "完全な 1:1 マップバックアップを作成中...",
      "status.creating": "完全なバックアップを作成中...",
      "status.created": "完全な 1:1 マップバックアップを作成しました: {filename}",
      "confirm.restore_title": "完全な 1:1 マップを復元しますか？",
      "confirm.restore_body": "「{filename}」から完全なマップを復元してもよろしいですか？ロボット掃除機が再起動します。",
      "status.restoring": "完全なマップを復元してロボット掃除機を再起動しています...",
      "status.restored": "「{filename}」を復元しました。ロボット掃除機を再起動しています...",
      "confirm.delete_title": "アーカイブからバックアップを削除しますか？",
      "confirm.delete_body": "バックアップ「{filename}」を完全に削除してもよろしいですか？",
      "progress.deleting": "バックアップを削除中...",
      "status.deleted": "バックアップを削除しました: {filename}",
      "error.load": "バックアップ一覧の読み込みに失敗しました: {error}",
      "error.create": "バックアップの作成に失敗しました: {error}",
      "error.restore": "バックアップの復元に失敗しました: {error}",
      "error.delete": "バックアップの削除に失敗しました: {error}"
    }
  });

  var state = {
    busy: false,
    backups: [],
    selected: ""
  };

  SDK.registerPanel({
    id: "map-backup",
    routes: ["#/options/map_management"],
    order: 20,
    title: t("panel.title"),
    subtitle: t("panel.subtitle"),

    mount: function (ctx) {
      var backupCtl = SDK.ui.backupControl({
        mode: "multi",
        icon: ICON_SAVE,
        title: t("control.title"),
        description: t("control.description"),
        selectAriaLabel: t("control.select_aria"),
        onSelect: function (val) {
          state.selected = val;
          updateControls();
        },
        onCreate: handleCreate,
        onRestore: handleRestore,
        onDelete: handleDelete
      });

      ctx.list.appendChild(backupCtl.el);

      function updateControls() {
        if (!state.backups.some(function (b) { return b.filename === state.selected; })) {
          state.selected = "";
        }
        var items = state.backups.map(function (b) {
          var sz = SDK.formatBytes(b.size);
          return {
            value: b.filename,
            label: b.date + " — " + b.filename + (sz ? " (" + sz + ")" : "")
          };
        });
        backupCtl.setItems(items, state.selected, t("control.empty_list"), t("control.select_placeholder"));
        backupCtl.setDisabled({
          busy: state.busy,
          canCreate: true,
          canRestore: Boolean(state.selected),
          canDelete: Boolean(state.selected)
        });
      }

      function loadBackups() {
        return SDK.apiFetch(API + "/backups", { method: "GET" })
          .then(function (data) {
            state.backups = Array.isArray(data.backups) ? data.backups : [];
            updateControls();
          })
          .catch(function (err) {
            ctx.setStatus(t("error.load", { error: err.message }), "error");
          });
      }

      function handleCreate() {
        if (state.busy) return;
        state.busy = true;
        updateControls();
        ctx.setProgress(null, t("progress.creating"));
        ctx.setStatus(t("status.creating"), "info");

        SDK.apiFetch(API + "/backup", { method: "POST" })
          .then(function (data) {
            state.backups = Array.isArray(data.backups) ? data.backups : state.backups;
            if (data.filename) state.selected = data.filename;
            var msg = t("status.created", { filename: data.filename || "OK" });
            ctx.setStatus(msg, "success");
            SDK.notify(msg, "success");
          })
          .catch(function (err) {
            ctx.setStatus(t("error.create", { error: err.message }), "error");
          })
          .finally(function () {
            state.busy = false;
            ctx.clearProgress();
            updateControls();
          });
      }

      function handleRestore() {
        if (state.busy || !state.selected) return;
        var target = state.selected;
        SDK.confirm(
          t("confirm.restore_title"),
          t("confirm.restore_body", { filename: target })
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setStatus(t("status.restoring"), "info");

          SDK.apiFetch(API + "/restore", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ filename: target })
          })
            .then(function () {
              ctx.setStatus(t("status.restored", { filename: target }), "success");
              SDK.pollUntilOnline(ctx);
            })
            .catch(function (err) {
              state.busy = false;
              ctx.clearProgress();
              ctx.setStatus(t("error.restore", { error: err.message }), "error");
              updateControls();
            });
        });
      }

      function handleDelete() {
        if (state.busy || !state.selected) return;
        var target = state.selected;
        SDK.confirm(
          t("confirm.delete_title"),
          t("confirm.delete_body", { filename: target })
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setProgress(null, t("progress.deleting"));

          SDK.apiFetch(API + "/backups/delete", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ filename: target })
          })
            .then(function (data) {
              state.selected = "";
              state.backups = Array.isArray(data.backups) ? data.backups : [];
              var msg = t("status.deleted", { filename: target });
              ctx.setStatus(msg, "success");
              SDK.notify(msg, "success");
            })
            .catch(function (err) {
              ctx.setStatus(t("error.delete", { error: err.message }), "error");
            })
            .finally(function () {
              state.busy = false;
              ctx.clearProgress();
              updateControls();
            });
        });
      }

      ctx._load = loadBackups;
      updateControls();
    },

    onShow: function (ctx) {
      if (typeof ctx._load === "function") ctx._load();
    }
  });
})();
