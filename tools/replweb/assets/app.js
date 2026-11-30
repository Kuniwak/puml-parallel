// The spec animator. An animator (createRepl) drives one exploration
// session through a transport, an object whose send(request) answers a
// proto.Response as a Promise; the engine compiled to WebAssembly is one
// (transport.js), a server would be another.
(function (ns) {
  "use strict";

  const MESSAGES = globalThis.CSDFREPL_MESSAGES;
  const { translate } = ns;
  // createRepl makes an animator of the diagram config describes in root,
  // which holds its parts (data-part), shown in initialLanguage. Its start
  // takes connect, which answers the transport it talks to the engine
  // through.
  function createRepl({ root, config, language: initialLanguage }) {
    const highlights = config.highlights || { states: {}, links: {} };

    const families = highlights.families || {};

    // localLinks says which move each link of a local diagram draws, by the
    // link's element ID.
    const localLinks = {};
    for (const [map, f] of Object.entries(families)) {
      for (const [edge, id] of Object.entries(f.edges || {})) localLinks[id] = { map, edge: Number(edge) };
    }

    // part is the element of the animator that plays the part name.
    function part(name) {
      return root.querySelector('[data-part="' + name + '"]');
    }

    let language = initialLanguage;

    function t(id, args) {
      return translate(language, id, args);
    }

    function errorText(resp) {
      if (resp.code && MESSAGES.en["error." + resp.code]) return t("error." + resp.code, resp.args || {});
      return t("error.generic", { message: resp.error || "" });
    }

    function setLanguage(chosen) {
      language = chosen;
      render();
    }

    // ---- State ----

    const session = ns.createSession({
      describe: errorText,
      changed: () => { render(); emit("changed", change()); },
      refreshing: () => { app.valueForm = null; },
      moving: () => { app.edgeFilter = null; app.hovered = null; },
      admitted: () => { renderControls(); renderDiagram(); },
    });

    const sess = session.state;

    const { refresh, admitsNone, choose, enterValues, cancelChoice, finish, jump, goBack, goToStart, canGoToStart, canGoBack, chainOf, originOf, pathReport } = session;

    // app is what the animator shows apart from the session.
    const app = {
      scale: 1,
      // What narrows the list of transitions: the words in the filter box,
      // and a local edge clicked in the drawing, {map, edge}.
      filterText: "",
      edgeFilter: null,
      // openGroups are the keys of the groups of the list the user opened or
      // closed, by whether they are open.
      openGroups: new Map(),
      // expanded are the local states, "map/state", whose instances are all
      // shown.
      expanded: new Set(),
      // colours are the colours of the instances' pieces, by map and ID.
      colours: new Map(),
      // hovered is the transition whose button the pointer is over.
      hovered: null,
      tab: ns.chooseTab(),
    };

    // ctx is what the parts of the animator reach one another through.
    const ctx = {
      config, app, sess, session, families, highlights, localLinks, part, t, errorText, render, save, savedName,
      language: () => language,
      refresh, admitsNone, choose, enterValues, cancelChoice, finish, jump, goBack, goToStart, canGoToStart, canGoBack, chainOf, originOf, pathReport,
    };
    for (const make of [ns.createDom, ns.createValues, ns.createClauses, ns.createEditors, ns.createControls, ns.createHistory, ns.createDrawing]) {
      Object.assign(ctx, make(ctx));
    }
    const centreOnStep = (...args) => ctx.centreOnStep(...args);
    const el = (...args) => ctx.el(...args);
    const renderControls = (...args) => ctx.renderControls(...args);
    const renderDiagram = (...args) => ctx.renderDiagram(...args);
    const renderHistory = (...args) => ctx.renderHistory(...args);
    const renderLegend = (...args) => ctx.renderLegend(...args);
    const setupDiagram = (...args) => ctx.setupDiagram(...args);
    const showCurrent = (...args) => ctx.showCurrent(...args);

    function savedName() {
      const base = (config.path || "diagram").split(/[\\/]/).pop().replace(/\.[^.]*$/, "");
      return base + ".path.json";
    }

    function save() {
      if (sess.current < 0) return;
      const blob = new Blob([pathReport()], { type: "application/json" });
      const a = document.createElement("a");
      a.href = URL.createObjectURL(blob);
      a.download = savedName();
      document.body.appendChild(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(a.href), 1000);
    }

    function render() {
      for (const node of root.querySelectorAll("[data-msg]")) node.textContent = t(node.dataset.msg);
      renderLegend();
      part("back").disabled = !canGoBack();
      part("to-start").disabled = !canGoToStart();
      part("save").disabled = sess.current < 0;
      part("save").title = t("history.saveHint", { file: savedName(), diagram: (config.path || "").split(/[\\/]/).pop() });
      renderHistory();
      renderControls();
      if (app.refillBlockChooser) app.refillBlockChooser();
      renderDiagram();
      centreOnStep();
    }

    function showWarnings(warnings) {
      if (!warnings || warnings.length === 0) return;
      const box = part("warnings");
      box.appendChild(el("details", null, [
        el("summary", { text: t("app.warnings") }),
        el("pre", { text: warnings.join("\n") }),
      ]));
    }

    // reveal takes the loading cover off the drawing once what the first
    // render scrolled to has been painted; it is safe to call twice.
    function reveal() {
      const cover = part("diagram-loading");
      if (!cover) return;
      requestAnimationFrame(() => requestAnimationFrame(() => cover.remove()));
    }

    // The cover comes off at the latest after this long, whatever happens.
    const REVEAL_TIMEOUT_MS = 60000;

    function fail(message) {
      reveal();
      part("controls").replaceChildren(el("p", { class: "error", role: "alert", text: t("app.failed", { message }) }));
    }

    // listeners are the functions on(event) was given, by the event.
    const listeners = new Map();

    // on calls listener with what happened each time event happens:
    // "changed", after every change of the session, with change().
    function on(event, listener) {
      if (!listeners.has(event)) listeners.set(event, []);
      listeners.get(event).push(listener);
    }

    function emit(event, value) {
      for (const listener of listeners.get(event) || []) listener(value);
    }

    // change is what the session is now: the engine's view, the visible
    // events of the path to the current entry, and the error of the last
    // step, or null.
    function change() {
      const entry = sess.history[sess.current];
      return { view: sess.view, trace: entry ? entry.trace : [], error: sess.error };
    }

    // ready settles once the session has started: it resolves, or rejects
    // saying why the animator could not start.
    let started;
    const ready = new Promise((resolve, reject) => { started = { resolve, reject }; });
    ready.catch(() => { /* the animator says so itself */ });

    async function start(connect) {
      render();
      part("controls").replaceChildren(el("p", { class: "hint", text: t("app.loading") }));
      part("back").addEventListener("click", goBack);
      part("to-start").addEventListener("click", goToStart);
      part("save").addEventListener("click", save);
      part("show-current").addEventListener("click", showCurrent);
      setupDiagram();
      setTimeout(reveal, REVEAL_TIMEOUT_MS);
      try {
        const transport = await connect({
          hint: (id) => part("controls").replaceChildren(el("p", { class: "hint", text: t(id) })),
          notice: (id, args) => part("warnings").appendChild(el("p", { class: "notice", role: "status", text: t(id, args) })),
          suggesting: (ms) => { sess.suggesting = true; app.pythonLoadMs = ms; },
        });
        const created = await session.open(transport, config);
        if (!created.ok) { fail(created.error); started.reject(new Error(created.error)); return; }
        showWarnings(created.warnings);
        await refresh();
        reveal();
        started.resolve();
      } catch (e) {
        fail(String(e && e.message ? e.message : e));
        started.reject(e);
      }
    }

    return { app, session, render, start, setLanguage, ready, on, view: () => sess.view };
  }

  ns.createRepl = createRepl;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || {});
