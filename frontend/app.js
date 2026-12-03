/* Plumier — interface graphique. */
(function () {
  "use strict";
  const C = window.Casse, el = C.el, t = C.t;

  function renderCheck(sec) {
    const out = el("div");
    const scan = el("input", { type: "checkbox" });
    const go = async () => {
      let r;
      try { r = await C.busy(out, C.call("check", { scan: scan.checked })); } catch (_) { return; }
      C.reportView(out, r);
    };
    sec.append(el("div", { class: "cx-panel" }, el("h2", null, t("plumier.report.check")),
      el("div", { class: "cx-row" }, el("label", { class: "cx-lbl" }, scan, " ", t("plumier.ui.scan")),
        el("button", { class: "cx-btn pri", onclick: go }, t("app.run")))), out);
    go();
  }

  function build() {
    C.tabs(document.getElementById("tabs"), document.getElementById("main"), [
      { id: "check", label: t("plumier.report.check"), render: renderCheck },
    ]);
  }
  C.init({ letter: "P", onLang: build }).then(build).catch((e) => document.body.append(C.errorBox(e)));
})();
