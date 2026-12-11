(function () {
  "use strict";

  if (window.ValetudoPluginsSDK) {
    return;
  }

  var PANEL_ATTR = "data-vp-panel-id";
  var MODAL_ID = "vp-modal-overlay";
  var TOAST_STACK_ID = "vp-toast-stack";

  var panels = [];
  var instances = {};
  var renderQueued = false;
  var initialized = false;

  var DEFAULT_LANG = "en";
  var SUPPORTED_LANGS = ["en", "pl", "de", "es", "fr", "zh", "ko", "ja"];
  var catalogs = {};

  function normalizeLangTag(tag) {
    return String(tag || "").trim().toLowerCase().replace(/_/g, "-");
  }

  function resolveLang(candidates, supportedList) {
    var supported = Array.isArray(supportedList) && supportedList.length > 0
      ? supportedList
      : SUPPORTED_LANGS;
    var canonical = {};
    for (var s = 0; s < supported.length; s++) {
      var normSup = normalizeLangTag(supported[s]);
      if (normSup) canonical[normSup] = supported[s];
    }

    var list = [];
    if (Array.isArray(candidates)) {
      list = candidates;
    } else if (typeof candidates === "string" && candidates) {
      list = candidates.split(",");
    }

    for (var i = 0; i < list.length; i++) {
      var raw = String(list[i] || "").split(";")[0];
      var tag = normalizeLangTag(raw);
      if (!tag || tag === "*") continue;
      if (canonical[tag]) return canonical[tag];
      var primary = tag.split("-")[0];
      if (canonical[primary]) return canonical[primary];
    }
    return DEFAULT_LANG;
  }

  function getBrowserCandidates() {
    var out = [];
    if (typeof navigator !== "undefined") {
      if (Array.isArray(navigator.languages)) {
        for (var i = 0; i < navigator.languages.length; i++) {
          if (navigator.languages[i]) out.push(navigator.languages[i]);
        }
      }
      if (navigator.language) out.push(navigator.language);
      if (navigator.userLanguage) out.push(navigator.userLanguage);
    }
    return out;
  }

  function formatTemplate(tpl, params) {
    var str = String(tpl == null ? "" : tpl);
    if (!params || typeof params !== "object") return str;
    return str.replace(/\{([a-zA-Z0-9_]+)\}/g, function (match, key) {
      return Object.prototype.hasOwnProperty.call(params, key) && params[key] != null
        ? String(params[key])
        : match;
    });
  }

  var i18n = {
    defaultLang: DEFAULT_LANG,
    getSupportedLangs: function () {
      return SUPPORTED_LANGS.slice();
    },
    resolveLang: resolveLang,
    getBrowserCandidates: getBrowserCandidates,
    getLang: function () {
      return resolveLang(getBrowserCandidates(), SUPPORTED_LANGS);
    },
    format: formatTemplate,
    register: function (namespace, translationsByLang) {
      if (!namespace || !translationsByLang || typeof translationsByLang !== "object") return;
      if (!catalogs[namespace]) catalogs[namespace] = {};
      var langs = Object.keys(translationsByLang);
      for (var i = 0; i < langs.length; i++) {
        var code = normalizeLangTag(langs[i]);
        if (!code) continue;
        if (SUPPORTED_LANGS.indexOf(code) === -1) {
          SUPPORTED_LANGS.push(code);
        }
        catalogs[namespace][code] = Object.assign(
          catalogs[namespace][code] || {},
          translationsByLang[langs[i]] || {}
        );
      }
    },
    t: function (namespace, key, params) {
      var lang = i18n.getLang();
      var ns = catalogs[namespace] || {};
      var tpl = (ns[lang] && ns[lang][key]) ||
        (ns[DEFAULT_LANG] && ns[DEFAULT_LANG][key]) ||
        key;
      return formatTemplate(tpl, params);
    },
    use: function (namespace, translationsByLang) {
      if (translationsByLang) {
        i18n.register(namespace, translationsByLang);
      }
      return function (key, params) {
        return i18n.t(namespace, key, params);
      };
    },
    localizeManifest: function (plugin) {
      var p = plugin || {};
      var lang = i18n.getLang();
      var map = p.i18n || {};
      var loc = map[lang] || map[DEFAULT_LANG] || {};
      return {
        name: loc.name || p.name || p.id || "",
        description: loc.description || p.description || ""
      };
    },
    _catalogs: catalogs
  };

  var sdkT = i18n.use("sdk", {
    en: {
      "confirm.yes": "Yes",
      "confirm.no": "No",
      "poll.waiting": "Waiting for the vacuum to restart...",
      "poll.timeout": "Timed out waiting for the vacuum to come back online. Please refresh the page manually.",
      "poll.online_progress": "Vacuum is back online",
      "poll.online_status": "Vacuum is back online. Refreshing page...",
      "poll.online_toast": "Vacuum is back online — refreshing interface",
      "backup.title": "Backup",
      "backup.select_aria": "Select backup",
      "backup.empty_single": "No saved backup",
      "backup.saved": "Backup saved",
      "backup.create": "Create",
      "backup.restore": "Restore",
      "backup.delete": "Delete",
      "backup.empty_list": "-- No saved backups --",
      "backup.select_placeholder": "-- Select a backup from the list --"
    },
    pl: {
      "confirm.yes": "Tak",
      "confirm.no": "Nie",
      "poll.waiting": "Oczekiwanie na ponowne uruchomienie odkurzacza...",
      "poll.timeout": "Przekroczono czas oczekiwania na powrót odkurzacza. Odśwież stronę ręcznie.",
      "poll.online_progress": "Odkurzacz wrócił online",
      "poll.online_status": "Odkurzacz wrócił online. Odświeżam stronę...",
      "poll.online_toast": "Odkurzacz wrócił online — odświeżam interfejs",
      "backup.title": "Kopia zapasowa",
      "backup.select_aria": "Wybór kopii zapasowej",
      "backup.empty_single": "Brak zapisanej kopii",
      "backup.saved": "Kopia zapisana",
      "backup.create": "Utwórz",
      "backup.restore": "Przywróć",
      "backup.delete": "Usuń",
      "backup.empty_list": "-- Brak zapisanych kopii --",
      "backup.select_placeholder": "-- Wybierz kopię z listy --"
    },
    de: {
      "confirm.yes": "Ja",
      "confirm.no": "Nein",
      "poll.waiting": "Warte auf den Neustart des Saugroboters...",
      "poll.timeout": "Zeitüberschreitung beim Warten auf den Saugroboter. Bitte aktualisieren Sie die Seite manuell.",
      "poll.online_progress": "Saugroboter ist wieder online",
      "poll.online_status": "Saugroboter ist wieder online. Seite wird aktualisiert...",
      "poll.online_toast": "Saugroboter ist wieder online — Oberfläche wird aktualisiert",
      "backup.title": "Sicherung",
      "backup.select_aria": "Sicherung auswählen",
      "backup.empty_single": "Keine gespeicherte Sicherung",
      "backup.saved": "Sicherung gespeichert",
      "backup.create": "Erstellen",
      "backup.restore": "Wiederherstellen",
      "backup.delete": "Löschen",
      "backup.empty_list": "-- Keine gespeicherten Sicherungen --",
      "backup.select_placeholder": "-- Sicherung aus der Liste wählen --"
    },
    es: {
      "confirm.yes": "Sí",
      "confirm.no": "No",
      "poll.waiting": "Esperando a que el robot aspirador se reinicie...",
      "poll.timeout": "Se agotó el tiempo de espera para que el robot vuelva a estar en línea. Actualiza la página manualmente.",
      "poll.online_progress": "El robot aspirador vuelve a estar en línea",
      "poll.online_status": "El robot aspirador vuelve a estar en línea. Actualizando la página...",
      "poll.online_toast": "El robot aspirador vuelve a estar en línea — actualizando interfaz",
      "backup.title": "Copia de seguridad",
      "backup.select_aria": "Seleccionar copia de seguridad",
      "backup.empty_single": "Sin copia de seguridad guardada",
      "backup.saved": "Copia de seguridad guardada",
      "backup.create": "Crear",
      "backup.restore": "Restaurar",
      "backup.delete": "Eliminar",
      "backup.empty_list": "-- Sin copias de seguridad guardadas --",
      "backup.select_placeholder": "-- Selecciona una copia de la lista --"
    },
    fr: {
      "confirm.yes": "Oui",
      "confirm.no": "Non",
      "poll.waiting": "En attente du redémarrage de l'aspirateur...",
      "poll.timeout": "Délai d'attente dépassé pour le retour en ligne de l'aspirateur. Veuillez actualiser la page manuellement.",
      "poll.online_progress": "L'aspirateur est de nouveau en ligne",
      "poll.online_status": "L'aspirateur est de nouveau en ligne. Actualisation de la page...",
      "poll.online_toast": "L'aspirateur est de nouveau en ligne — actualisation de l'interface",
      "backup.title": "Sauvegarde",
      "backup.select_aria": "Sélectionner une sauvegarde",
      "backup.empty_single": "Aucune sauvegarde enregistrée",
      "backup.saved": "Sauvegarde enregistrée",
      "backup.create": "Créer",
      "backup.restore": "Restaurer",
      "backup.delete": "Supprimer",
      "backup.empty_list": "-- Aucune sauvegarde enregistrée --",
      "backup.select_placeholder": "-- Sélectionner une sauvegarde dans la liste --"
    },
    zh: {
      "confirm.yes": "是",
      "confirm.no": "否",
      "poll.waiting": "正在等待扫地机器人重启...",
      "poll.timeout": "等待扫地机器人恢复在线超时，请手动刷新页面。",
      "poll.online_progress": "扫地机器人已恢复在线",
      "poll.online_status": "扫地机器人已恢复在线，正在刷新页面...",
      "poll.online_toast": "扫地机器人已恢复在线 — 正在刷新界面",
      "backup.title": "备份",
      "backup.select_aria": "选择备份",
      "backup.empty_single": "暂无已保存的备份",
      "backup.saved": "备份已保存",
      "backup.create": "创建",
      "backup.restore": "恢复",
      "backup.delete": "删除",
      "backup.empty_list": "-- 暂无已保存的备份 --",
      "backup.select_placeholder": "-- 从列表中选择备份 --"
    },
    ko: {
      "confirm.yes": "예",
      "confirm.no": "아니요",
      "poll.waiting": "로봇청소기 재시작 대기 중...",
      "poll.timeout": "로봇청소기 온라인 복귀 대기 시간이 초과되었습니다. 페이지를 수동으로 새로고침해 주세요.",
      "poll.online_progress": "로봇청소기가 온라인으로 복귀했습니다",
      "poll.online_status": "로봇청소기가 온라인으로 복귀했습니다. 페이지를 새로고침하는 중...",
      "poll.online_toast": "로봇청소기가 온라인으로 복귀했습니다 — 인터페이스 새로고침 중",
      "backup.title": "백업",
      "backup.select_aria": "백업 선택",
      "backup.empty_single": "저장된 백업 없음",
      "backup.saved": "백업 저장됨",
      "backup.create": "생성",
      "backup.restore": "복원",
      "backup.delete": "삭제",
      "backup.empty_list": "-- 저장된 백업 없음 --",
      "backup.select_placeholder": "-- 목록에서 백업 선택 --"
    },
    ja: {
      "confirm.yes": "はい",
      "confirm.no": "いいえ",
      "poll.waiting": "ロボット掃除機の再起動を待機しています...",
      "poll.timeout": "ロボット掃除機のオンライン復帰がタイムアウトしました。手動でページを更新してください。",
      "poll.online_progress": "ロボット掃除機がオンラインに復帰しました",
      "poll.online_status": "ロボット掃除機がオンラインに復帰しました。ページを更新しています...",
      "poll.online_toast": "ロボット掃除機がオンラインに復帰しました — 画面を更新しています",
      "backup.title": "バックアップ",
      "backup.select_aria": "バックアップを選択",
      "backup.empty_single": "保存されたバックアップはありません",
      "backup.saved": "バックアップ保存済み",
      "backup.create": "作成",
      "backup.restore": "復元",
      "backup.delete": "削除",
      "backup.empty_list": "-- 保存されたバックアップはありません --",
      "backup.select_placeholder": "-- リストからバックアップを選択 --"
    }
  });

  function normalizeHash(h) {
    var s = (h || window.location.hash || "").split("?")[0];
    if (s.length > 1 && s.charAt(s.length - 1) === "/") {
      s = s.slice(0, -1);
    }
    return s;
  }

  function matchesRoute(routes) {
    var cur = normalizeHash(window.location.hash);
    for (var i = 0; i < routes.length; i++) {
      if (normalizeHash(routes[i]) === cur) {
        return true;
      }
    }
    return false;
  }

  function isDarkTheme() {
    var bg = window.getComputedStyle(document.body).backgroundColor || "";
    var m = bg.match(/\d+/g);
    if (m && m.length >= 3) {
      var r = parseInt(m[0], 10);
      var g = parseInt(m[1], 10);
      var b = parseInt(m[2], 10);
      return (0.299 * r + 0.587 * g + 0.114 * b) / 255 < 0.5;
    }
    return window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches;
  }

  function isPageElement(el) {
    return (
      el &&
      !el.closest("nav, header, .MuiDrawer-root, .MuiAppBar-root") &&
      !el.closest("[" + PANEL_ATTR + "]") &&
      (el.offsetParent !== null || el.getClientRects().length > 0)
    );
  }

  function findFirstPageEl(selector) {
    var root = document.getElementById("root");
    if (!root) return null;
    var els = root.querySelectorAll(selector);
    for (var i = 0; i < els.length; i++) {
      if (isPageElement(els[i])) return els[i];
    }
    return null;
  }

  function findMountContainer() {
    var root = document.getElementById("root");
    if (!root) return null;

    var lists = root.querySelectorAll("ul.MuiList-root");
    for (var k = lists.length - 1; k >= 0; k--) {
      var list = lists[k];
      if (!isPageElement(list)) continue;
      var paper = list.closest(".MuiPaper-root");
      if (paper && isPageElement(paper)) {
        return paper;
      }
      if (list.parentElement && isPageElement(list.parentElement)) {
        return list.parentElement;
      }
    }

    var papers = root.querySelectorAll(".MuiPaper-root");
    for (var p = papers.length - 1; p >= 0; p--) {
      if (isPageElement(papers[p])) return papers[p];
    }
    return null;
  }

  function sampleThemeVars() {
    var dark = isDarkTheme();
    var bodyCs = window.getComputedStyle(document.body);
    var vars = {
      dark: dark,
      fontFamily: bodyCs.fontFamily || '"IBM Plex Sans", "Helvetica", sans-serif',
      textPrimary: bodyCs.color || (dark ? "#ffffff" : "rgba(0, 0, 0, 0.87)"),
      textSecondary: dark ? "rgba(255, 255, 255, 0.7)" : "rgba(0, 0, 0, 0.6)",
      divider: dark ? "rgba(255, 255, 255, 0.12)" : "rgba(0, 0, 0, 0.12)",
      avatarBg: dark ? "#757575" : "#bdbdbd",
      avatarColor: dark ? "#121212" : "#ffffff",
      primarySize: "1.0714rem",
      primaryWeight: "400",
      primaryLineHeight: "1.5",
      primarySpacing: "0.00938em",
      secondarySize: "0.9375rem",
      secondaryWeight: "400",
      secondaryLineHeight: "1.43",
      secondarySpacing: "0.01071em",
      btnFontSize: "0.9375rem",
      btnFontWeight: "500",
      btnLineHeight: "1.75",
      btnLetterSpacing: "0.02857em",
      btnRadius: "4px",
      btnTransform: "uppercase",
      paperBgColor: dark ? "#1e1e1e" : "#ffffff",
      paperBgImage: dark
        ? "linear-gradient(rgba(255, 255, 255, 0.05), rgba(255, 255, 255, 0.05))"
        : "none",
      avatarClass: "MuiAvatar-root MuiAvatar-circular MuiAvatar-colorDefault",
      primaryClass: "MuiTypography-root MuiTypography-body1 MuiListItemText-primary",
      secondaryClass: "MuiTypography-root MuiTypography-body2 MuiListItemText-secondary"
    };

    var primaryEl = findFirstPageEl(".MuiListItemText-primary");
    if (primaryEl) {
      var pcs = window.getComputedStyle(primaryEl);
      vars.primaryClass = primaryEl.className || vars.primaryClass;
      vars.fontFamily = pcs.fontFamily;
      vars.textPrimary = pcs.color;
      vars.primarySize = pcs.fontSize;
      vars.primaryWeight = pcs.fontWeight;
      vars.primaryLineHeight = pcs.lineHeight;
      vars.primarySpacing = pcs.letterSpacing;
    }

    var secondaryEl = findFirstPageEl(".MuiListItemText-secondary");
    if (secondaryEl) {
      var scs = window.getComputedStyle(secondaryEl);
      vars.secondaryClass = secondaryEl.className || vars.secondaryClass;
      vars.textSecondary = scs.color;
      vars.secondarySize = scs.fontSize;
      vars.secondaryWeight = scs.fontWeight;
      vars.secondaryLineHeight = scs.lineHeight;
      vars.secondarySpacing = scs.letterSpacing;
    }

    var avatarEl = findFirstPageEl(".MuiAvatar-root");
    if (avatarEl) {
      var acs = window.getComputedStyle(avatarEl);
      vars.avatarClass = avatarEl.className || vars.avatarClass;
      vars.avatarBg = acs.backgroundColor;
      vars.avatarColor = acs.color;
    }

    var dividerEl = findFirstPageEl("li.MuiDivider-root, hr.MuiDivider-root");
    if (dividerEl) {
      var dcs = window.getComputedStyle(dividerEl);
      if (dcs.borderBottomColor && dcs.borderBottomColor !== "rgba(0, 0, 0, 0)") {
        vars.divider = dcs.borderBottomColor;
      } else if (dcs.borderColor && dcs.borderColor !== "rgba(0, 0, 0, 0)") {
        vars.divider = dcs.borderColor;
      }
    }

    var btnEl = findFirstPageEl(".MuiButton-outlined");
    if (btnEl) {
      var bcs = window.getComputedStyle(btnEl);
      vars.btnFontSize = bcs.fontSize;
      vars.btnFontWeight = bcs.fontWeight;
      vars.btnLineHeight = bcs.lineHeight;
      vars.btnLetterSpacing = bcs.letterSpacing;
      vars.btnRadius = bcs.borderRadius;
      vars.btnTransform = bcs.textTransform;
    }

    var container = findMountContainer();
    if (container) {
      var ppcs = window.getComputedStyle(container);
      if (ppcs.backgroundColor && ppcs.backgroundColor !== "rgba(0, 0, 0, 0)") {
        vars.paperBgColor = ppcs.backgroundColor;
      }
      vars.paperBgImage = ppcs.backgroundImage || "none";
    }

    return vars;
  }

  function applyThemeVars(el, baseClass) {
    var v = sampleThemeVars();
    el.className = (baseClass ? baseClass + " " : "") + (v.dark ? "vp-dark" : "vp-light");
    el.style.setProperty("--vp-font-family", v.fontFamily);
    el.style.setProperty("--vp-text-primary", v.textPrimary);
    el.style.setProperty("--vp-text-secondary", v.textSecondary);
    el.style.setProperty("--vp-divider", v.divider);
    el.style.setProperty("--vp-avatar-bg", v.avatarBg);
    el.style.setProperty("--vp-avatar-color", v.avatarColor);
    el.style.setProperty("--vp-primary-size", v.primarySize);
    el.style.setProperty("--vp-primary-weight", v.primaryWeight);
    el.style.setProperty("--vp-primary-lh", v.primaryLineHeight);
    el.style.setProperty("--vp-primary-ls", v.primarySpacing);
    el.style.setProperty("--vp-sec-size", v.secondarySize);
    el.style.setProperty("--vp-sec-weight", v.secondaryWeight);
    el.style.setProperty("--vp-sec-lh", v.secondaryLineHeight);
    el.style.setProperty("--vp-sec-ls", v.secondarySpacing);
    el.style.setProperty("--vp-btn-size", v.btnFontSize);
    el.style.setProperty("--vp-btn-weight", v.btnFontWeight);
    el.style.setProperty("--vp-btn-lh", v.btnLineHeight);
    el.style.setProperty("--vp-btn-ls", v.btnLetterSpacing);
    el.style.setProperty("--vp-btn-radius", v.btnRadius);
    el.style.setProperty("--vp-btn-transform", v.btnTransform);
    el.style.setProperty("--vp-paper-bg-color", v.paperBgColor);
    el.style.setProperty("--vp-paper-bg-image", v.paperBgImage);

    var avatars = el.querySelectorAll(".vp-avatar");
    for (var i = 0; i < avatars.length; i++) {
      avatars[i].className = v.avatarClass + " vp-avatar";
    }
    var primaries = el.querySelectorAll(".vp-primary-text");
    for (var j = 0; j < primaries.length; j++) {
      primaries[j].className = v.primaryClass + " vp-primary-text";
    }
    var secondaries = el.querySelectorAll(".vp-secondary-text");
    for (var k = 0; k < secondaries.length; k++) {
      secondaries[k].className = v.secondaryClass + " vp-secondary-text";
    }
    return v;
  }

  function formatBytes(bytes) {
    if (typeof bytes !== "number" || isNaN(bytes) || bytes < 0) return "";
    if (bytes < 1024) return bytes + " B";
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + " KB";
    return (bytes / (1024 * 1024)).toFixed(2) + " MB";
  }

  function apiFetch(url, options) {
    var src = options || {};
    var headers = Object.assign({ "Accept-Language": i18n.getLang() }, src.headers || {});
    var opts = Object.assign({ credentials: "same-origin" }, src, { headers: headers });
    return fetch(url, opts).then(function (res) {
      return res
        .json()
        .catch(function () {
          return { ok: false, error: "HTTP " + res.status };
        })
        .then(function (data) {
          if (!res.ok || (data && data.ok === false)) {
            throw new Error((data && data.error) || "HTTP " + res.status);
          }
          return data;
        });
    });
  }

  function notify(message, type, durationMs) {
    var stack = document.getElementById(TOAST_STACK_ID);
    if (!stack) {
      stack = document.createElement("div");
      stack.id = TOAST_STACK_ID;
      document.body.appendChild(stack);
    }
    var toast = document.createElement("div");
    toast.className = "vp-toast vp-toast-" + (type || "info");
    toast.textContent = message;
    stack.appendChild(toast);

    window.requestAnimationFrame(function () {
      toast.classList.add("vp-toast-visible");
    });

    var ttl = typeof durationMs === "number" ? durationMs : 4500;
    window.setTimeout(function () {
      toast.classList.remove("vp-toast-visible");
      window.setTimeout(function () {
        if (toast.parentElement) toast.parentElement.removeChild(toast);
      }, 220);
    }, ttl);
  }

  function confirmModal(title, message) {
    return new Promise(function (resolve) {
      var existing = document.getElementById(MODAL_ID);
      if (existing) existing.remove();

      var overlay = document.createElement("div");
      overlay.id = MODAL_ID;
      applyThemeVars(overlay, "");

      var box = document.createElement("div");
      box.className = "vp-modal-box";

      var h = document.createElement("h2");
      h.className = "vp-modal-title";
      h.textContent = title;

      var content = document.createElement("div");
      content.className = "vp-modal-content";

      var p = document.createElement("p");
      p.className = "vp-modal-body";
      p.textContent = message;
      content.appendChild(p);

      var actions = document.createElement("div");
      actions.className = "vp-modal-actions";

      var yesBtn = document.createElement("button");
      yesBtn.type = "button";
      yesBtn.className = "vp-btn vp-btn-text";
      yesBtn.textContent = sdkT("confirm.yes");

      var noBtn = document.createElement("button");
      noBtn.type = "button";
      noBtn.className = "vp-btn vp-btn-text";
      noBtn.textContent = sdkT("confirm.no");

      function close(res) {
        document.removeEventListener("keydown", onKeyDown);
        overlay.remove();
        resolve(res);
      }

      function onKeyDown(e) {
        if (e.key === "Escape") close(false);
      }

      yesBtn.addEventListener("click", function () { close(true); });
      noBtn.addEventListener("click", function () { close(false); });
      overlay.addEventListener("click", function (e) {
        if (e.target === overlay) close(false);
      });
      document.addEventListener("keydown", onKeyDown);

      actions.appendChild(yesBtn);
      actions.appendChild(noBtn);
      box.appendChild(h);
      box.appendChild(content);
      box.appendChild(actions);
      overlay.appendChild(box);
      document.body.appendChild(overlay);
      yesBtn.focus();
    });
  }

  function pollUntilOnline(ctx, opts) {
    var cfg = opts || {};
    var maxAttempts = cfg.maxAttempts || 45;
    var intervalMs = cfg.intervalMs || 3000;
    var delayMs = typeof cfg.initialDelayMs === "number" ? cfg.initialDelayMs : 4000;
    var attempts = 0;

    if (ctx && ctx.setProgress) {
      ctx.setProgress(null, cfg.waitingLabel || sdkT("poll.waiting"));
    }

    window.setTimeout(function () {
      var timer = window.setInterval(function () {
        attempts++;
        if (attempts > maxAttempts) {
          window.clearInterval(timer);
          if (ctx) {
            ctx.clearProgress();
            ctx.setStatus(sdkT("poll.timeout"), "error");
          }
          if (typeof cfg.onTimeout === "function") cfg.onTimeout();
          return;
        }
        fetch("/api/v2/valetudo/version", { credentials: "same-origin", cache: "no-store" })
          .then(function (r) {
            if (r.ok) {
              window.clearInterval(timer);
              if (ctx) {
                ctx.setProgress(100, sdkT("poll.online_progress"));
                ctx.setStatus(sdkT("poll.online_status"), "success");
              }
              notify(sdkT("poll.online_toast"), "success", 2500);
              if (typeof cfg.onOnline === "function") {
                cfg.onOnline();
              } else {
                window.setTimeout(function () { window.location.reload(); }, 1000);
              }
            }
          })
          .catch(function () {});
      }, intervalMs);
    }, delayMs);
  }

  /* Reusable UI Element Builders */
  var ui = {
    icon: function (pathD) {
      var ns = "http://www.w3.org/2000/svg";
      var svg = document.createElementNS(ns, "svg");
      svg.setAttribute("viewBox", "0 0 24 24");
      svg.setAttribute("aria-hidden", "true");
      svg.setAttribute("class", "vp-svg-icon");
      var path = document.createElementNS(ns, "path");
      path.setAttribute("d", pathD);
      svg.appendChild(path);
      return svg;
    },

    divider: function () {
      var li = document.createElement("li");
      li.setAttribute("role", "separator");
      li.className = "vp-divider-li";
      return li;
    },

    button: function (label, variant, onClick) {
      var btn = document.createElement("button");
      btn.type = "button";
      btn.className = "vp-btn vp-btn-" + (variant || "primary");
      btn.textContent = label;
      if (typeof onClick === "function") {
        btn.addEventListener("click", onClick);
      }
      return btn;
    },

    select: function (ariaLabel, onChange) {
      var sel = document.createElement("select");
      sel.className = "vp-select";
      if (ariaLabel) sel.setAttribute("aria-label", ariaLabel);
      if (typeof onChange === "function") {
        sel.addEventListener("change", function () { onChange(sel.value); });
      }
      return sel;
    },

    checkbox: function (labelText, checked, onChange) {
      var lbl = document.createElement("label");
      lbl.className = "vp-check-label";
      var cb = document.createElement("input");
      cb.type = "checkbox";
      cb.checked = Boolean(checked);
      if (typeof onChange === "function") {
        cb.addEventListener("change", function () { onChange(cb.checked); });
      }
      var span = document.createElement("span");
      span.textContent = labelText;
      lbl.appendChild(cb);
      lbl.appendChild(span);
      return { el: lbl, input: cb };
    },

    badge: function (text, variant) {
      var span = document.createElement("span");
      span.className = "vp-badge vp-badge-" + (variant || "muted");
      span.textContent = text;
      return span;
    },

    row: function (opts) {
      var li = document.createElement("li");
      li.className = "vp-list-item";

      var avWrap = document.createElement("div");
      avWrap.className = "vp-avatar-wrap";
      var av = document.createElement("div");
      av.className = "vp-avatar";
      av.appendChild(ui.icon(opts.icon));
      avWrap.appendChild(av);

      var textDiv = document.createElement("div");
      textDiv.className = "vp-item-text";

      var title = document.createElement("span");
      title.className = "vp-primary-text";
      title.textContent = opts.title || "";

      var desc = document.createElement("p");
      desc.className = "vp-secondary-text";
      desc.textContent = opts.description || "";

      textDiv.appendChild(title);
      textDiv.appendChild(desc);

      li.appendChild(avWrap);
      li.appendChild(textDiv);
      if (opts.actionEl) {
        li.appendChild(opts.actionEl);
      }

      return { el: li, titleEl: title, descEl: desc };
    },

    stackRow: function (opts) {
      var li = document.createElement("li");
      li.className = "vp-list-item vp-list-item-stack";

      var head = document.createElement("div");
      head.className = "vp-list-item-head";

      var avWrap = document.createElement("div");
      avWrap.className = "vp-avatar-wrap";
      var av = document.createElement("div");
      av.className = "vp-avatar";
      av.appendChild(ui.icon(opts.icon));
      avWrap.appendChild(av);

      var textDiv = document.createElement("div");
      textDiv.className = "vp-item-text";

      var title = document.createElement("span");
      title.className = "vp-primary-text";
      title.textContent = opts.title || "";

      var desc = document.createElement("p");
      desc.className = "vp-secondary-text";
      desc.textContent = opts.description || "";

      textDiv.appendChild(title);
      textDiv.appendChild(desc);

      head.appendChild(avWrap);
      head.appendChild(textDiv);
      li.appendChild(head);

      var optionsEl = null;
      if (opts.withOptions) {
        optionsEl = document.createElement("div");
        optionsEl.className = "vp-options";
        li.appendChild(optionsEl);
      }

      var controlsEl = document.createElement("div");
      controlsEl.className = "vp-controls";
      li.appendChild(controlsEl);

      return {
        el: li,
        titleEl: title,
        descEl: desc,
        optionsEl: optionsEl,
        controlsEl: controlsEl
      };
    },

    backupControl: function (opts) {
      var mode = opts.mode === "multi" ? "multi" : "single";
      var row = ui.stackRow({
        icon: opts.icon || "M17 3H5c-1.11 0-2 .9-2 2v14c0 1.1.89 2 2 2h14c1.1 0 2-.9 2-2V7zm-5 16c-1.66 0-3-1.34-3-3s1.34-3 3-3 3 1.34 3 3-1.34 3-3 3m3-10H5V5h10z",
        title: opts.title || sdkT("backup.title"),
        description: opts.description || ""
      });

      var selectEl = null;
      var slotEl = null;

      if (mode === "multi") {
        selectEl = ui.select(opts.selectAriaLabel || sdkT("backup.select_aria"), function (val) {
          if (typeof opts.onSelect === "function") opts.onSelect(val);
        });
        row.controlsEl.appendChild(selectEl);
      } else {
        slotEl = document.createElement("div");
        slotEl.className = "vp-slot-box";
        slotEl.textContent = opts.emptyText || sdkT("backup.empty_single");
        row.controlsEl.appendChild(slotEl);
      }

      var createBtn = ui.button(opts.createLabel || sdkT("backup.create"), "primary", opts.onCreate);
      var restoreBtn = ui.button(opts.restoreLabel || sdkT("backup.restore"), "warning", opts.onRestore);
      var deleteBtn = ui.button(opts.deleteLabel || sdkT("backup.delete"), "error", opts.onDelete);

      row.controlsEl.appendChild(createBtn);
      row.controlsEl.appendChild(restoreBtn);
      row.controlsEl.appendChild(deleteBtn);

      return {
        el: row.el,
        titleEl: row.titleEl,
        descEl: row.descEl,
        selectEl: selectEl,
        slotEl: slotEl,
        createBtn: createBtn,
        restoreBtn: restoreBtn,
        deleteBtn: deleteBtn,
        setItems: function (items, selectedValue, emptyLabel, placeholderLabel) {
          if (!selectEl) return;
          while (selectEl.firstChild) selectEl.removeChild(selectEl.firstChild);
          var emptyOpt = document.createElement("option");
          emptyOpt.value = "";
          emptyOpt.textContent = !items || items.length === 0
            ? (emptyLabel || sdkT("backup.empty_list"))
            : (placeholderLabel || sdkT("backup.select_placeholder"));
          selectEl.appendChild(emptyOpt);
          (items || []).forEach(function (it) {
            var opt = document.createElement("option");
            opt.value = it.value;
            opt.textContent = it.label;
            selectEl.appendChild(opt);
          });
          selectEl.value = selectedValue || "";
        },
        setSingleState: function (exists, labelText) {
          if (!slotEl) return;
          slotEl.textContent = labelText || (exists ? sdkT("backup.saved") : (opts.emptyText || sdkT("backup.empty_single")));
          slotEl.classList.toggle("vp-slot-box-filled", Boolean(exists));
        },
        setDisabled: function (flags) {
          var f = flags || {};
          if (selectEl) selectEl.disabled = Boolean(f.busy);
          createBtn.disabled = Boolean(f.busy) || f.canCreate === false;
          restoreBtn.disabled = Boolean(f.busy) || f.canRestore === false;
          deleteBtn.disabled = Boolean(f.busy) || f.canDelete === false;
        }
      };
    }
  };

  function createPanelInstance(spec) {
    var card = document.createElement("div");
    card.className = "vp-card";
    card.setAttribute(PANEL_ATTR, spec.id);
    card.setAttribute("data-vp-order", String(typeof spec.order === "number" ? spec.order : 100));

    var list = document.createElement("ul");
    list.className = "vp-list";

    var subheader = document.createElement("div");
    subheader.className = "vp-subheader";

    var subText = document.createElement("div");
    subText.className = "vp-subheader-text";

    var titleEl = document.createElement("span");
    titleEl.className = "vp-primary-text";
    titleEl.textContent = spec.title || spec.id;

    var subtitleEl = document.createElement("p");
    subtitleEl.className = "vp-secondary-text";
    subtitleEl.textContent = spec.subtitle || "";

    subText.appendChild(titleEl);
    subText.appendChild(subtitleEl);

    var headerActions = document.createElement("div");
    headerActions.className = "vp-subheader-actions";

    subheader.appendChild(subText);
    subheader.appendChild(headerActions);
    list.appendChild(subheader);

    card.appendChild(list);

    /* Unified Progress Bar */
    var progressWrap = document.createElement("div");
    progressWrap.className = "vp-progress-wrap";
    var progressLabel = document.createElement("div");
    progressLabel.className = "vp-progress-label";
    var progressTrack = document.createElement("div");
    progressTrack.className = "vp-progress-track";
    var progressBar = document.createElement("div");
    progressBar.className = "vp-progress-bar";
    progressTrack.appendChild(progressBar);
    progressWrap.appendChild(progressLabel);
    progressWrap.appendChild(progressTrack);
    card.appendChild(progressWrap);

    /* Unified Status & Report Box */
    var statusEl = document.createElement("div");
    statusEl.className = "vp-status";
    card.appendChild(statusEl);

    var ctx = {
      id: spec.id,
      card: card,
      list: list,
      titleEl: titleEl,
      subtitleEl: subtitleEl,
      headerActions: headerActions,
      setSubtitle: function (text) {
        subtitleEl.textContent = text || "";
      },
      setProgress: function (percent, label) {
        progressWrap.style.display = "block";
        progressLabel.textContent = label || "";
        if (percent === null || typeof percent === "undefined") {
          progressBar.classList.add("vp-progress-indeterminate");
          progressBar.style.width = "";
        } else {
          progressBar.classList.remove("vp-progress-indeterminate");
          var clamped = Math.max(0, Math.min(100, percent));
          progressBar.style.width = clamped + "%";
        }
      },
      clearProgress: function () {
        progressWrap.style.display = "none";
        progressLabel.textContent = "";
        progressBar.classList.remove("vp-progress-indeterminate");
        progressBar.style.width = "0%";
      },
      setStatus: function (text, type, reportLines) {
        if (!text) {
          statusEl.style.display = "none";
          return;
        }
        statusEl.style.display = "block";
        statusEl.className = "vp-status vp-status-" + (type || "info");
        while (statusEl.firstChild) statusEl.removeChild(statusEl.firstChild);

        var msgNode = document.createElement("div");
        msgNode.textContent = text;
        statusEl.appendChild(msgNode);

        if (Array.isArray(reportLines) && reportLines.length > 0) {
          var ul = document.createElement("ul");
          ul.className = "vp-report";
          reportLines.forEach(function (line) {
            var li = document.createElement("li");
            li.textContent = line;
            ul.appendChild(li);
          });
          statusEl.appendChild(ul);
        }
      },
      clearStatus: function () {
        statusEl.style.display = "none";
      },
      refreshTheme: function () {
        applyThemeVars(card, "vp-card");
      }
    };

    if (typeof spec.mount === "function") {
      spec.mount(ctx);
    }

    return {
      spec: spec,
      ctx: ctx,
      mounted: false
    };
  }

  function syncPanels() {
    renderQueued = false;
    var container = findMountContainer();

    // Sort panels deterministically by (order, id)
    var sorted = panels.slice().sort(function (a, b) {
      var oa = typeof a.order === "number" ? a.order : 100;
      var ob = typeof b.order === "number" ? b.order : 100;
      if (oa !== ob) return oa - ob;
      return a.id < b.id ? -1 : a.id > b.id ? 1 : 0;
    });

    var activeCards = [];

    for (var i = 0; i < sorted.length; i++) {
      var spec = sorted[i];
      var active = matchesRoute(spec.routes);
      var inst = instances[spec.id];

      if (!active) {
        if (inst && inst.ctx.card.parentElement) {
          inst.ctx.card.parentElement.removeChild(inst.ctx.card);
        }
        if (inst) {
          inst.mounted = false;
        }
        continue;
      }

      if (!container) continue;

      if (!inst) {
        inst = createPanelInstance(spec);
        instances[spec.id] = inst;
      }

      activeCards.push(inst);
    }

    if (!container || activeCards.length === 0) return;

    // Verify whether the tail of container already matches activeCards in exact order
    var needsReorder = false;
    var tailCheck = container.lastElementChild;
    for (var t = activeCards.length - 1; t >= 0; t--) {
      if (tailCheck !== activeCards[t].ctx.card) {
        needsReorder = true;
        break;
      }
      tailCheck = tailCheck ? tailCheck.previousElementSibling : null;
    }

    if (needsReorder) {
      for (var r = 0; r < activeCards.length; r++) {
        container.appendChild(activeCards[r].ctx.card);
      }
    }

    for (var j = 0; j < activeCards.length; j++) {
      var item = activeCards[j];
      applyThemeVars(item.ctx.card, "vp-card");

      if (!item.mounted) {
        item.mounted = true;
        if (typeof item.spec.onShow === "function") {
          item.spec.onShow(item.ctx);
        }
      }
    }
  }

  function scheduleSync() {
    if (renderQueued) return;
    renderQueued = true;
    window.requestAnimationFrame(syncPanels);
  }

  function ensureInitialized() {
    if (initialized) return;
    initialized = true;

    function onRouteChange() {
      scheduleSync();
    }

    window.addEventListener("hashchange", onRouteChange);
    window.addEventListener("popstate", onRouteChange);

    if (window.history) {
      ["pushState", "replaceState"].forEach(function (method) {
        var orig = window.history[method];
        if (typeof orig === "function") {
          window.history[method] = function () {
            var res = orig.apply(this, arguments);
            onRouteChange();
            return res;
          };
        }
      });
    }

    var startObserver = function () {
      var target = document.getElementById("root") || document.body;
      if (!target || typeof MutationObserver === "undefined") return;
      var observer = new MutationObserver(function () {
        scheduleSync();
      });
      observer.observe(target, { childList: true, subtree: true });
      scheduleSync();
    };

    if (document.readyState === "loading") {
      document.addEventListener("DOMContentLoaded", startObserver);
    } else {
      startObserver();
    }
  }

  function registerPanel(spec) {
    if (!spec || !spec.id || !Array.isArray(spec.routes)) {
      throw new Error("ValetudoPluginsSDK.registerPanel requires { id, routes }");
    }
    for (var i = 0; i < panels.length; i++) {
      if (panels[i].id === spec.id) {
        panels[i] = spec;
        ensureInitialized();
        scheduleSync();
        return;
      }
    }
    panels.push(spec);
    ensureInitialized();
    scheduleSync();
  }

  window.ValetudoPluginsSDK = {
    version: "1.1.0",
    registerPanel: registerPanel,
    apiFetch: apiFetch,
    confirm: confirmModal,
    notify: notify,
    pollUntilOnline: pollUntilOnline,
    formatBytes: formatBytes,
    i18n: i18n,
    ui: ui
  };
})();
