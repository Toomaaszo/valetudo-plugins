(function () {
  "use strict";

  var SDK = window.ValetudoPluginsSDK;
  if (!SDK) return;

  var API = "/plugins/map-resegment/api";
  var ICON_SHIELD = "M12 1L3 5v6c0 5.55 3.84 10.74 9 12 5.16-1.26 9-6.45 9-12V5zm-1 6h2v6h-2zm0 8h2v2h-2z";
  var ICON_GRID = "M3 5v14c0 1.1.89 2 2 2h6V3H5c-1.11 0-2 .9-2 2m16-2h-6v8h8V5c0-1.1-.9-2-2-2m-6 18h6c1.1 0 2-.9 2-2v-6h-8z";

  var t = SDK.i18n.use("map-resegment", {
    en: {
      "panel.title": "Zone Resegmentation & Room Transfer",
      "subtitle.loading": "Reading vacuum and map state...",
      "subtitle.stats": "State: {status} | Rooms: {rooms} | Unsegmented area (zones): {area} m²",
      "robot_status.docked": "Docked",
      "robot_status.idle": "Idle",
      "robot_status.cleaning": "Cleaning",
      "robot_status.returning": "Returning",
      "robot_status.paused": "Paused",
      "robot_status.manual_control": "Manual control",
      "robot_status.moving": "Moving",
      "robot_status.error": "Error",
      "robot_status.charger_disconnected": "Charger disconnected",
      "robot_status.unknown": "Unknown",
      "badge.loading": "Loading...",
      "btn.refresh": "Refresh",
      "checkpoint.title": "Working segmentation backup (required before Step 1)",
      "checkpoint.description": "Saves segmentation files (PersistData_1.data, appproxy.map, robot.db) and room layout without touching last_map",
      "checkpoint.empty": "No working segmentation backup",
      "checkpoint.saved_fallback_date": "Saved backup",
      "checkpoint.slot_label": "{date} — {rooms} rooms",
      "checkpoint.slot_label_size": "{date} — {rooms} rooms ({size})",
      "actions.title": "Resegmentation & room transfer",
      "actions.reading_stage": "Reading current stage...",
      "opt.split": "Split",
      "opt.merge": "Merge",
      "opt.rename": "Names",
      "opt.restrictions": "Walls/zones",
      "btn.prepare": "1. Clear segmentation",
      "btn.segment": "2. Segment map",
      "btn.restore_rooms": "3. Restore rooms",
      "stage.blue_badge": "Stage 2 · Blue map",
      "stage.blue_desc": "Map segmentation is cleared with last_map preserved. Click \"2. Segment map\" to trigger manual_segment_map.",
      "stage.ready_badge": "Backup ready · Stage 1 / 3",
      "stage.ready_desc": "Working backup is saved. You can clear segmentation (Step 1) or restore rooms onto the newly segmented map (Step 3), then delete the backup when done.",
      "stage.create_badge": "Stage 0 · Create backup",
      "stage.create_desc": "First click \"Create\" in the working backup above — this will unlock \"1. Clear segmentation\".",
      "stage.no_map_badge": "No map",
      "stage.no_map_desc": "Waiting for map from the vacuum...",
      "error.load_status": "Failed to read map status: {error}",
      "progress.cp_creating": "Creating working segmentation backup (PersistData_1, appproxy.map, robot.db + room layout)...",
      "status.cp_created": "Created working segmentation backup (rooms: {rooms}). You can proceed to \"1. Clear segmentation\".",
      "toast.cp_created": "Created working segmentation backup",
      "error.cp_create": "Failed to create working backup: {error}",
      "confirm.cp_overwrite_title": "Overwrite working segmentation backup?",
      "confirm.cp_overwrite_body": "A working backup already exists. Are you sure you want to overwrite it with the current room layout?",
      "confirm.cp_overwrite_body_dated": "A working backup from {date} already exists. Are you sure you want to overwrite it with the current room layout?",
      "confirm.cp_restore_title": "Restore working segmentation backup?",
      "confirm.cp_restore_body": "Are you sure you want to restore the segmentation files (PersistData_1.data, appproxy.map, robot.db) while preserving last_map and reboot the vacuum?",
      "status.cp_restoring": "Restoring working segmentation backup and rebooting vacuum...",
      "status.cp_restored": "Restored segmentation from working backup. Vacuum is rebooting...",
      "error.cp_restore": "Failed to restore working backup: {error}",
      "confirm.cp_delete_title": "Delete working segmentation backup?",
      "confirm.cp_delete_body": "Are you sure you want to permanently delete the temporary working segmentation backup (file archive + room layout)?",
      "progress.cp_deleting": "Deleting working backup...",
      "status.cp_deleted": "Deleted working segmentation backup.",
      "toast.cp_deleted": "Deleted working backup",
      "error.cp_delete": "Failed to delete working backup: {error}",
      "confirm.prepare_title": "Clear map segmentation?",
      "confirm.prepare_body": "Are you sure you want to remove PersistData_1.data and appproxy.map (preserving last_map with new zones) and reboot the vacuum?",
      "status.preparing": "Clearing map segmentation and rebooting vacuum...",
      "status.prepared": "Segmentation cleared (last_map preserved). Vacuum is rebooting...",
      "error.prepare": "Failed to clear segmentation: {error}",
      "confirm.trigger_title": "Segment blue map into rooms?",
      "confirm.trigger_body": "Are you sure you want to trigger manual_segment_map on the current map?",
      "progress.triggering": "Triggering manual_segment_map and waiting for room detection...",
      "status.triggered": "Detected rooms on map: {rooms}. You can now click \"3. Restore rooms\".",
      "error.trigger": "Failed to segment map: {error}",
      "confirm.transfer_title": "Restore rooms from working backup?",
      "confirm.transfer_body": "Are you sure you want to restore saved splits, merges, names, and walls onto the newly segmented map?",
      "progress.transferring": "Restoring splits, merges, names, and restrictions (may take up to a dozen seconds)...",
      "report.unmatched": "New unmatched segment #{id} ({area} m²) — name or merge it in Segment Management.",
      "report.warning_prefix": "Warning: {warning}",
      "report.yes": "yes",
      "report.no": "no",
      "status.transferred": "Rooms restored — splits: {splits}, merges: {merges}, renamed: {renamed}, restrictions: {restrictions}, total rooms: {total}. After verifying, you can delete the working backup.",
      "toast.transferred": "Room restoration completed",
      "error.transfer": "Failed to restore rooms: {error}"
    },
    pl: {
      "panel.title": "Ponowny podział mapy i przywracanie pokoi",
      "subtitle.loading": "Odczytywanie stanu odkurzacza i mapy...",
      "subtitle.stats": "Stan: {status} | Pokoje: {rooms} | Niepodzielony obszar (strefy): {area} m²",
      "robot_status.docked": "W stacji",
      "robot_status.idle": "Bezczynny",
      "robot_status.cleaning": "Sprzątanie",
      "robot_status.returning": "Powrót do stacji",
      "robot_status.paused": "Wstrzymany",
      "robot_status.manual_control": "Sterowanie ręczne",
      "robot_status.moving": "W ruchu",
      "robot_status.error": "Błąd",
      "robot_status.charger_disconnected": "Odłączono ładowarkę",
      "robot_status.unknown": "Nieznany",
      "badge.loading": "Ładowanie...",
      "btn.refresh": "Odśwież",
      "checkpoint.title": "Kopia robocza podziału (wymagana przed Krokiem 1)",
      "checkpoint.description": "Zapisuje pliki podziału (PersistData_1.data, appproxy.map, robot.db) oraz układ pokoi bez ruszania last_map",
      "checkpoint.empty": "Brak kopii roboczej podziału",
      "checkpoint.saved_fallback_date": "Zapisana kopia",
      "checkpoint.slot_label": "{date} — {rooms} pokoi",
      "checkpoint.slot_label_size": "{date} — {rooms} pokoi ({size})",
      "actions.title": "Ponowny podział i przywracanie pokoi",
      "actions.reading_stage": "Odczytywanie bieżącego etapu...",
      "opt.split": "Rozdziel (split)",
      "opt.merge": "Połącz (merge)",
      "opt.rename": "Nazwy",
      "opt.restrictions": "Ściany/strefy",
      "btn.prepare": "1. Wyczyść podział",
      "btn.segment": "2. Podziel mapę",
      "btn.restore_rooms": "3. Przywróć pokoje",
      "stage.blue_badge": "Etap 2 · Mapa niebieska",
      "stage.blue_desc": "Mapa jest wyczyszczona z zachowanym last_map. Kliknij „2. Podziel mapę”, aby wywołać manual_segment_map.",
      "stage.ready_badge": "Kopia gotowa · Etap 1 / 3",
      "stage.ready_desc": "Kopia robocza jest zapisana. Możesz wyczyścić podział (Krok 1) albo przywrócić pokoje na nowo podzieloną mapę (Krok 3), a po wszystkim usunąć kopię.",
      "stage.create_badge": "Etap 0 · Utwórz kopię",
      "stage.create_desc": "Najpierw kliknij „Utwórz” w kopii roboczej powyżej — to odblokuje „1. Wyczyść podział”.",
      "stage.no_map_badge": "Brak mapy",
      "stage.no_map_desc": "Oczekiwanie na mapę z odkurzacza...",
      "error.load_status": "Błąd odczytu stanu mapy: {error}",
      "progress.cp_creating": "Tworzenie kopii roboczej podziału (PersistData_1, appproxy.map, robot.db + układ pokoi)...",
      "status.cp_created": "Utworzono kopię roboczą podziału (pokoi: {rooms}). Możesz przejść do „1. Wyczyść podział”.",
      "toast.cp_created": "Utworzono kopię roboczą podziału",
      "error.cp_create": "Błąd tworzenia kopii roboczej: {error}",
      "confirm.cp_overwrite_title": "Nadpisać kopię roboczą podziału?",
      "confirm.cp_overwrite_body": "Istnieje już kopia robocza. Czy na pewno chcesz ją nadpisać bieżącym układem pokoi?",
      "confirm.cp_overwrite_body_dated": "Istnieje już kopia robocza z {date}. Czy na pewno chcesz ją nadpisać bieżącym układem pokoi?",
      "confirm.cp_restore_title": "Przywrócić kopię roboczą podziału?",
      "confirm.cp_restore_body": "Czy na pewno chcesz przywrócić pliki podziału (PersistData_1.data, appproxy.map, robot.db) z zachowaniem last_map i zrestartować odkurzacz?",
      "status.cp_restoring": "Przywracanie kopii roboczej podziału i restartowanie odkurzacza...",
      "status.cp_restored": "Przywrócono podział z kopii roboczej. Odkurzacz uruchamia się ponownie...",
      "error.cp_restore": "Błąd przywracania kopii roboczej: {error}",
      "confirm.cp_delete_title": "Usunąć kopię roboczą podziału?",
      "confirm.cp_delete_body": "Czy na pewno chcesz trwale usunąć tymczasową kopię roboczą podziału (archiwum plików + układ pokoi)?",
      "progress.cp_deleting": "Usuwanie kopii roboczej...",
      "status.cp_deleted": "Usunięto kopię roboczą podziału.",
      "toast.cp_deleted": "Usunięto kopię roboczą",
      "error.cp_delete": "Błąd usuwania kopii roboczej: {error}",
      "confirm.prepare_title": "Wyczyścić podział mapy?",
      "confirm.prepare_body": "Czy na pewno chcesz usunąć PersistData_1.data i appproxy.map (zachowując last_map z nowymi strefami) i zrestartować odkurzacz?",
      "status.preparing": "Czyszczenie podziału mapy i restartowanie odkurzacza...",
      "status.prepared": "Usunięto podział (zachowano last_map). Odkurzacz uruchamia się ponownie...",
      "error.prepare": "Błąd czyszczenia podziału: {error}",
      "confirm.trigger_title": "Podzielić niebieską mapę na pokoje?",
      "confirm.trigger_body": "Czy na pewno chcesz wywołać komendę manual_segment_map na obecnej mapie?",
      "progress.triggering": "Wyzwalanie manual_segment_map i oczekiwanie na wykrycie pokoi...",
      "status.triggered": "Wykryto pokoje na mapie: {rooms}. Możesz teraz kliknąć „3. Przywróć pokoje”.",
      "error.trigger": "Błąd podziału mapy: {error}",
      "confirm.transfer_title": "Przywrócić pokoje z kopii roboczej?",
      "confirm.transfer_body": "Czy na pewno chcesz przywrócić zapisane podziały, łączenia, nazwy i ściany na nowo podzieloną mapę?",
      "progress.transferring": "Przywracanie podziałów, łączeń, nazw i ograniczeń (może potrwać kilkanaście sekund)...",
      "report.unmatched": "Nowy niesparowany segment #{id} ({area} m²) — do nazwania lub połączenia w Segment Management.",
      "report.warning_prefix": "Uwaga: {warning}",
      "report.yes": "tak",
      "report.no": "nie",
      "status.transferred": "Przywrócono pokoje — podziały: {splits}, łączenia: {merges}, nazwane: {renamed}, ograniczenia: {restrictions}, pokoi łącznie: {total}. Po weryfikacji możesz usunąć kopię roboczą.",
      "toast.transferred": "Przywracanie pokoi zakończone",
      "error.transfer": "Błąd przywracania pokoi: {error}"
    },
    de: {
      "panel.title": "Zonen-Neuaufteilung & Raumübertragung",
      "subtitle.loading": "Status von Saugroboter und Karte wird gelesen...",
      "subtitle.stats": "Status: {status} | Räume: {rooms} | Ungeteilter Bereich (Zonen): {area} m²",
      "robot_status.docked": "Angedockt",
      "robot_status.idle": "Leerlauf",
      "robot_status.cleaning": "Reinigt",
      "robot_status.returning": "Kehrt zurück",
      "robot_status.paused": "Pausiert",
      "robot_status.manual_control": "Manuelle Steuerung",
      "robot_status.moving": "Fährt",
      "robot_status.error": "Fehler",
      "robot_status.charger_disconnected": "Ladegerät getrennt",
      "robot_status.unknown": "Unbekannt",
      "badge.loading": "Lädt...",
      "btn.refresh": "Aktualisieren",
      "checkpoint.title": "Arbeitskopie der Aufteilung (erforderlich vor Schritt 1)",
      "checkpoint.description": "Speichert Aufteilungsdateien (PersistData_1.data, appproxy.map, robot.db) und Raumlayout ohne last_map zu verändern",
      "checkpoint.empty": "Keine Arbeitskopie der Aufteilung",
      "checkpoint.saved_fallback_date": "Gespeicherte Kopie",
      "checkpoint.slot_label": "{date} — {rooms} Räume",
      "checkpoint.slot_label_size": "{date} — {rooms} Räume ({size})",
      "actions.title": "Neuaufteilung & Raumwiederherstellung",
      "actions.reading_stage": "Aktuelle Phase wird gelesen...",
      "opt.split": "Teilen (split)",
      "opt.merge": "Verbinden (merge)",
      "opt.rename": "Namen",
      "opt.restrictions": "Wände/Zonen",
      "btn.prepare": "1. Aufteilung löschen",
      "btn.segment": "2. Karte aufteilen",
      "btn.restore_rooms": "3. Räume wiederherstellen",
      "stage.blue_badge": "Phase 2 · Blaue Karte",
      "stage.blue_desc": "Kartenaufteilung wurde unter Beibehaltung von last_map gelöscht. Klicken Sie auf „2. Karte aufteilen“, um manual_segment_map auszulösen.",
      "stage.ready_badge": "Kopie bereit · Phase 1 / 3",
      "stage.ready_desc": "Arbeitskopie ist gespeichert. Sie können die Aufteilung löschen (Schritt 1) oder Räume auf die neu aufgeteilte Karte übertragen (Schritt 3) und danach die Kopie löschen.",
      "stage.create_badge": "Phase 0 · Kopie erstellen",
      "stage.create_desc": "Klicken Sie zuerst oben in der Arbeitskopie auf „Erstellen“ — dadurch wird „1. Aufteilung löschen“ freigeschaltet.",
      "stage.no_map_badge": "Keine Karte",
      "stage.no_map_desc": "Warte auf Karte vom Saugroboter...",
      "error.load_status": "Kartenstatus konnte nicht gelesen werden: {error}",
      "progress.cp_creating": "Arbeitskopie der Aufteilung wird erstellt (PersistData_1, appproxy.map, robot.db + Raumlayout)...",
      "status.cp_created": "Arbeitskopie der Aufteilung erstellt (Räume: {rooms}). Sie können mit „1. Aufteilung löschen“ fortfahren.",
      "toast.cp_created": "Arbeitskopie der Aufteilung erstellt",
      "error.cp_create": "Fehler beim Erstellen der Arbeitskopie: {error}",
      "confirm.cp_overwrite_title": "Arbeitskopie der Aufteilung überschreiben?",
      "confirm.cp_overwrite_body": "Es existiert bereits eine Arbeitskopie. Möchten Sie diese wirklich mit dem aktuellen Raumlayout überschreiben?",
      "confirm.cp_overwrite_body_dated": "Es existiert bereits eine Arbeitskopie vom {date}. Möchten Sie diese wirklich mit dem aktuellen Raumlayout überschreiben?",
      "confirm.cp_restore_title": "Arbeitskopie der Aufteilung wiederherstellen?",
      "confirm.cp_restore_body": "Möchten Sie die Aufteilungsdateien (PersistData_1.data, appproxy.map, robot.db) unter Beibehaltung von last_map wiederherstellen und den Saugroboter neu starten?",
      "status.cp_restoring": "Arbeitskopie wird wiederhergestellt und Saugroboter neu gestartet...",
      "status.cp_restored": "Aufteilung aus Arbeitskopie wiederhergestellt. Saugroboter startet neu...",
      "error.cp_restore": "Fehler beim Wiederherstellen der Arbeitskopie: {error}",
      "confirm.cp_delete_title": "Arbeitskopie der Aufteilung löschen?",
      "confirm.cp_delete_body": "Möchten Sie die temporäre Arbeitskopie der Aufteilung (Dateiarchiv + Raumlayout) wirklich dauerhaft löschen?",
      "progress.cp_deleting": "Arbeitskopie wird gelöscht...",
      "status.cp_deleted": "Arbeitskopie der Aufteilung gelöscht.",
      "toast.cp_deleted": "Arbeitskopie gelöscht",
      "error.cp_delete": "Fehler beim Löschen der Arbeitskopie: {error}",
      "confirm.prepare_title": "Kartenaufteilung löschen?",
      "confirm.prepare_body": "Möchten Sie PersistData_1.data und appproxy.map entfernen (last_map mit neuen Zonen bleibt erhalten) und den Saugroboter neu starten?",
      "status.preparing": "Kartenaufteilung wird gelöscht und Saugroboter neu gestartet...",
      "status.prepared": "Aufteilung gelöscht (last_map beibehalten). Saugroboter startet neu...",
      "error.prepare": "Fehler beim Löschen der Aufteilung: {error}",
      "confirm.trigger_title": "Blaue Karte in Räume aufteilen?",
      "confirm.trigger_body": "Möchten Sie den Befehl manual_segment_map auf der aktuellen Karte wirklich ausführen?",
      "progress.triggering": "manual_segment_map wird ausgelöst, warte auf Raumerkennung...",
      "status.triggered": "Erkannte Räume auf der Karte: {rooms}. Sie können jetzt auf „3. Räume wiederherstellen“ klicken.",
      "error.trigger": "Fehler beim Aufteilen der Karte: {error}",
      "confirm.transfer_title": "Räume aus Arbeitskopie wiederherstellen?",
      "confirm.transfer_body": "Möchten Sie gespeicherte Teilungen, Zusammenführungen, Namen und Wände auf die neu aufgeteilte Karte übertragen?",
      "progress.transferring": "Teilungen, Zusammenführungen, Namen und Einschränkungen werden wiederhergestellt (kann einige Sekunden dauern)...",
      "report.unmatched": "Neues nicht zugeordnetes Segment #{id} ({area} m²) — bitte in der Segmentverwaltung benennen oder verbinden.",
      "report.warning_prefix": "Hinweis: {warning}",
      "report.yes": "ja",
      "report.no": "nein",
      "status.transferred": "Räume wiederhergestellt — Teilungen: {splits}, Verbindungen: {merges}, benannt: {renamed}, Einschränkungen: {restrictions}, Räume gesamt: {total}. Nach der Prüfung können Sie die Arbeitskopie löschen.",
      "toast.transferred": "Raumwiederherstellung abgeschlossen",
      "error.transfer": "Fehler beim Wiederherstellen der Räume: {error}"
    },
    es: {
      "panel.title": "Resegmentación de zonas y transferencia de habitaciones",
      "subtitle.loading": "Leyendo el estado del robot y del mapa...",
      "subtitle.stats": "Estado: {status} | Habitaciones: {rooms} | Área sin dividir (zonas): {area} m²",
      "robot_status.docked": "En la base",
      "robot_status.idle": "Inactivo",
      "robot_status.cleaning": "Limpiando",
      "robot_status.returning": "Regresando",
      "robot_status.paused": "En pausa",
      "robot_status.manual_control": "Control manual",
      "robot_status.moving": "En movimiento",
      "robot_status.error": "Error",
      "robot_status.charger_disconnected": "Cargador desconectado",
      "robot_status.unknown": "Desconocido",
      "badge.loading": "Cargando...",
      "btn.refresh": "Actualizar",
      "checkpoint.title": "Copia de trabajo de la segmentación (requerida antes del Paso 1)",
      "checkpoint.description": "Guarda los archivos de segmentación (PersistData_1.data, appproxy.map, robot.db) y el diseño de habitaciones sin tocar last_map",
      "checkpoint.empty": "Sin copia de trabajo de segmentación",
      "checkpoint.saved_fallback_date": "Copia guardada",
      "checkpoint.slot_label": "{date} — {rooms} habitaciones",
      "checkpoint.slot_label_size": "{date} — {rooms} habitaciones ({size})",
      "actions.title": "Resegmentación y restauración de habitaciones",
      "actions.reading_stage": "Leyendo la etapa actual...",
      "opt.split": "Dividir (split)",
      "opt.merge": "Unir (merge)",
      "opt.rename": "Nombres",
      "opt.restrictions": "Paredes/zonas",
      "btn.prepare": "1. Borrar segmentación",
      "btn.segment": "2. Segmentar mapa",
      "btn.restore_rooms": "3. Restaurar habitaciones",
      "stage.blue_badge": "Etapa 2 · Mapa azul",
      "stage.blue_desc": "La segmentación se borró conservando last_map. Haz clic en «2. Segmentar mapa» para ejecutar manual_segment_map.",
      "stage.ready_badge": "Copia lista · Etapa 1 / 3",
      "stage.ready_desc": "La copia de trabajo está guardada. Puedes borrar la segmentación (Paso 1) o restaurar las habitaciones sobre el nuevo mapa segmentado (Paso 3) y luego eliminar la copia.",
      "stage.create_badge": "Etapa 0 · Crear copia",
      "stage.create_desc": "Primero haz clic en «Crear» en la copia de trabajo superior para desbloquear «1. Borrar segmentación».",
      "stage.no_map_badge": "Sin mapa",
      "stage.no_map_desc": "Esperando el mapa del robot aspirador...",
      "error.load_status": "Error al leer el estado del mapa: {error}",
      "progress.cp_creating": "Creando copia de trabajo de segmentación (PersistData_1, appproxy.map, robot.db + diseño de habitaciones)...",
      "status.cp_created": "Copia de trabajo creada (habitaciones: {rooms}). Puedes continuar con «1. Borrar segmentación».",
      "toast.cp_created": "Copia de trabajo de segmentación creada",
      "error.cp_create": "Error al crear la copia de trabajo: {error}",
      "confirm.cp_overwrite_title": "¿Sobrescribir la copia de trabajo?",
      "confirm.cp_overwrite_body": "Ya existe una copia de trabajo. ¿Seguro que deseas sobrescribirla con la distribución actual de habitaciones?",
      "confirm.cp_overwrite_body_dated": "Ya existe una copia de trabajo del {date}. ¿Seguro que deseas sobrescribirla con la distribución actual de habitaciones?",
      "confirm.cp_restore_title": "¿Restaurar la copia de trabajo de segmentación?",
      "confirm.cp_restore_body": "¿Seguro que deseas restaurar los archivos de segmentación (PersistData_1.data, appproxy.map, robot.db) conservando last_map y reiniciar el robot?",
      "status.cp_restoring": "Restaurando copia de trabajo de segmentación y reiniciando el robot...",
      "status.cp_restored": "Segmentación restaurada desde la copia de trabajo. El robot se está reiniciando...",
      "error.cp_restore": "Error al restaurar la copia de trabajo: {error}",
      "confirm.cp_delete_title": "¿Eliminar la copia de trabajo?",
      "confirm.cp_delete_body": "¿Seguro que deseas eliminar permanentemente la copia temporal de trabajo (archivo + distribución de habitaciones)?",
      "progress.cp_deleting": "Eliminando copia de trabajo...",
      "status.cp_deleted": "Copia de trabajo de segmentación eliminada.",
      "toast.cp_deleted": "Copia de trabajo eliminada",
      "error.cp_delete": "Error al eliminar la copia de trabajo: {error}",
      "confirm.prepare_title": "¿Borrar la segmentación del mapa?",
      "confirm.prepare_body": "¿Seguro que deseas eliminar PersistData_1.data y appproxy.map (conservando last_map con las nuevas zonas) y reiniciar el robot?",
      "status.preparing": "Borrando segmentación del mapa y reiniciando el robot...",
      "status.prepared": "Segmentación borrada (last_map conservado). El robot se está reiniciando...",
      "error.prepare": "Error al borrar la segmentación: {error}",
      "confirm.trigger_title": "¿Segmentar el mapa azul en habitaciones?",
      "confirm.trigger_body": "¿Seguro que deseas ejecutar el comando manual_segment_map en el mapa actual?",
      "progress.triggering": "Ejecutando manual_segment_map y esperando detección de habitaciones...",
      "status.triggered": "Habitaciones detectadas en el mapa: {rooms}. Ahora puedes hacer clic en «3. Restaurar habitaciones».",
      "error.trigger": "Error al segmentar el mapa: {error}",
      "confirm.transfer_title": "¿Restaurar habitaciones desde la copia de trabajo?",
      "confirm.transfer_body": "¿Seguro que deseas restaurar divisiones, uniones, nombres y paredes guardadas sobre el mapa recién segmentado?",
      "progress.transferring": "Restaurando divisiones, uniones, nombres y restricciones (puede tardar varios segundos)...",
      "report.unmatched": "Nuevo segmento sin emparejar #{id} ({area} m²) — asígnale nombre o únelo en Segment Management.",
      "report.warning_prefix": "Aviso: {warning}",
      "report.yes": "sí",
      "report.no": "no",
      "status.transferred": "Habitaciones restauradas — divisiones: {splits}, uniones: {merges}, renombradas: {renamed}, restricciones: {restrictions}, total de habitaciones: {total}. Tras verificarlo, puedes eliminar la copia de trabajo.",
      "toast.transferred": "Restauración de habitaciones completada",
      "error.transfer": "Error al restaurar las habitaciones: {error}"
    },
    fr: {
      "panel.title": "Resegmentation de zones et transfert de pièces",
      "subtitle.loading": "Lecture de l'état de l'aspirateur et de la carte...",
      "subtitle.stats": "État : {status} | Pièces : {rooms} | Zone non divisée (zones) : {area} m²",
      "robot_status.docked": "Sur la base",
      "robot_status.idle": "En attente",
      "robot_status.cleaning": "Nettoyage",
      "robot_status.returning": "Retour à la base",
      "robot_status.paused": "En pause",
      "robot_status.manual_control": "Contrôle manuel",
      "robot_status.moving": "En déplacement",
      "robot_status.error": "Erreur",
      "robot_status.charger_disconnected": "Chargeur débranché",
      "robot_status.unknown": "Inconnu",
      "badge.loading": "Chargement...",
      "btn.refresh": "Actualiser",
      "checkpoint.title": "Sauvegarde de travail de la segmentation (requise avant l'Étape 1)",
      "checkpoint.description": "Enregistre les fichiers de segmentation (PersistData_1.data, appproxy.map, robot.db) et la disposition des pièces sans toucher à last_map",
      "checkpoint.empty": "Aucune sauvegarde de travail",
      "checkpoint.saved_fallback_date": "Sauvegarde enregistrée",
      "checkpoint.slot_label": "{date} — {rooms} pièces",
      "checkpoint.slot_label_size": "{date} — {rooms} pièces ({size})",
      "actions.title": "Resegmentation et restauration des pièces",
      "actions.reading_stage": "Lecture de l'étape actuelle...",
      "opt.split": "Diviser (split)",
      "opt.merge": "Fusionner (merge)",
      "opt.rename": "Noms",
      "opt.restrictions": "Murs/zones",
      "btn.prepare": "1. Effacer la segmentation",
      "btn.segment": "2. Segmenter la carte",
      "btn.restore_rooms": "3. Restaurer les pièces",
      "stage.blue_badge": "Étape 2 · Carte bleue",
      "stage.blue_desc": "La segmentation est effacée tout en conservant last_map. Cliquez sur « 2. Segmenter la carte » pour lancer manual_segment_map.",
      "stage.ready_badge": "Sauvegarde prête · Étape 1 / 3",
      "stage.ready_desc": "La sauvegarde de travail est enregistrée. Vous pouvez effacer la segmentation (Étape 1) ou restaurer les pièces sur la carte nouvellement segmentée (Étape 3), puis supprimer la sauvegarde.",
      "stage.create_badge": "Étape 0 · Créer une sauvegarde",
      "stage.create_desc": "Cliquez d'abord sur « Créer » dans la sauvegarde de travail ci-dessus pour déverrouiller « 1. Effacer la segmentation ».",
      "stage.no_map_badge": "Aucune carte",
      "stage.no_map_desc": "En attente de la carte depuis l'aspirateur...",
      "error.load_status": "Impossible de lire l'état de la carte : {error}",
      "progress.cp_creating": "Création de la sauvegarde de travail (PersistData_1, appproxy.map, robot.db + disposition des pièces)...",
      "status.cp_created": "Sauvegarde de travail créée (pièces : {rooms}). Vous pouvez passer à « 1. Effacer la segmentation ».",
      "toast.cp_created": "Sauvegarde de travail créée",
      "error.cp_create": "Échec de la création de la sauvegarde de travail : {error}",
      "confirm.cp_overwrite_title": "Écraser la sauvegarde de travail ?",
      "confirm.cp_overwrite_body": "Une sauvegarde de travail existe déjà. Voulez-vous vraiment l'écraser avec la disposition actuelle des pièces ?",
      "confirm.cp_overwrite_body_dated": "Une sauvegarde de travail du {date} existe déjà. Voulez-vous vraiment l'écraser avec la disposition actuelle des pièces ?",
      "confirm.cp_restore_title": "Restaurer la sauvegarde de travail ?",
      "confirm.cp_restore_body": "Voulez-vous vraiment restaurer les fichiers de segmentation (PersistData_1.data, appproxy.map, robot.db) en conservant last_map et redémarrer l'aspirateur ?",
      "status.cp_restoring": "Restauration de la sauvegarde de travail et redémarrage de l'aspirateur...",
      "status.cp_restored": "Segmentation restaurée depuis la sauvegarde de travail. L'aspirateur redémarre...",
      "error.cp_restore": "Échec de la restauration de la sauvegarde de travail : {error}",
      "confirm.cp_delete_title": "Supprimer la sauvegarde de travail ?",
      "confirm.cp_delete_body": "Voulez-vous vraiment supprimer définitivement la sauvegarde temporaire de travail (archive + disposition des pièces) ?",
      "progress.cp_deleting": "Suppression de la sauvegarde de travail...",
      "status.cp_deleted": "Sauvegarde de travail supprimée.",
      "toast.cp_deleted": "Sauvegarde de travail supprimée",
      "error.cp_delete": "Échec de la suppression de la sauvegarde de travail : {error}",
      "confirm.prepare_title": "Effacer la segmentation de la carte ?",
      "confirm.prepare_body": "Voulez-vous vraiment supprimer PersistData_1.data et appproxy.map (en conservant last_map avec les nouvelles zones) et redémarrer l'aspirateur ?",
      "status.preparing": "Effacement de la segmentation et redémarrage de l'aspirateur...",
      "status.prepared": "Segmentation effacée (last_map conservé). L'aspirateur redémarre...",
      "error.prepare": "Échec de l'effacement de la segmentation : {error}",
      "confirm.trigger_title": "Segmenter la carte bleue en pièces ?",
      "confirm.trigger_body": "Voulez-vous vraiment exécuter la commande manual_segment_map sur la carte actuelle ?",
      "progress.triggering": "Exécution de manual_segment_map et attente de la détection des pièces...",
      "status.triggered": "Pièces détectées sur la carte : {rooms}. Vous pouvez maintenant cliquer sur « 3. Restaurer les pièces ».",
      "error.trigger": "Échec de la segmentation de la carte : {error}",
      "confirm.transfer_title": "Restaurer les pièces depuis la sauvegarde de travail ?",
      "confirm.transfer_body": "Voulez-vous vraiment restaurer les divisions, fusions, noms et murs enregistrés sur la carte nouvellement segmentée ?",
      "progress.transferring": "Restauration des divisions, fusions, noms et restrictions (peut prendre une dizaine de secondes)...",
      "report.unmatched": "Nouveau segment non associé #{id} ({area} m²) — à nommer ou fusionner dans Segment Management.",
      "report.warning_prefix": "Attention : {warning}",
      "report.yes": "oui",
      "report.no": "non",
      "status.transferred": "Pièces restaurées — divisions : {splits}, fusions : {merges}, renommées : {renamed}, restrictions : {restrictions}, total des pièces : {total}. Après vérification, vous pouvez supprimer la sauvegarde de travail.",
      "toast.transferred": "Restauration des pièces terminée",
      "error.transfer": "Échec de la restauration des pièces : {error}"
    },
    zh: {
      "panel.title": "区域重新分区与房间恢复",
      "subtitle.loading": "正在读取扫地机器人与地图状态...",
      "subtitle.stats": "状态：{status} | 房间：{rooms} | 未划分区域（划区）：{area} m²",
      "robot_status.docked": "充电座中",
      "robot_status.idle": "空闲",
      "robot_status.cleaning": "清扫中",
      "robot_status.returning": "回充中",
      "robot_status.paused": "已暂停",
      "robot_status.manual_control": "手动控制",
      "robot_status.moving": "移动中",
      "robot_status.error": "故障",
      "robot_status.charger_disconnected": "未连接充电器",
      "robot_status.unknown": "未知",
      "badge.loading": "加载中...",
      "btn.refresh": "刷新",
      "checkpoint.title": "分区工作备份（步骤 1 前必须创建）",
      "checkpoint.description": "保存分区文件（PersistData_1.data, appproxy.map, robot.db）和房间布局，不修改 last_map",
      "checkpoint.empty": "暂无分区工作备份",
      "checkpoint.saved_fallback_date": "已保存备份",
      "checkpoint.slot_label": "{date} — {rooms} 个房间",
      "checkpoint.slot_label_size": "{date} — {rooms} 个房间 ({size})",
      "actions.title": "重新分区与恢复房间",
      "actions.reading_stage": "正在读取当前阶段...",
      "opt.split": "分割 (split)",
      "opt.merge": "合并 (merge)",
      "opt.rename": "房间名",
      "opt.restrictions": "虚拟墙/禁区",
      "btn.prepare": "1. 清除分区",
      "btn.segment": "2. 划分地图",
      "btn.restore_rooms": "3. 恢复房间",
      "stage.blue_badge": "阶段 2 · 蓝色地图",
      "stage.blue_desc": "地图分区已清除并保留了 last_map。请点击“2. 划分地图”以触发 manual_segment_map。",
      "stage.ready_badge": "备份就绪 · 阶段 1 / 3",
      "stage.ready_desc": "工作备份已保存。您可以清除当前分区（步骤 1），或将房间恢复到新划分的地图上（步骤 3），完成后即可删除备份。",
      "stage.create_badge": "阶段 0 · 创建备份",
      "stage.create_desc": "请先点击上方工作备份中的“创建”按钮 — 这将解锁“1. 清除分区”。",
      "stage.no_map_badge": "无地图",
      "stage.no_map_desc": "正在等待扫地机器人加载地图...",
      "error.load_status": "读取地图状态失败：{error}",
      "progress.cp_creating": "正在创建分区工作备份（PersistData_1, appproxy.map, robot.db + 房间布局）...",
      "status.cp_created": "已创建分区工作备份（房间数：{rooms}）。现在可以执行“1. 清除分区”。",
      "toast.cp_created": "已创建分区工作备份",
      "error.cp_create": "创建工作备份失败：{error}",
      "confirm.cp_overwrite_title": "覆盖分区工作备份？",
      "confirm.cp_overwrite_body": "已存在一份工作备份。确定要用当前房间布局覆盖它吗？",
      "confirm.cp_overwrite_body_dated": "已存在创建于 {date} 的工作备份。确定要用当前房间布局覆盖它吗？",
      "confirm.cp_restore_title": "恢复分区工作备份？",
      "confirm.cp_restore_body": "确定要在保留 last_map 的同时恢复分区文件（PersistData_1.data, appproxy.map, robot.db）并重启扫地机器人吗？",
      "status.cp_restoring": "正在恢复分区工作备份并重启扫地机器人...",
      "status.cp_restored": "已从工作备份恢复分区，扫地机器人正在重启...",
      "error.cp_restore": "恢复工作备份失败：{error}",
      "confirm.cp_delete_title": "删除分区工作备份？",
      "confirm.cp_delete_body": "确定要永久删除临时分区工作备份（文件归档 + 房间布局）吗？",
      "progress.cp_deleting": "正在删除工作备份...",
      "status.cp_deleted": "已删除分区工作备份。",
      "toast.cp_deleted": "已删除工作备份",
      "error.cp_delete": "删除工作备份失败：{error}",
      "confirm.prepare_title": "清除地图分区？",
      "confirm.prepare_body": "确定要删除 PersistData_1.data 和 appproxy.map（保留包含新区域的 last_map）并重启扫地机器人吗？",
      "status.preparing": "正在清除地图分区并重启扫地机器人...",
      "status.prepared": "已清除分区（已保留 last_map），扫地机器人正在重启...",
      "error.prepare": "清除分区失败：{error}",
      "confirm.trigger_title": "将蓝色地图划分为房间？",
      "confirm.trigger_body": "确定要在当前地图上执行 manual_segment_map 命令吗？",
      "progress.triggering": "正在触发 manual_segment_map 并等待房间识别...",
      "status.triggered": "已在地图上识别房间：{rooms}。现在可以点击“3. 恢复房间”。",
      "error.trigger": "划分地图失败：{error}",
      "confirm.transfer_title": "从工作备份恢复房间？",
      "confirm.transfer_body": "确定要将已保存的分割、合并、名称和虚拟墙恢复到新划分的地图上吗？",
      "progress.transferring": "正在恢复分割、合并、名称和限制区域（可能需要十几秒）...",
      "report.unmatched": "新的未匹配分区 #{id}（{area} m²）— 请在 Segment Management 中命名或合并。",
      "report.warning_prefix": "注意：{warning}",
      "report.yes": "是",
      "report.no": "否",
      "status.transferred": "已恢复房间 — 分割：{splits}，合并：{merges}，已命名：{renamed}，限制区域：{restrictions}，总房间数：{total}。确认无误后可删除工作备份。",
      "toast.transferred": "房间恢复已完成",
      "error.transfer": "恢复房间失败：{error}"
    },
    ko: {
      "panel.title": "구역 재분할 및 방 복원",
      "subtitle.loading": "로봇청소기 및 맵 상태 읽는 중...",
      "subtitle.stats": "상태: {status} | 방: {rooms} | 미분할 영역(구역): {area} m²",
      "robot_status.docked": "도킹됨",
      "robot_status.idle": "대기 중",
      "robot_status.cleaning": "청소 중",
      "robot_status.returning": "복귀 중",
      "robot_status.paused": "일시정지됨",
      "robot_status.manual_control": "수동 제어",
      "robot_status.moving": "이동 중",
      "robot_status.error": "오류",
      "robot_status.charger_disconnected": "충전기 연결 해제됨",
      "robot_status.unknown": "알 수 없음",
      "badge.loading": "불러오는 중...",
      "btn.refresh": "새로고침",
      "checkpoint.title": "분할 작업 백업 (1단계 전 필수)",
      "checkpoint.description": "last_map을 건드리지 않고 분할 파일(PersistData_1.data, appproxy.map, robot.db)과 방 레이아웃을 저장합니다",
      "checkpoint.empty": "분할 작업 백업 없음",
      "checkpoint.saved_fallback_date": "저장된 백업",
      "checkpoint.slot_label": "{date} — 방 {rooms}개",
      "checkpoint.slot_label_size": "{date} — 방 {rooms}개 ({size})",
      "actions.title": "맵 재분할 및 방 복원",
      "actions.reading_stage": "현재 단계 확인 중...",
      "opt.split": "분할 (split)",
      "opt.merge": "병합 (merge)",
      "opt.rename": "이름",
      "opt.restrictions": "가상 벽/구역",
      "btn.prepare": "1. 분할 초기화",
      "btn.segment": "2. 맵 분할",
      "btn.restore_rooms": "3. 방 복원",
      "stage.blue_badge": "2단계 · 파란색 맵",
      "stage.blue_desc": "last_map을 유지한 채 분할이 초기화되었습니다. “2. 맵 분할”을 클릭하여 manual_segment_map을 실행하세요.",
      "stage.ready_badge": "백업 준비됨 · 1 / 3단계",
      "stage.ready_desc": "작업 백업이 저장되었습니다. 분할을 초기화하거나(1단계) 새로 분할된 맵에 방을 복원한 뒤(3단계) 완료 후 백업을 삭제할 수 있습니다.",
      "stage.create_badge": "0단계 · 백업 생성",
      "stage.create_desc": "먼저 위의 작업 백업에서 “생성”을 클릭하세요 — “1. 분할 초기화” 버튼이 활성화됩니다.",
      "stage.no_map_badge": "맵 없음",
      "stage.no_map_desc": "로봇청소기에서 맵을 기다리는 중...",
      "error.load_status": "맵 상태를 읽지 못했습니다: {error}",
      "progress.cp_creating": "분할 작업 백업 생성 중 (PersistData_1, appproxy.map, robot.db + 방 레이아웃)...",
      "status.cp_created": "분할 작업 백업이 생성되었습니다 (방: {rooms}개). 이제 “1. 분할 초기화”를 진행할 수 있습니다.",
      "toast.cp_created": "분할 작업 백업 생성 완료",
      "error.cp_create": "작업 백업 생성 실패: {error}",
      "confirm.cp_overwrite_title": "분할 작업 백업을 덮어쓰시겠습니까?",
      "confirm.cp_overwrite_body": "이미 작업 백업이 존재합니다. 현재 방 레이아웃으로 덮어쓰시겠습니까?",
      "confirm.cp_overwrite_body_dated": "{date}에 생성된 작업 백업이 이미 존재합니다. 현재 방 레이아웃으로 덮어쓰시겠습니까?",
      "confirm.cp_restore_title": "분할 작업 백업을 복원하시겠습니까?",
      "confirm.cp_restore_body": "last_map을 유지하면서 분할 파일(PersistData_1.data, appproxy.map, robot.db)을 복원하고 로봇청소기를 재부팅하시겠습니까?",
      "status.cp_restoring": "분할 작업 백업 복원 및 로봇청소기 재부팅 중...",
      "status.cp_restored": "작업 백업에서 분할을 복원했습니다. 로봇청소기가 재부팅 중입니다...",
      "error.cp_restore": "작업 백업 복원 실패: {error}",
      "confirm.cp_delete_title": "분할 작업 백업을 삭제하시겠습니까?",
      "confirm.cp_delete_body": "임시 분할 작업 백업(파일 아카이브 + 방 레이아웃)을 영구적으로 삭제하시겠습니까?",
      "progress.cp_deleting": "작업 백업 삭제 중...",
      "status.cp_deleted": "분할 작업 백업이 삭제되었습니다.",
      "toast.cp_deleted": "작업 백업 삭제 완료",
      "error.cp_delete": "작업 백업 삭제 실패: {error}",
      "confirm.prepare_title": "맵 분할을 초기화하시겠습니까?",
      "confirm.prepare_body": "PersistData_1.data와 appproxy.map을 삭제하고(새 구역이 포함된 last_map 유지) 로봇청소기를 재부팅하시겠습니까?",
      "status.preparing": "맵 분할 초기화 및 로봇청소기 재부팅 중...",
      "status.prepared": "분할이 초기화되었습니다 (last_map 유지됨). 로봇청소기가 재부팅 중입니다...",
      "error.prepare": "분할 초기화 실패: {error}",
      "confirm.trigger_title": "파란색 맵을 방으로 분할하시겠습니까?",
      "confirm.trigger_body": "현재 맵에서 manual_segment_map 명령을 실행하시겠습니까?",
      "progress.triggering": "manual_segment_map 실행 및 방 감지 대기 중...",
      "status.triggered": "맵에서 감지된 방: {rooms}개. 이제 “3. 방 복원”을 클릭할 수 있습니다.",
      "error.trigger": "맵 분할 실패: {error}",
      "confirm.transfer_title": "작업 백업에서 방을 복원하시겠습니까?",
      "confirm.transfer_body": "저장된 분할, 병합, 이름 및 가상 벽을 새로 분할된 맵에 복원하시겠습니까?",
      "progress.transferring": "분할, 병합, 이름 및 제한 구역 복원 중 (수십 초가 걸릴 수 있습니다)...",
      "report.unmatched": "매칭되지 않은 새 세그먼트 #{id} ({area} m²) — Segment Management에서 이름을 지정하거나 병합하세요.",
      "report.warning_prefix": "주의: {warning}",
      "report.yes": "예",
      "report.no": "아니요",
      "status.transferred": "방 복원 완료 — 분할: {splits}, 병합: {merges}, 이름 지정: {renamed}, 제한 구역: {restrictions}, 총 방 수: {total}. 확인 후 작업 백업을 삭제할 수 있습니다.",
      "toast.transferred": "방 복원이 완료되었습니다",
      "error.transfer": "방 복원 실패: {error}"
    },
    ja: {
      "panel.title": "ゾーン再分割と部屋の復元",
      "subtitle.loading": "ロボット掃除機とマップの状態を読み込み中...",
      "subtitle.stats": "状態: {status} | 部屋数: {rooms} | 未分割エリア（ゾーン）: {area} m²",
      "robot_status.docked": "充電ドック",
      "robot_status.idle": "待機中",
      "robot_status.cleaning": "清掃中",
      "robot_status.returning": "帰還中",
      "robot_status.paused": "一時停止",
      "robot_status.manual_control": "手動操作",
      "robot_status.moving": "移動中",
      "robot_status.error": "エラー",
      "robot_status.charger_disconnected": "充電器未接続",
      "robot_status.unknown": "不明",
      "badge.loading": "読み込み中...",
      "btn.refresh": "更新",
      "checkpoint.title": "分割の作業用バックアップ（ステップ 1 の前に必須）",
      "checkpoint.description": "last_map を変更せずに分割ファイル（PersistData_1.data, appproxy.map, robot.db）と部屋レイアウトを保存します",
      "checkpoint.empty": "作業用バックアップはありません",
      "checkpoint.saved_fallback_date": "保存済みバックアップ",
      "checkpoint.slot_label": "{date} — {rooms} 部屋",
      "checkpoint.slot_label_size": "{date} — {rooms} 部屋 ({size})",
      "actions.title": "マップ再分割と部屋の復元",
      "actions.reading_stage": "現在のステージを確認中...",
      "opt.split": "分割 (split)",
      "opt.merge": "結合 (merge)",
      "opt.rename": "部屋名",
      "opt.restrictions": "壁／ゾーン",
      "btn.prepare": "1. 分割をクリア",
      "btn.segment": "2. マップを分割",
      "btn.restore_rooms": "3. 部屋を復元",
      "stage.blue_badge": "ステージ 2 · 青マップ",
      "stage.blue_desc": "last_map を保持したまま分割がクリアされました。「2. マップを分割」をクリックして manual_segment_map を実行してください。",
      "stage.ready_badge": "バックアップ完了 · ステージ 1 / 3",
      "stage.ready_desc": "作業用バックアップが保存されています。分割のクリア（ステップ 1）または新しく分割されたマップへの部屋の復元（ステップ 3）を行い、完了後にバックアップを削除できます。",
      "stage.create_badge": "ステージ 0 · バックアップ作成",
      "stage.create_desc": "まず上の作業用バックアップで「作成」をクリックしてください —「1. 分割をクリア」が有効になります。",
      "stage.no_map_badge": "マップなし",
      "stage.no_map_desc": "ロボット掃除機からのマップを待機中...",
      "error.load_status": "マップ状態の読み取りに失敗しました: {error}",
      "progress.cp_creating": "分割の作業用バックアップを作成中（PersistData_1, appproxy.map, robot.db + 部屋レイアウト）...",
      "status.cp_created": "作業用バックアップを作成しました（部屋数: {rooms}）。「1. 分割をクリア」に進めます。",
      "toast.cp_created": "作業用バックアップを作成しました",
      "error.cp_create": "作業用バックアップの作成に失敗しました: {error}",
      "confirm.cp_overwrite_title": "作業用バックアップを上書きしますか？",
      "confirm.cp_overwrite_body": "すでに作業用バックアップが存在します。現在の部屋レイアウトで上書きしてもよろしいですか？",
      "confirm.cp_overwrite_body_dated": "{date} の作業用バックアップがすでに存在します。現在の部屋レイアウトで上書きしてもよろしいですか？",
      "confirm.cp_restore_title": "作業用バックアップを復元しますか？",
      "confirm.cp_restore_body": "last_map を保持したまま分割ファイル（PersistData_1.data, appproxy.map, robot.db）を復元し、ロボット掃除機を再起動してもよろしいですか？",
      "status.cp_restoring": "作業用バックアップを復元してロボット掃除機を再起動しています...",
      "status.cp_restored": "作業用バックアップから分割を復元しました。ロボット掃除機を再起動しています...",
      "error.cp_restore": "作業用バックアップの復元に失敗しました: {error}",
      "confirm.cp_delete_title": "作業用バックアップを削除しますか？",
      "confirm.cp_delete_body": "一時的な作業用バックアップ（ファイルアーカイブ + 部屋レイアウト）を完全に削除してもよろしいですか？",
      "progress.cp_deleting": "作業用バックアップを削除中...",
      "status.cp_deleted": "分割の作業用バックアップを削除しました。",
      "toast.cp_deleted": "作業用バックアップを削除しました",
      "error.cp_delete": "作業用バックアップの削除に失敗しました: {error}",
      "confirm.prepare_title": "マップの分割をクリアしますか？",
      "confirm.prepare_body": "PersistData_1.data と appproxy.map を削除し（新しいゾーンを含む last_map を保持）、ロボット掃除機を再起動してもよろしいですか？",
      "status.preparing": "マップの分割をクリアしてロボット掃除機を再起動しています...",
      "status.prepared": "分割をクリアしました（last_map を保持）。ロボット掃除機を再起動しています...",
      "error.prepare": "分割のクリアに失敗しました: {error}",
      "confirm.trigger_title": "青マップを部屋に分割しますか？",
      "confirm.trigger_body": "現在のマップに対して manual_segment_map コマンドを実行してもよろしいですか？",
      "progress.triggering": "manual_segment_map を実行し、部屋の検出を待機しています...",
      "status.triggered": "マップ上で部屋を検出しました: {rooms}。「3. 部屋を復元」をクリックできます。",
      "error.trigger": "マップの分割に失敗しました: {error}",
      "confirm.transfer_title": "作業用バックアップから部屋を復元しますか？",
      "confirm.transfer_body": "保存された分割・結合・部屋名・壁を新しく分割されたマップに復元してもよろしいですか？",
      "progress.transferring": "分割・結合・部屋名・制限エリアを復元中（十数秒かかる場合があります）...",
      "report.unmatched": "未一致の新規セグメント #{id}（{area} m²）— Segment Management で名前を付けるか結合してください。",
      "report.warning_prefix": "注意: {warning}",
      "report.yes": "はい",
      "report.no": "いいえ",
      "status.transferred": "部屋を復元しました — 分割: {splits}、結合: {merges}、名前変更: {renamed}、制限エリア: {restrictions}、合計部屋数: {total}。確認後、作業用バックアップを削除できます。",
      "toast.transferred": "部屋の復元が完了しました",
      "error.transfer": "部屋の復元に失敗しました: {error}"
    }
  });

  function formatRobotStatus(raw) {
    if (!raw) return "?";
    var key = "robot_status." + String(raw).toLowerCase();
    var translated = t(key);
    return translated !== key ? translated : raw;
  }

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
    title: t("panel.title"),
    subtitle: t("subtitle.loading"),

    mount: function (ctx) {
      var stageBadge = SDK.ui.badge(t("badge.loading"), "muted");
      ctx.titleEl.appendChild(stageBadge);

      var refreshBtn = SDK.ui.button(t("btn.refresh"), "text", function () { loadStatus(false); });
      ctx.headerActions.appendChild(refreshBtn);

      // Row 1: Shared SDK.ui.backupControl (mode: "single")
      var backupCtl = SDK.ui.backupControl({
        mode: "single",
        icon: ICON_SHIELD,
        title: t("checkpoint.title"),
        description: t("checkpoint.description"),
        emptyText: t("checkpoint.empty"),
        onCreate: handleCreateCheckpoint,
        onRestore: handleRestoreCheckpoint,
        onDelete: handleDeleteCheckpoint
      });

      // Row 2: State-enforced 1B actions
      var rowActions = SDK.ui.stackRow({
        icon: ICON_GRID,
        title: t("actions.title"),
        description: t("actions.reading_stage"),
        withOptions: true
      });
      rowActions.optionsEl.appendChild(SDK.ui.checkbox(t("opt.split"), state.optSplit, function (v) { state.optSplit = v; }).el);
      rowActions.optionsEl.appendChild(SDK.ui.checkbox(t("opt.merge"), state.optMerge, function (v) { state.optMerge = v; }).el);
      rowActions.optionsEl.appendChild(SDK.ui.checkbox(t("opt.rename"), state.optRename, function (v) { state.optRename = v; }).el);
      rowActions.optionsEl.appendChild(SDK.ui.checkbox(t("opt.restrictions"), state.optRestrictions, function (v) { state.optRestrictions = v; }).el);

      var prepBtn = SDK.ui.button(t("btn.prepare"), "warning", handlePrepare);
      var segBtn = SDK.ui.button(t("btn.segment"), "primary", handleTrigger);
      var restoreRoomsBtn = SDK.ui.button(t("btn.restore_rooms"), "primary", handleTransfer);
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
          ctx.setSubtitle(t("subtitle.loading"));
        } else {
          ctx.setSubtitle(t("subtitle.stats", {
            status: formatRobotStatus(state.robotStatus),
            rooms: state.segmentCount,
            area: (state.floorArea / 10000).toFixed(2)
          }));
        }

        if (cp.exists) {
          var sz = SDK.formatBytes(cp.size);
          var dateStr = cp.date || t("checkpoint.saved_fallback_date");
          var label = sz
            ? t("checkpoint.slot_label_size", { date: dateStr, rooms: cp.segment_count, size: sz })
            : t("checkpoint.slot_label", { date: dateStr, rooms: cp.segment_count });
          backupCtl.setSingleState(true, label);
        } else {
          backupCtl.setSingleState(false, t("checkpoint.empty"));
        }

        // Dynamic stage badge & guidance text (strict 1B flow)
        if (state.segmentCount === 0 && state.floorArea > 0) {
          stageBadge.textContent = t("stage.blue_badge");
          stageBadge.className = "vp-badge vp-badge-ok";
          rowActions.descEl.textContent = t("stage.blue_desc");
        } else if (state.segmentCount > 0 && hasCompleteCp) {
          stageBadge.textContent = t("stage.ready_badge");
          stageBadge.className = "vp-badge vp-badge-ok";
          rowActions.descEl.textContent = t("stage.ready_desc");
        } else if (state.segmentCount > 0) {
          stageBadge.textContent = t("stage.create_badge");
          stageBadge.className = "vp-badge vp-badge-muted";
          rowActions.descEl.textContent = t("stage.create_desc");
        } else {
          stageBadge.textContent = t("stage.no_map_badge");
          stageBadge.className = "vp-badge vp-badge-muted";
          rowActions.descEl.textContent = t("stage.no_map_desc");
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
            ctx.setStatus(t("error.load_status", { error: err.message }), "error");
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
          ctx.setProgress(null, t("progress.cp_creating"));
          SDK.apiFetch(API + "/checkpoint", { method: "POST" })
            .then(function (data) {
              if (data.checkpoint) state.checkpoint = data.checkpoint;
              var msg = t("status.cp_created", { rooms: state.checkpoint.segment_count || 0 });
              ctx.setStatus(msg, "success");
              SDK.notify(t("toast.cp_created"), "success");
              return loadStatus(true);
            })
            .catch(function (err) {
              ctx.setStatus(t("error.cp_create", { error: err.message }), "error");
            })
            .finally(function () {
              state.busy = false;
              ctx.clearProgress();
              updateControls();
            });
        }

        if (state.checkpoint.exists) {
          var bodyMsg = state.checkpoint.date
            ? t("confirm.cp_overwrite_body_dated", { date: state.checkpoint.date })
            : t("confirm.cp_overwrite_body");
          SDK.confirm(t("confirm.cp_overwrite_title"), bodyMsg)
            .then(function (ok) { if (ok) doCreate(); });
        } else {
          doCreate();
        }
      }

      function handleRestoreCheckpoint() {
        if (state.busy || !state.checkpoint.has_archive) return;
        SDK.confirm(
          t("confirm.cp_restore_title"),
          t("confirm.cp_restore_body")
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setStatus(t("status.cp_restoring"), "info");
          SDK.apiFetch(API + "/checkpoint/restore", { method: "POST" })
            .then(function () {
              ctx.setStatus(t("status.cp_restored"), "success");
              SDK.pollUntilOnline(ctx);
            })
            .catch(function (err) {
              state.busy = false;
              ctx.clearProgress();
              ctx.setStatus(t("error.cp_restore", { error: err.message }), "error");
              updateControls();
            });
        });
      }

      function handleDeleteCheckpoint() {
        if (state.busy || !state.checkpoint.exists) return;
        SDK.confirm(
          t("confirm.cp_delete_title"),
          t("confirm.cp_delete_body")
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setProgress(null, t("progress.cp_deleting"));
          SDK.apiFetch(API + "/checkpoint/delete", { method: "POST" })
            .then(function () {
              ctx.setStatus(t("status.cp_deleted"), "success");
              SDK.notify(t("toast.cp_deleted"), "success");
              return loadStatus(true);
            })
            .catch(function (err) {
              ctx.setStatus(t("error.cp_delete", { error: err.message }), "error");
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
          t("confirm.prepare_title"),
          t("confirm.prepare_body")
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setStatus(t("status.preparing"), "info");
          SDK.apiFetch(API + "/prepare", { method: "POST" })
            .then(function () {
              ctx.setStatus(t("status.prepared"), "success");
              SDK.pollUntilOnline(ctx);
            })
            .catch(function (err) {
              state.busy = false;
              ctx.clearProgress();
              ctx.setStatus(t("error.prepare", { error: err.message }), "error");
              updateControls();
            });
        });
      }

      function handleTrigger() {
        if (state.busy) return;
        SDK.confirm(
          t("confirm.trigger_title"),
          t("confirm.trigger_body")
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setProgress(null, t("progress.triggering"));
          SDK.apiFetch(API + "/trigger-segment", { method: "POST" })
            .then(function (data) {
              if (data.warning) {
                ctx.setStatus(data.warning, "info");
              } else {
                var msg = t("status.triggered", { rooms: data.segment_count });
                ctx.setStatus(msg, "success");
                SDK.notify(msg, "success");
              }
              return loadStatus(true);
            })
            .catch(function (err) {
              ctx.setStatus(t("error.trigger", { error: err.message }), "error");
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
          t("confirm.transfer_title"),
          t("confirm.transfer_body")
        ).then(function (ok) {
          if (!ok) return;
          state.busy = true;
          updateControls();
          ctx.setProgress(null, t("progress.transferring"));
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
                  lines.push(t("report.unmatched", {
                    id: u.id,
                    area: (u.area / 10000).toFixed(2)
                  }));
                });
              }
              if (Array.isArray(rep.warnings)) {
                rep.warnings.forEach(function (w) {
                  lines.push(t("report.warning_prefix", { warning: w }));
                });
              }

              var summary = t("status.transferred", {
                splits: rep.splits_performed,
                merges: rep.merges_performed,
                renamed: rep.renamed_count,
                restrictions: rep.restrictions_restored ? t("report.yes") : t("report.no"),
                total: rep.resulting_segment_count
              });
              ctx.setStatus(summary, rep.warnings && rep.warnings.length > 0 ? "info" : "success", lines);
              SDK.notify(t("toast.transferred"), "success");
              return loadStatus(true);
            })
            .catch(function (err) {
              ctx.setStatus(t("error.transfer", { error: err.message }), "error");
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
