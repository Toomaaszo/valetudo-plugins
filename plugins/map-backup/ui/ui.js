(function () {
  "use strict";

  var SDK = window.ValetudoPluginsSDK;
  if (!SDK) return;

  var API = "/plugins/map-backup/api";
  var ICON_SAVE = "M17 3H5c-1.11 0-2 .9-2 2v14c0 1.1.89 2 2 2h14c1.1 0 2-.9 2-2V7zm-5 16c-1.66 0-3-1.34-3-3s1.34-3 3-3 3 1.34 3 3-1.34 3-3 3m3-10H5V5h10z";

  var state = {
    busy: false,
    backups: [],
    selected: ""
  };

  SDK.registerPanel({
    id: "map-backup",
    routes: ["#/options/map_management"],
    order: 20,
    title: "Map Backup & Restore",
    subtitle: "Pełne archiwum mapy 1:1 (wiele wersji)",

    mount: function (ctx) {
      var backupCtl = SDK.ui.backupControl({
        mode: "multi",
        icon: ICON_SAVE,
        title: "Kopie zapasowe pełnej mapy",
        description: "Komplet 1:1: last_map, user_map*, PersistData*, appproxy.map, ChargerPos/StartPos, slam_info/Rotater, robot.db",
        selectAriaLabel: "Wybór kopii zapasowej pełnej mapy",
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
        backupCtl.setItems(items, state.selected, "-- Brak kopii pełnej mapy --", "-- Wybierz kopię z archiwum --");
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
            ctx.setStatus("Błąd odczytu listy kopii: " + err.message, "error");
          });
      }

      function handleCreate() {
        if (state.busy) return;
        state.busy = true;
        updateControls();
        ctx.setProgress(null, "Tworzenie pełnej kopii zapasowej mapy 1:1...");
        ctx.setStatus("Tworzenie pełnej kopii zapasowej...", "info");

        SDK.apiFetch(API + "/backup", { method: "POST" })
          .then(function (data) {
            state.backups = Array.isArray(data.backups) ? data.backups : state.backups;
            if (data.filename) state.selected = data.filename;
            var msg = "Utworzono pełną kopię mapy 1:1: " + (data.filename || "OK");
            ctx.setStatus(msg, "success");
            SDK.notify(msg, "success");
          })
          .catch(function (err) {
            ctx.setStatus("Błąd tworzenia kopii: " + err.message, "error");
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
          "Przywrócić pełną mapę 1:1?",
          "Czy na pewno chcesz przywrócić pełną mapę z pliku „" + target + "”? Odkurzacz uruchomi się ponownie."
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setStatus("Przywracanie pełnej mapy i restartowanie odkurzacza...", "info");

          SDK.apiFetch(API + "/restore", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ filename: target })
          })
            .then(function () {
              ctx.setStatus("Przywrócono „" + target + "”. Odkurzacz uruchamia się ponownie...", "success");
              SDK.pollUntilOnline(ctx);
            })
            .catch(function (err) {
              state.busy = false;
              ctx.clearProgress();
              ctx.setStatus("Błąd przywracania kopii: " + err.message, "error");
              updateControls();
            });
        });
      }

      function handleDelete() {
        if (state.busy || !state.selected) return;
        var target = state.selected;
        SDK.confirm(
          "Usunąć kopię z archiwum?",
          "Czy na pewno chcesz trwale usunąć kopię „" + target + "”?"
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setProgress(null, "Usuwanie kopii zapasowej...");

          SDK.apiFetch(API + "/backups/delete", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ filename: target })
          })
            .then(function (data) {
              state.selected = "";
              state.backups = Array.isArray(data.backups) ? data.backups : [];
              var msg = "Usunięto kopię zapasową: " + target;
              ctx.setStatus(msg, "success");
              SDK.notify(msg, "success");
            })
            .catch(function (err) {
              ctx.setStatus("Błąd usuwania kopii: " + err.message, "error");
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
