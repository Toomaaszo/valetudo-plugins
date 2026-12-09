(function () {
  "use strict";

  var SDK = window.ValetudoPluginsSDK;
  if (!SDK) return;

  var API = "/plugins-manager/api";
  var ICON_PLUGINS = "M20.5 11H19V7c0-1.1-.9-2-2-2h-4V3.5C13 2.12 11.88 1 10.5 1S8 2.12 8 3.5V5H4c-1.1 0-1.99.9-1.99 2v3.8H3.5c1.49 0 2.7 1.21 2.7 2.7s-1.21 2.7-2.7 2.7H2V20c0 1.1.9 2 2 2h3.8v-1.5c0-1.49 1.21-2.7 2.7-2.7 1.49 0 2.7 1.21 2.7 2.7V22H17c1.1 0 2-.9 2-2v-4h1.5c1.38 0 2.5-1.12 2.5-2.5S21.88 11 20.5 11z";

  var state = {
    busy: false,
    plugins: []
  };

  SDK.registerPanel({
    id: "valetudo-plugins-manager",
    routes: ["#/options/valetudo"],
    order: 50,
    title: "Valetudo Plugins Manager",
    subtitle: "Zarządzanie zainstalowanymi rozszerzeniami (włączanie, wyłączanie, status)",

    mount: function (ctx) {
      var rowsHost = document.createElement("div");
      ctx.list.appendChild(rowsHost);

      var reloadBtn = SDK.ui.button("Przeładuj", "text", function () {
        if (state.busy) return;
        state.busy = true;
        ctx.setProgress(null, "Skanowanie katalogu pluginów...");
        SDK.apiFetch(API + "/plugins/reload", { method: "POST" })
          .then(function (data) {
            state.plugins = data.plugins || [];
            renderRows();
            ctx.setStatus("Przeładowano listę pluginów (" + state.plugins.length + ").", "success");
            SDK.notify("Przeładowano listę pluginów", "success");
          })
          .catch(function (err) {
            ctx.setStatus("Błąd przeładowania: " + err.message, "error");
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
        var actionWord = nextEnabled ? "włączyć" : "wyłączyć";
        SDK.confirm(
          (nextEnabled ? "Włączyć" : "Wyłączyć") + " plugin?",
          "Czy na pewno chcesz " + actionWord + " plugin „" + plugin.name + "”?"
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          ctx.setProgress(null, (nextEnabled ? "Uruchamianie" : "Zatrzymywanie") + " pluginu " + plugin.name + "...");
          SDK.apiFetch(API + "/plugins/toggle", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ id: plugin.id, enabled: nextEnabled })
          })
            .then(function (data) {
              state.plugins = data.plugins || [];
              renderRows();
              var msg = "Plugin „" + plugin.name + "” został " + (nextEnabled ? "włączony" : "wyłączony") + ". Odśwież stronę, aby zaktualizować interfejs.";
              ctx.setStatus(msg, "success");
              SDK.notify(msg, "success");
            })
            .catch(function (err) {
              ctx.setStatus("Błąd zmiany stanu pluginu: " + err.message, "error");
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
            title: "Brak zainstalowanych pluginów",
            description: "Dodaj plugin do katalogu /mnt/data/valetudo-plugins/plugins/ i kliknij Przeładuj."
          });
          rowsHost.appendChild(emptyRow.el);
          ctx.refreshTheme();
          return;
        }

        state.plugins.forEach(function (pl, idx) {
          if (idx > 0) rowsHost.appendChild(SDK.ui.divider());

          var toggleBtn = SDK.ui.button(
            pl.enabled ? "Wyłącz" : "Włącz",
            pl.enabled ? "warning" : "primary",
            function () { handleToggle(pl); }
          );
          toggleBtn.disabled = state.busy;

          var descParts = [];
          if (pl.description) descParts.push(pl.description);
          descParts.push("ID: " + pl.id + (pl.version ? " v" + pl.version : ""));
          if (pl.routes && pl.routes.length > 0) {
            descParts.push("Widok: " + pl.routes.join(", "));
          }
          if (pl.last_error) {
            descParts.push("Ostatni błąd: " + pl.last_error);
          }

          var row = SDK.ui.row({
            icon: ICON_PLUGINS,
            title: pl.name || pl.id,
            description: descParts.join(" | "),
            actionEl: toggleBtn
          });

          var badgeText = !pl.enabled ? "Wyłączony" : pl.running ? "Aktywny" : "Błąd";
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
            ctx.setStatus("Nie udało się odczytać listy pluginów: " + err.message, "error");
          });
      };
    },

    onShow: function (ctx) {
      if (typeof ctx._load === "function") ctx._load();
    }
  });
})();
