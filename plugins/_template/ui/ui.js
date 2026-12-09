(function () {
  "use strict";

  var SDK = window.ValetudoPluginsSDK;
  if (!SDK) return;

  var API = "/plugins/template-plugin/api";
  var ICON_DEFAULT = "M12 2a10 10 0 1 0 10 10A10 10 0 0 0 12 2m1 15h-2v-6h2zm0-8h-2V7h2z";

  var state = { busy: false };

  SDK.registerPanel({
    id: "template-plugin",
    routes: ["#/options/valetudo"],
    order: 100,
    title: "Template Plugin",
    subtitle: "Opis działania pluginu",

    mount: function (ctx) {
      var actionBtn = SDK.ui.button("Wykonaj", "primary", handleAction);
      var row = SDK.ui.row({
        icon: ICON_DEFAULT,
        title: "Przykładowa akcja",
        description: "Opis przykładowej akcji pluginu",
        actionEl: actionBtn
      });
      ctx.list.appendChild(row.el);

      function handleAction() {
        if (state.busy) return;
        SDK.confirm("Potwierdzenie", "Czy na pewno chcesz wykonać tę akcję?").then(function (ok) {
          if (!ok) return;
          state.busy = true;
          actionBtn.disabled = true;
          ctx.setProgress(null, "Wykonywanie akcji...");

          SDK.apiFetch(API + "/action", { method: "POST" })
            .then(function (data) {
              var msg = data.message || "Gotowe";
              ctx.setStatus(msg, "success");
              SDK.notify(msg, "success");
            })
            .catch(function (err) {
              ctx.setStatus("Błąd: " + err.message, "error");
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
            ctx.setSubtitle("Stan odkurzacza: " + (data.robot_status || "?"));
          })
          .catch(function () {});
      };
    },

    onShow: function (ctx) {
      if (typeof ctx._load === "function") ctx._load();
    }
  });
})();
