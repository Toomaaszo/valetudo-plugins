(function () {
  "use strict";

  var SDK = window.ValetudoPluginsSDK;
  if (!SDK) return;

  var API = "/plugins/template-plugin/api";
  var ICON_DEFAULT = "M12 2a10 10 0 1 0 10 10A10 10 0 0 0 12 2m1 15h-2v-6h2zm0-8h-2V7h2z";

  var t = SDK.i18n.use("template-plugin", {
    en: {
      "panel.title": "Template Plugin",
      "panel.subtitle": "Plugin description",
      "panel.status_subtitle": "Vacuum status: {status}",
      "btn.execute": "Run",
      "row.title": "Sample action",
      "row.description": "Description of the sample plugin action",
      "confirm.title": "Confirmation",
      "confirm.body": "Are you sure you want to run this action?",
      "progress.running": "Running action...",
      "status.done": "Done",
      "error.failed": "Error: {error}"
    },
    pl: {
      "panel.title": "Szablon pluginu",
      "panel.subtitle": "Opis działania pluginu",
      "panel.status_subtitle": "Stan odkurzacza: {status}",
      "btn.execute": "Wykonaj",
      "row.title": "Przykładowa akcja",
      "row.description": "Opis przykładowej akcji pluginu",
      "confirm.title": "Potwierdzenie",
      "confirm.body": "Czy na pewno chcesz wykonać tę akcję?",
      "progress.running": "Wykonywanie akcji...",
      "status.done": "Gotowe",
      "error.failed": "Błąd: {error}"
    },
    de: {
      "panel.title": "Plugin-Vorlage",
      "panel.subtitle": "Beschreibung des Plugins",
      "panel.status_subtitle": "Saugroboter-Status: {status}",
      "btn.execute": "Ausführen",
      "row.title": "Beispielaktion",
      "row.description": "Beschreibung der Beispielaktion des Plugins",
      "confirm.title": "Bestätigung",
      "confirm.body": "Möchten Sie diese Aktion wirklich ausführen?",
      "progress.running": "Aktion wird ausgeführt...",
      "status.done": "Fertig",
      "error.failed": "Fehler: {error}"
    },
    es: {
      "panel.title": "Plugin de plantilla",
      "panel.subtitle": "Descripción del plugin",
      "panel.status_subtitle": "Estado del robot: {status}",
      "btn.execute": "Ejecutar",
      "row.title": "Acción de ejemplo",
      "row.description": "Descripción de la acción de ejemplo del plugin",
      "confirm.title": "Confirmación",
      "confirm.body": "¿Seguro que deseas ejecutar esta acción?",
      "progress.running": "Ejecutando acción...",
      "status.done": "Listo",
      "error.failed": "Error: {error}"
    },
    fr: {
      "panel.title": "Modèle de plugin",
      "panel.subtitle": "Description du plugin",
      "panel.status_subtitle": "État de l'aspirateur : {status}",
      "btn.execute": "Exécuter",
      "row.title": "Action d'exemple",
      "row.description": "Description de l'action d'exemple du plugin",
      "confirm.title": "Confirmation",
      "confirm.body": "Voulez-vous vraiment exécuter cette action ?",
      "progress.running": "Exécution de l'action...",
      "status.done": "Terminé",
      "error.failed": "Erreur : {error}"
    },
    zh: {
      "panel.title": "插件模板",
      "panel.subtitle": "插件功能说明",
      "panel.status_subtitle": "扫地机器人状态：{status}",
      "btn.execute": "执行",
      "row.title": "示例操作",
      "row.description": "插件示例操作说明",
      "confirm.title": "确认",
      "confirm.body": "确定要执行此操作吗？",
      "progress.running": "正在执行操作...",
      "status.done": "完成",
      "error.failed": "错误：{error}"
    },
    ko: {
      "panel.title": "템플릿 플러그인",
      "panel.subtitle": "플러그인 설명",
      "panel.status_subtitle": "로봇청소기 상태: {status}",
      "btn.execute": "실행",
      "row.title": "샘플 작업",
      "row.description": "플러그인 샘플 작업 설명",
      "confirm.title": "확인",
      "confirm.body": "이 작업을 실행하시겠습니까?",
      "progress.running": "작업 실행 중...",
      "status.done": "완료",
      "error.failed": "오류: {error}"
    },
    ja: {
      "panel.title": "テンプレートプラグイン",
      "panel.subtitle": "プラグインの説明",
      "panel.status_subtitle": "ロボット掃除機の状態: {status}",
      "btn.execute": "実行",
      "row.title": "サンプルアクション",
      "row.description": "プラグインのサンプルアクションの説明",
      "confirm.title": "確認",
      "confirm.body": "このアクションを実行してもよろしいですか？",
      "progress.running": "アクションを実行中...",
      "status.done": "完了",
      "error.failed": "エラー: {error}"
    }
  });

  var state = { busy: false };

  SDK.registerPanel({
    id: "template-plugin",
    routes: ["#/options/valetudo"],
    order: 100,
    title: t("panel.title"),
    subtitle: t("panel.subtitle"),

    mount: function (ctx) {
      var actionBtn = SDK.ui.button(t("btn.execute"), "primary", handleAction);
      var row = SDK.ui.row({
        icon: ICON_DEFAULT,
        title: t("row.title"),
        description: t("row.description"),
        actionEl: actionBtn
      });
      ctx.list.appendChild(row.el);

      function handleAction() {
        if (state.busy) return;
        SDK.confirm(t("confirm.title"), t("confirm.body")).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          actionBtn.disabled = true;
          ctx.setProgress(null, t("progress.running"));

          SDK.apiFetch(API + "/action", { method: "POST" })
            .then(function (data) {
              var msg = data.message || t("status.done");
              ctx.setStatus(msg, "success");
              SDK.notify(msg, "success");
            })
            .catch(function (err) {
              ctx.setStatus(t("error.failed", { error: err.message }), "error");
            })
            .finally(function () {
              state.busy = false;
              actionBtn.disabled = false;
              ctx.clearProgress();
            });
        });
      }

      ctx._load = function () {
        SDK.apiFetch(API + "/status", { method: "GET" })
          .then(function (data) {
            ctx.setSubtitle(t("panel.status_subtitle", { status: data.robot_status || "?" }));
          })
          .catch(function () {});
      };
    },

    onShow: function (ctx) {
      if (typeof ctx._load === "function") ctx._load();
    }
  });
})();
