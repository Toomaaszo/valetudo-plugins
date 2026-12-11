(function () {
  "use strict";

  var SDK = window.ValetudoPluginsSDK;
  if (!SDK) return;

  var API = "/plugins-manager/api";
  var ICON_PLUGINS = "M20.5 11H19V7c0-1.1-.9-2-2-2h-4V3.5C13 2.12 11.88 1 10.5 1S8 2.12 8 3.5V5H4c-1.1 0-1.99.9-1.99 2v3.8H3.5c1.49 0 2.7 1.21 2.7 2.7s-1.21 2.7-2.7 2.7H2V20c0 1.1.9 2 2 2h3.8v-1.5c0-1.49 1.21-2.7 2.7-2.7 1.49 0 2.7 1.21 2.7 2.7V22H17c1.1 0 2-.9 2-2v-4h1.5c1.38 0 2.5-1.12 2.5-2.5S21.88 11 20.5 11z";

  var t = SDK.i18n.use("manager", {
    en: {
      "panel.title": "Valetudo Plugins Manager",
      "panel.subtitle": "Manage installed extensions (enable, disable, status)",
      "btn.reload": "Reload",
      "btn.enable": "Enable",
      "btn.disable": "Disable",
      "progress.scanning": "Scanning plugins directory...",
      "progress.starting": "Starting plugin {name}...",
      "progress.stopping": "Stopping plugin {name}...",
      "status.reloaded": "Reloaded plugin list ({count}).",
      "toast.reloaded": "Plugin list reloaded",
      "status.enabled": "Plugin \"{name}\" has been enabled. Refresh the page to update the interface.",
      "status.disabled": "Plugin \"{name}\" has been disabled. Refresh the page to update the interface.",
      "confirm.enable_title": "Enable plugin?",
      "confirm.enable_body": "Are you sure you want to enable plugin \"{name}\"?",
      "confirm.disable_title": "Disable plugin?",
      "confirm.disable_body": "Are you sure you want to disable plugin \"{name}\"?",
      "empty.title": "No plugins installed",
      "empty.description": "Add a plugin to /mnt/data/valetudo-plugins/plugins/ and click Reload.",
      "meta.id": "ID: {id}",
      "meta.routes": "View: {routes}",
      "meta.last_error": "Last error: {error}",
      "badge.disabled": "Disabled",
      "badge.active": "Active",
      "badge.error": "Error",
      "error.reload": "Reload failed: {error}",
      "error.toggle": "Failed to change plugin state: {error}",
      "error.load": "Failed to load plugin list: {error}"
    },
    pl: {
      "panel.title": "Menedżer pluginów Valetudo",
      "panel.subtitle": "Zarządzanie zainstalowanymi rozszerzeniami (włączanie, wyłączanie, status)",
      "btn.reload": "Przeładuj",
      "btn.enable": "Włącz",
      "btn.disable": "Wyłącz",
      "progress.scanning": "Skanowanie katalogu pluginów...",
      "progress.starting": "Uruchamianie pluginu {name}...",
      "progress.stopping": "Zatrzymywanie pluginu {name}...",
      "status.reloaded": "Przeładowano listę pluginów ({count}).",
      "toast.reloaded": "Przeładowano listę pluginów",
      "status.enabled": "Plugin „{name}” został włączony. Odśwież stronę, aby zaktualizować interfejs.",
      "status.disabled": "Plugin „{name}” został wyłączony. Odśwież stronę, aby zaktualizować interfejs.",
      "confirm.enable_title": "Włączyć plugin?",
      "confirm.enable_body": "Czy na pewno chcesz włączyć plugin „{name}”?",
      "confirm.disable_title": "Wyłączyć plugin?",
      "confirm.disable_body": "Czy na pewno chcesz wyłączyć plugin „{name}”?",
      "empty.title": "Brak zainstalowanych pluginów",
      "empty.description": "Dodaj plugin do katalogu /mnt/data/valetudo-plugins/plugins/ i kliknij Przeładuj.",
      "meta.id": "ID: {id}",
      "meta.routes": "Widok: {routes}",
      "meta.last_error": "Ostatni błąd: {error}",
      "badge.disabled": "Wyłączony",
      "badge.active": "Aktywny",
      "badge.error": "Błąd",
      "error.reload": "Błąd przeładowania: {error}",
      "error.toggle": "Błąd zmiany stanu pluginu: {error}",
      "error.load": "Nie udało się odczytać listy pluginów: {error}"
    },
    de: {
      "panel.title": "Valetudo-Plugin-Manager",
      "panel.subtitle": "Installierte Erweiterungen verwalten (Aktivieren, Deaktivieren, Status)",
      "btn.reload": "Neu laden",
      "btn.enable": "Aktivieren",
      "btn.disable": "Deaktivieren",
      "progress.scanning": "Plugin-Verzeichnis wird durchsucht...",
      "progress.starting": "Plugin {name} wird gestartet...",
      "progress.stopping": "Plugin {name} wird gestoppt...",
      "status.reloaded": "Plugin-Liste neu geladen ({count}).",
      "toast.reloaded": "Plugin-Liste neu geladen",
      "status.enabled": "Plugin „{name}“ wurde aktiviert. Aktualisieren Sie die Seite, um die Oberfläche zu erneuern.",
      "status.disabled": "Plugin „{name}“ wurde deaktiviert. Aktualisieren Sie die Seite, um die Oberfläche zu erneuern.",
      "confirm.enable_title": "Plugin aktivieren?",
      "confirm.enable_body": "Möchten Sie das Plugin „{name}“ wirklich aktivieren?",
      "confirm.disable_title": "Plugin deaktivieren?",
      "confirm.disable_body": "Möchten Sie das Plugin „{name}“ wirklich deaktivieren?",
      "empty.title": "Keine Plugins installiert",
      "empty.description": "Fügen Sie ein Plugin in /mnt/data/valetudo-plugins/plugins/ hinzu und klicken Sie auf Neu laden.",
      "meta.id": "ID: {id}",
      "meta.routes": "Ansicht: {routes}",
      "meta.last_error": "Letzter Fehler: {error}",
      "badge.disabled": "Deaktiviert",
      "badge.active": "Aktiv",
      "badge.error": "Fehler",
      "error.reload": "Neuladen fehlgeschlagen: {error}",
      "error.toggle": "Fehler beim Ändern des Plugin-Status: {error}",
      "error.load": "Plugin-Liste konnte nicht geladen werden: {error}"
    },
    es: {
      "panel.title": "Gestor de plugins de Valetudo",
      "panel.subtitle": "Gestionar extensiones instaladas (activar, desactivar, estado)",
      "btn.reload": "Recargar",
      "btn.enable": "Activar",
      "btn.disable": "Desactivar",
      "progress.scanning": "Escaneando el directorio de plugins...",
      "progress.starting": "Iniciando el plugin {name}...",
      "progress.stopping": "Deteniendo el plugin {name}...",
      "status.reloaded": "Lista de plugins recargada ({count}).",
      "toast.reloaded": "Lista de plugins recargada",
      "status.enabled": "El plugin «{name}» ha sido activado. Actualiza la página para refrescar la interfaz.",
      "status.disabled": "El plugin «{name}» ha sido desactivado. Actualiza la página para refrescar la interfaz.",
      "confirm.enable_title": "¿Activar plugin?",
      "confirm.enable_body": "¿Seguro que deseas activar el plugin «{name}»?",
      "confirm.disable_title": "¿Desactivar plugin?",
      "confirm.disable_body": "¿Seguro que deseas desactivar el plugin «{name}»?",
      "empty.title": "No hay plugins instalados",
      "empty.description": "Añade un plugin a /mnt/data/valetudo-plugins/plugins/ y haz clic en Recargar.",
      "meta.id": "ID: {id}",
      "meta.routes": "Vista: {routes}",
      "meta.last_error": "Último error: {error}",
      "badge.disabled": "Desactivado",
      "badge.active": "Activo",
      "badge.error": "Error",
      "error.reload": "Error al recargar: {error}",
      "error.toggle": "Error al cambiar el estado del plugin: {error}",
      "error.load": "No se pudo cargar la lista de plugins: {error}"
    },
    fr: {
      "panel.title": "Gestionnaire de plugins Valetudo",
      "panel.subtitle": "Gérer les extensions installées (activer, désactiver, état)",
      "btn.reload": "Recharger",
      "btn.enable": "Activer",
      "btn.disable": "Désactiver",
      "progress.scanning": "Analyse du répertoire des plugins...",
      "progress.starting": "Démarrage du plugin {name}...",
      "progress.stopping": "Arrêt du plugin {name}...",
      "status.reloaded": "Liste des plugins rechargée ({count}).",
      "toast.reloaded": "Liste des plugins rechargée",
      "status.enabled": "Le plugin « {name} » a été activé. Actualisez la page pour mettre à jour l'interface.",
      "status.disabled": "Le plugin « {name} » a été désactivé. Actualisez la page pour mettre à jour l'interface.",
      "confirm.enable_title": "Activer le plugin ?",
      "confirm.enable_body": "Voulez-vous vraiment activer le plugin « {name} » ?",
      "confirm.disable_title": "Désactiver le plugin ?",
      "confirm.disable_body": "Voulez-vous vraiment désactiver le plugin « {name} » ?",
      "empty.title": "Aucun plugin installé",
      "empty.description": "Ajoutez un plugin dans /mnt/data/valetudo-plugins/plugins/ puis cliquez sur Recharger.",
      "meta.id": "ID : {id}",
      "meta.routes": "Vue : {routes}",
      "meta.last_error": "Dernière erreur : {error}",
      "badge.disabled": "Désactivé",
      "badge.active": "Actif",
      "badge.error": "Erreur",
      "error.reload": "Échec du rechargement : {error}",
      "error.toggle": "Échec du changement d'état du plugin : {error}",
      "error.load": "Impossible de charger la liste des plugins : {error}"
    },
    zh: {
      "panel.title": "Valetudo 插件管理器",
      "panel.subtitle": "管理已安装的扩展插件（启用、禁用、状态）",
      "btn.reload": "重新加载",
      "btn.enable": "启用",
      "btn.disable": "禁用",
      "progress.scanning": "正在扫描插件目录...",
      "progress.starting": "正在启动插件 {name}...",
      "progress.stopping": "正在停止插件 {name}...",
      "status.reloaded": "已重新加载插件列表（{count}）。",
      "toast.reloaded": "插件列表已重新加载",
      "status.enabled": "插件“{name}”已启用。请刷新页面以更新界面。",
      "status.disabled": "插件“{name}”已禁用。请刷新页面以更新界面。",
      "confirm.enable_title": "启用插件？",
      "confirm.enable_body": "确定要启用插件“{name}”吗？",
      "confirm.disable_title": "禁用插件？",
      "confirm.disable_body": "确定要禁用插件“{name}”吗？",
      "empty.title": "未安装任何插件",
      "empty.description": "请将插件添加到 /mnt/data/valetudo-plugins/plugins/ 目录后点击“重新加载”。",
      "meta.id": "ID: {id}",
      "meta.routes": "视图: {routes}",
      "meta.last_error": "最近错误: {error}",
      "badge.disabled": "已禁用",
      "badge.active": "运行中",
      "badge.error": "错误",
      "error.reload": "重新加载失败：{error}",
      "error.toggle": "更改插件状态失败：{error}",
      "error.load": "读取插件列表失败：{error}"
    },
    ko: {
      "panel.title": "Valetudo 플러그인 관리자",
      "panel.subtitle": "설치된 확장 플러그인 관리 (활성화, 비활성화, 상태)",
      "btn.reload": "새로고침",
      "btn.enable": "활성화",
      "btn.disable": "비활성화",
      "progress.scanning": "플러그인 디렉터리 스캔 중...",
      "progress.starting": "{name} 플러그인 시작 중...",
      "progress.stopping": "{name} 플러그인 중지 중...",
      "status.reloaded": "플러그인 목록을 다시 불러왔습니다 ({count}).",
      "toast.reloaded": "플러그인 목록을 다시 불러왔습니다",
      "status.enabled": "“{name}” 플러그인이 활성화되었습니다. 인터페이스를 업데이트하려면 페이지를 새로고침하세요.",
      "status.disabled": "“{name}” 플러그인이 비활성화되었습니다. 인터페이스를 업데이트하려면 페이지를 새로고침하세요.",
      "confirm.enable_title": "플러그인을 활성화하시겠습니까?",
      "confirm.enable_body": "“{name}” 플러그인을 활성화하시겠습니까?",
      "confirm.disable_title": "플러그인을 비활성화하시겠습니까?",
      "confirm.disable_body": "“{name}” 플러그인을 비활성화하시겠습니까?",
      "empty.title": "설치된 플러그인 없음",
      "empty.description": "/mnt/data/valetudo-plugins/plugins/ 디렉터리에 플러그인을 추가한 후 새로고침을 클릭하세요.",
      "meta.id": "ID: {id}",
      "meta.routes": "화면: {routes}",
      "meta.last_error": "최근 오류: {error}",
      "badge.disabled": "비활성화됨",
      "badge.active": "활성",
      "badge.error": "오류",
      "error.reload": "다시 불러오기 실패: {error}",
      "error.toggle": "플러그인 상태 변경 실패: {error}",
      "error.load": "플러그인 목록을 불러오지 못했습니다: {error}"
    },
    ja: {
      "panel.title": "Valetudo プラグインマネージャー",
      "panel.subtitle": "インストール済み拡張機能の管理（有効化・無効化・ステータス）",
      "btn.reload": "再読み込み",
      "btn.enable": "有効化",
      "btn.disable": "無効化",
      "progress.scanning": "プラグインディレクトリをスキャン中...",
      "progress.starting": "プラグイン {name} を起動中...",
      "progress.stopping": "プラグイン {name} を停止中...",
      "status.reloaded": "プラグイン一覧を再読み込みしました（{count}）。",
      "toast.reloaded": "プラグイン一覧を再読み込みしました",
      "status.enabled": "プラグイン「{name}」を有効にしました。画面を更新するにはページを再読み込みしてください。",
      "status.disabled": "プラグイン「{name}」を無効にしました。画面を更新するにはページを再読み込みしてください。",
      "confirm.enable_title": "プラグインを有効にしますか？",
      "confirm.enable_body": "プラグイン「{name}」を有効にしてもよろしいですか？",
      "confirm.disable_title": "プラグインを無効にしますか？",
      "confirm.disable_body": "プラグイン「{name}」を無効にしてもよろしいですか？",
      "empty.title": "プラグインがインストールされていません",
      "empty.description": "/mnt/data/valetudo-plugins/plugins/ にプラグインを追加して「再読み込み」をクリックしてください。",
      "meta.id": "ID: {id}",
      "meta.routes": "表示先: {routes}",
      "meta.last_error": "最新のエラー: {error}",
      "badge.disabled": "無効",
      "badge.active": "有効",
      "badge.error": "エラー",
      "error.reload": "再読み込みに失敗しました: {error}",
      "error.toggle": "プラグインの状態変更に失敗しました: {error}",
      "error.load": "プラグイン一覧の読み込みに失敗しました: {error}"
    }
  });

  var state = {
    busy: false,
    plugins: []
  };

  SDK.registerPanel({
    id: "valetudo-plugins-manager",
    routes: ["#/options/valetudo"],
    order: 50,
    title: t("panel.title"),
    subtitle: t("panel.subtitle"),

    mount: function (ctx) {
      var rowsHost = document.createElement("div");
      ctx.list.appendChild(rowsHost);

      var reloadBtn = SDK.ui.button(t("btn.reload"), "text", function () {
        if (state.busy) return;
        state.busy = true;
        ctx.setProgress(null, t("progress.scanning"));
        SDK.apiFetch(API + "/plugins/reload", { method: "POST" })
          .then(function (data) {
            state.plugins = data.plugins || [];
            renderRows();
            ctx.setStatus(t("status.reloaded", { count: state.plugins.length }), "success");
            SDK.notify(t("toast.reloaded"), "success");
          })
          .catch(function (err) {
            ctx.setStatus(t("error.reload", { error: err.message }), "error");
          })
          .finally(function () {
            state.busy = false;
            ctx.clearProgress();
          });
      });
      ctx.headerActions.appendChild(reloadBtn);

      function handleToggle(plugin) {
        if (state.busy) return;
        var nextEnabled = !plugin.enabled;
        var displayName = SDK.i18n.localizeManifest(plugin).name;
        SDK.confirm(
          t(nextEnabled ? "confirm.enable_title" : "confirm.disable_title"),
          t(nextEnabled ? "confirm.enable_body" : "confirm.disable_body", { name: displayName })
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          ctx.setProgress(null, t(nextEnabled ? "progress.starting" : "progress.stopping", { name: displayName }));
          SDK.apiFetch(API + "/plugins/toggle", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ id: plugin.id, enabled: nextEnabled })
          })
            .then(function (data) {
              state.plugins = data.plugins || [];
              renderRows();
              var msg = t(nextEnabled ? "status.enabled" : "status.disabled", { name: displayName });
              ctx.setStatus(msg, "success");
              SDK.notify(msg, "success");
            })
            .catch(function (err) {
              ctx.setStatus(t("error.toggle", { error: err.message }), "error");
            })
            .finally(function () {
              state.busy = false;
              ctx.clearProgress();
            });
        });
      }

      function renderRows() {
        while (rowsHost.firstChild) rowsHost.removeChild(rowsHost.firstChild);

        if (state.plugins.length === 0) {
          var emptyRow = SDK.ui.row({
            icon: ICON_PLUGINS,
            title: t("empty.title"),
            description: t("empty.description")
          });
          rowsHost.appendChild(emptyRow.el);
          ctx.refreshTheme();
          return;
        }

        state.plugins.forEach(function (pl, idx) {
          if (idx > 0) rowsHost.appendChild(SDK.ui.divider());

          var loc = SDK.i18n.localizeManifest(pl);

          var toggleBtn = SDK.ui.button(
            t(pl.enabled ? "btn.disable" : "btn.enable"),
            pl.enabled ? "warning" : "primary",
            function () { handleToggle(pl); }
          );
          toggleBtn.disabled = state.busy;

          var descParts = [];
          if (loc.description) descParts.push(loc.description);
          descParts.push(t("meta.id", { id: pl.id + (pl.version ? " v" + pl.version : "") }));
          if (pl.routes && pl.routes.length > 0) {
            descParts.push(t("meta.routes", { routes: pl.routes.join(", ") }));
          }
          if (pl.last_error) {
            descParts.push(t("meta.last_error", { error: pl.last_error }));
          }

          var row = SDK.ui.row({
            icon: ICON_PLUGINS,
            title: loc.name,
            description: descParts.join(" | "),
            actionEl: toggleBtn
          });

          var badgeText = !pl.enabled ? t("badge.disabled") : pl.running ? t("badge.active") : t("badge.error");
          var badgeVariant = !pl.enabled ? "muted" : pl.running ? "ok" : "error";
          row.titleEl.appendChild(SDK.ui.badge(badgeText, badgeVariant));

          rowsHost.appendChild(row.el);
        });

        ctx.refreshTheme();
      }

      ctx._load = function () {
        SDK.apiFetch(API + "/plugins", { method: "GET" })
          .then(function (data) {
            state.plugins = data.plugins || [];
            renderRows();
          })
          .catch(function (err) {
            ctx.setStatus(t("error.load", { error: err.message }), "error");
          });
      };
    },

    onShow: function (ctx) {
      if (typeof ctx._load === "function") ctx._load();
    }
  });
})();
