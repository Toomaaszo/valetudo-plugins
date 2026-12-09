(function () {
  "use strict";

  var SDK = window.ValetudoPluginsSDK;
  if (!SDK) return;

  var API = "/plugins/map-resegment/api";
  var ICON_SHIELD = "M12 1L3 5v6c0 5.55 3.84 10.74 9 12 5.16-1.26 9-6.45 9-12V5zm-1 6h2v6h-2zm0 8h2v2h-2z";
  var ICON_GRID = "M3 5v14c0 1.1.89 2 2 2h6V3H5c-1.11 0-2 .9-2 2m16-2h-6v8h8V5c0-1.1-.9-2-2-2m-6 18h6c1.1 0 2-.9 2-2v-6h-8z";

  var state = {
    busy: false,
    loading: false,
    robotStatus: "",
    segmentCount: 0,
    floorArea: 0,
    checkpoint: {
      exists: false,
      has_archive: false,
      has_snapshot: false,
      date: "",
      size: 0,
      segment_count: 0,
      named_count: 0
    },
    optSplit: true,
    optMerge: true,
    optRename: true,
    optRestrictions: true
  };

  SDK.registerPanel({
    id: "map-resegment",
    routes: ["#/options/map_management"],
    order: 10,
    title: "Zone Resegmentation & Room Transfer",
    subtitle: "Odczytywanie stanu odkurzacza i mapy...",

    mount: function (ctx) {
      var stageBadge = SDK.ui.badge("Ładowanie...", "muted");
      ctx.titleEl.appendChild(stageBadge);

      var refreshBtn = SDK.ui.button("Odśwież", "text", function () { loadStatus(false); });
      ctx.headerActions.appendChild(refreshBtn);

      // Row 1: Shared SDK.ui.backupControl (mode: "single")
      var backupCtl = SDK.ui.backupControl({
        mode: "single",
        icon: ICON_SHIELD,
        title: "Kopia robocza podziału (wymagana przed Krokiem 1)",
        description: "Zapisuje pliki podziału (PersistData_1.data, appproxy.map, robot.db) oraz układ pokoi bez ruszania last_map",
        emptyText: "Brak kopii roboczej podziału",
        onCreate: handleCreateCheckpoint,
        onRestore: handleRestoreCheckpoint,
        onDelete: handleDeleteCheckpoint
      });

      // Row 2: State-enforced 1B actions
      var rowActions = SDK.ui.stackRow({
        icon: ICON_GRID,
        title: "Ponowny podział i przywracanie pokoi",
        description: "Odczytywanie bieżącego etapu...",
        withOptions: true
      });
      rowActions.optionsEl.appendChild(SDK.ui.checkbox("Rozdziel (split)", state.optSplit, function (v) { state.optSplit = v; }).el);
      rowActions.optionsEl.appendChild(SDK.ui.checkbox("Połącz (merge)", state.optMerge, function (v) { state.optMerge = v; }).el);
      rowActions.optionsEl.appendChild(SDK.ui.checkbox("Nazwy", state.optRename, function (v) { state.optRename = v; }).el);
      rowActions.optionsEl.appendChild(SDK.ui.checkbox("Ściany/strefy", state.optRestrictions, function (v) { state.optRestrictions = v; }).el);

      var prepBtn = SDK.ui.button("1. Wyczyść podział", "warning", handlePrepare);
      var segBtn = SDK.ui.button("2. Podziel mapę", "primary", handleTrigger);
      var restoreRoomsBtn = SDK.ui.button("3. Przywróć pokoje", "primary", handleTransfer);
      rowActions.controlsEl.appendChild(prepBtn);
      rowActions.controlsEl.appendChild(segBtn);
      rowActions.controlsEl.appendChild(restoreRoomsBtn);

      ctx.list.appendChild(backupCtl.el);
      ctx.list.appendChild(SDK.ui.divider());
      ctx.list.appendChild(rowActions.el);

      function updateControls() {
        var cp = state.checkpoint;
        var hasCompleteCp = Boolean(cp.has_archive && cp.has_snapshot);

        if (state.loading && !state.robotStatus) {
          ctx.setSubtitle("Odczytywanie stanu odkurzacza i mapy...");
        } else {
          ctx.setSubtitle(
            "Stan: " + (state.robotStatus || "?") +
            " | Pokoje: " + state.segmentCount +
            " | Niepodzielony obszar (strefy): " + (state.floorArea / 10000).toFixed(2) + " m²"
          );
        }

        if (cp.exists) {
          var sz = SDK.formatBytes(cp.size);
          var label = (cp.date || "Zapisana kopia") + " — " + cp.segment_count + " pokoi" + (sz ? " (" + sz + ")" : "");
          backupCtl.setSingleState(true, label);
        } else {
          backupCtl.setSingleState(false, "Brak kopii roboczej podziału");
        }

        // Dynamic stage badge & guidance text (strict 1B flow)
        if (state.segmentCount === 0 && state.floorArea > 0) {
          stageBadge.textContent = "Etap 2 · Mapa niebieska";
          stageBadge.className = "vp-badge vp-badge-ok";
          rowActions.descEl.textContent = "Mapa jest wyczyszczona z zachowanym last_map. Kliknij „2. Podziel mapę”, aby wywołać manual_segment_map.";
        } else if (state.segmentCount > 0 && hasCompleteCp) {
          stageBadge.textContent = "Kopia gotowa · Etap 1 / 3";
          stageBadge.className = "vp-badge vp-badge-ok";
          rowActions.descEl.textContent = "Kopia robocza jest zapisana. Możesz wyczyścić podział (Krok 1) albo przywrócić pokoje na nowo podzieloną mapę (Krok 3), a po wszystkim usunąć kopię.";
        } else if (state.segmentCount > 0) {
          stageBadge.textContent = "Etap 0 · Utwórz kopię";
          stageBadge.className = "vp-badge vp-badge-muted";
          rowActions.descEl.textContent = "Najpierw kliknij „Utwórz” w kopii roboczej powyżej — to odblokuje „1. Wyczyść podział”.";
        } else {
          stageBadge.textContent = "Brak mapy";
          stageBadge.className = "vp-badge vp-badge-muted";
          rowActions.descEl.textContent = "Oczekiwanie na mapę z odkurzacza...";
        }

        refreshBtn.disabled = state.busy || state.loading;

        backupCtl.setDisabled({
          busy: state.busy,
          canCreate: state.segmentCount > 0,
          canRestore: Boolean(cp.has_archive),
          canDelete: Boolean(cp.exists)
        });

        // Strict 1B button gating
        prepBtn.disabled = state.busy || !(state.segmentCount > 0 && hasCompleteCp);
        segBtn.disabled = state.busy || !(state.segmentCount === 0 && state.floorArea > 0);
        restoreRoomsBtn.disabled = state.busy || !(state.segmentCount > 0 && Boolean(cp.has_snapshot));
      }

      function loadStatus(silent) {
        if (state.loading) return Promise.resolve();
        state.loading = true;
        if (!silent) updateControls();

        return SDK.apiFetch(API + "/status", { method: "GET" })
          .then(function (data) {
            state.robotStatus = data.robot_status || "unknown";
            state.segmentCount = data.segment_count || 0;
            state.floorArea = data.floor_area || 0;
            state.checkpoint = data.checkpoint || { exists: false, has_archive: false, has_snapshot: false };
          })
          .catch(function (err) {
            ctx.setStatus("Błąd odczytu stanu mapy: " + err.message, "error");
          })
          .finally(function () {
            state.loading = false;
            updateControls();
          });
      }

      function handleCreateCheckpoint() {
        if (state.busy || state.segmentCount === 0) return;
        function doCreate() {
          state.busy = true;
          updateControls();
          ctx.setProgress(null, "Tworzenie kopii roboczej podziału (PersistData_1, appproxy.map, robot.db + układ pokoi)...");
          SDK.apiFetch(API + "/checkpoint", { method: "POST" })
            .then(function (data) {
              if (data.checkpoint) state.checkpoint = data.checkpoint;
              var msg = "Utworzono kopię roboczą podziału (pokoi: " + (state.checkpoint.segment_count || 0) + "). Możesz przejść do „1. Wyczyść podział”.";
              ctx.setStatus(msg, "success");
              SDK.notify("Utworzono kopię roboczą podziału", "success");
              return loadStatus(true);
            })
            .catch(function (err) {
              ctx.setStatus("Błąd tworzenia kopii roboczej: " + err.message, "error");
            })
            .finally(function () {
              state.busy = false;
              ctx.clearProgress();
              updateControls();
            });
        }

        if (state.checkpoint.exists) {
          SDK.confirm(
            "Nadpisać kopię roboczą podziału?",
            "Istnieje już kopia robocza" + (state.checkpoint.date ? " z " + state.checkpoint.date : "") + ". Czy na pewno chcesz ją nadpisać bieżącym układem pokoi?"
          ).then(function (ok) { if (ok) doCreate(); });
        } else {
          doCreate();
        }
      }

      function handleRestoreCheckpoint() {
        if (state.busy || !state.checkpoint.has_archive) return;
        SDK.confirm(
          "Przywrócić kopię roboczą podziału?",
          "Czy na pewno chcesz przywrócić pliki podziału (PersistData_1.data, appproxy.map, robot.db) z zachowaniem last_map i zrestartować odkurzacz?"
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setStatus("Przywracanie kopii roboczej podziału i restartowanie odkurzacza...", "info");
          SDK.apiFetch(API + "/checkpoint/restore", { method: "POST" })
            .then(function () {
              ctx.setStatus("Przywrócono podział z kopii roboczej. Odkurzacz uruchamia się ponownie...", "success");
              SDK.pollUntilOnline(ctx);
            })
            .catch(function (err) {
              state.busy = false;
              ctx.clearProgress();
              ctx.setStatus("Błąd przywracania kopii roboczej: " + err.message, "error");
              updateControls();
            });
        });
      }

      function handleDeleteCheckpoint() {
        if (state.busy || !state.checkpoint.exists) return;
        SDK.confirm(
          "Usunąć kopię roboczą podziału?",
          "Czy na pewno chcesz trwale usunąć tymczasową kopię roboczą podziału (archiwum plików + układ pokoi)?"
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setProgress(null, "Usuwanie kopii roboczej...");
          SDK.apiFetch(API + "/checkpoint/delete", { method: "POST" })
            .then(function () {
              ctx.setStatus("Usunięto kopię roboczą podziału.", "success");
              SDK.notify("Usunięto kopię roboczą", "success");
              return loadStatus(true);
            })
            .catch(function (err) {
              ctx.setStatus("Błąd usuwania kopii roboczej: " + err.message, "error");
            })
            .finally(function () {
              state.busy = false;
              ctx.clearProgress();
              updateControls();
            });
        });
      }

      function handlePrepare() {
        if (state.busy) return;
        SDK.confirm(
          "Wyczyścić podział mapy?",
          "Czy na pewno chcesz usunąć PersistData_1.data i appproxy.map (zachowując last_map z nowymi strefami) i zrestartować odkurzacz?"
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setStatus("Czyszczenie podziału mapy i restartowanie odkurzacza...", "info");
          SDK.apiFetch(API + "/prepare", { method: "POST" })
            .then(function () {
              ctx.setStatus("Usunięto podział (zachowano last_map). Odkurzacz uruchamia się ponownie...", "success");
              SDK.pollUntilOnline(ctx);
            })
            .catch(function (err) {
              state.busy = false;
              ctx.clearProgress();
              ctx.setStatus("Błąd czyszczenia podziału: " + err.message, "error");
              updateControls();
            });
        });
      }

      function handleTrigger() {
        if (state.busy) return;
        SDK.confirm(
          "Podzielić niebieską mapę na pokoje?",
          "Czy na pewno chcesz wywołać komendę manual_segment_map na obecnej mapie?"
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setProgress(null, "Wyzwalanie manual_segment_map i oczekiwanie na wykrycie pokoi...");
          SDK.apiFetch(API + "/trigger-segment", { method: "POST" })
            .then(function (data) {
              if (data.warning) {
                ctx.setStatus(data.warning, "info");
              } else {
                var msg = "Wykryto pokoje na mapie: " + data.segment_count + ". Możesz teraz kliknąć „3. Przywróć pokoje”.";
                ctx.setStatus(msg, "success");
                SDK.notify(msg, "success");
              }
              return loadStatus(true);
            })
            .catch(function (err) {
              ctx.setStatus("Błąd podziału mapy: " + err.message, "error");
            })
            .finally(function () {
              state.busy = false;
              ctx.clearProgress();
              updateControls();
            });
        });
      }

      function handleTransfer() {
        if (state.busy || !state.checkpoint.has_snapshot) return;
        SDK.confirm(
          "Przywrócić pokoje z kopii roboczej?",
          "Czy na pewno chcesz przywrócić zapisane podziały, łączenia, nazwy i ściany na nowo podzieloną mapę?"
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setProgress(null, "Przywracanie podziałów, łączeń, nazw i ograniczeń (może potrwać kilkanaście sekund)...");
          SDK.apiFetch(API + "/transfer", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({
              auto_split: state.optSplit,
              auto_merge: state.optMerge,
              auto_rename: state.optRename,
              restore_restrictions: state.optRestrictions
            })
          })
            .then(function (rep) {
              var lines = [];
              if (Array.isArray(rep.actions)) rep.actions.forEach(function (a) { lines.push(a); });
              if (Array.isArray(rep.unmatched_new_segments)) {
                rep.unmatched_new_segments.forEach(function (u) {
                  lines.push("Nowy niesparowany segment #" + u.id + " (" + (u.area / 10000).toFixed(2) + " m²) — do nazwania lub połączenia w Segment Management.");
                });
              }
              if (Array.isArray(rep.warnings)) rep.warnings.forEach(function (w) { lines.push("Uwaga: " + w); });

              var summary = "Przywrócono pokoje — podziały: " + rep.splits_performed +
                ", łączenia: " + rep.merges_performed +
                ", nazwane: " + rep.renamed_count +
                ", ograniczenia: " + (rep.restrictions_restored ? "tak" : "nie") +
                ", pokoi łącznie: " + rep.resulting_segment_count + ". Po weryfikacji możesz usunąć kopię roboczą.";
              ctx.setStatus(summary, rep.warnings && rep.warnings.length > 0 ? "info" : "success", lines);
              SDK.notify("Przywracanie pokoi zakończone", "success");
              return loadStatus(true);
            })
            .catch(function (err) {
              ctx.setStatus("Błąd przywracania pokoi: " + err.message, "error");
            })
            .finally(function () {
              state.busy = false;
              ctx.clearProgress();
              updateControls();
            });
        });
      }

      ctx._load = function () { loadStatus(false); };
      updateControls();
    },

    onShow: function (ctx) {
      if (typeof ctx._load === "function") ctx._load();
    }
  });
})();
