// The spec animator. An animator (createRepl) drives one exploration
// session through a transport, an object whose send(request) answers a
// proto.Response as a Promise; the engine compiled to WebAssembly is one
// (transport.ts), a server would be another.
(function (ns: CsdfRepl) {
  "use strict";

  const MESSAGES = globalThis.CSDFREPL_MESSAGES;
  const { translate } = ns;
  // createRepl makes an animator of the diagram config describes in root,
  // which holds its parts (data-part), shown in language. Its start
  // takes connect, which answers the transport it talks to the engine
  // through.
  function createRepl({ root, config, language }: { root: HTMLElement; config: PageConfig; language: string }): Repl {
    const highlights: Highlights = config.highlights || { states: {}, links: {} };

    const families: Record<string, FamilyHighlights> = highlights.families || {};

    // localLinks says which move each link of a local diagram draws, by the
    // link's element ID.
    const localLinks: Record<string, { map: string; edge: number }> = {};
    for (const [map, f] of Object.entries(families)) {
      for (const [edge, id] of Object.entries(f.edges || {})) localLinks[id] = { map, edge: Number(edge) };
    }

    // part is the element of the animator that plays the part name.
    function part(name: string): HTMLElement {
      return root.querySelector<HTMLElement>('[data-part="' + name + '"]')!;
    }

    function t(id: string, args?: Args): string {
      return translate(language, id, args);
    }

    function errorText(resp: EngineFailed): string {
      if (resp.code && MESSAGES.en["error." + resp.code]) return t("error." + resp.code, resp.args || {});
      return t("error.generic", { message: resp.error || "" });
    }

    // ---- State ----

    const session = ns.createSession({
      describe: errorText,
      changed: () => { render(); emit("changed", change()); },
      refreshing: () => { app.valueForm = null; },
      moving: () => { app.edgeFilter = null; app.hovered = null; },
      admitted: (tr, admits) => { redrawChoice(tr); if (admits === "none") ctx.refused(tr); },
    });

    const sess = session.state;

    const { refresh, askFirst, admitsOf, admitsNone, choose, enterValues, cancelChoice, finish, jump, goBack, goToStart, canGoToStart, canGoBack, chainOf, originOf, pathReport } = session;

    // app is what the animator shows apart from the session.
    const app: AppState = {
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
      // ui is what setUI was told: the names of the parts hidden and of
      // those disabled.
      ui: { hide: new Set(), disable: new Set() },
      // diagramView is the view of the diagram pane shown (views.ts).
      diagramView: "diagram",
      // emphasis is what emphasize was told, as resolveTargets answers it.
      emphasis: ns.resolveTargets(config.index, {}),
    };

    // takesNoValues says whether the view v asks the values of a state that
    // holds none: it has one valuation, which needs no checker to suggest.
    const takesNoValues = (v: View | null) => !!v && v.mode === "values" && (v.pending!.group.vars || []).length === 0 && (v.pending!.families || []).length === 0;

    // chooseByHand chooses tr as a click does: in the choose tab, a state
    // that holds no values is gone into at once.
    async function chooseByHand(tr: Transition): Promise<void> {
      await choose(tr);
      if (app.tab !== "details" && takesNoValues(sess.view)) await enterValues([]);
    }

    // ctx is what the parts of the animator reach one another through.
    const ctx = {
      config, app, sess, session, families, highlights, localLinks, part, t, errorText, render, save, savedName,
      language: () => language,
      refresh, askFirst, admitsOf, admitsNone, choose, enterValues, cancelChoice, finish, jump, goBack, goToStart, canGoToStart, canGoBack, chainOf, originOf, pathReport,
      takesNoValues, chooseByHand,
    } as Ctx;
    for (const make of [ns.createDom, ns.createValues, ns.createClauses, ns.createEditors, ns.createControls, ns.createHistory, ns.createDrawing, ns.createViews]) {
      Object.assign(ctx, make(ctx));
    }
    const centreOnStep: Ctx["centreOnStep"] = (...args) => ctx.centreOnStep(...args);
    const el: Ctx["el"] = (...args) => ctx.el(...args);
    const renderControls: Ctx["renderControls"] = (...args) => ctx.renderControls(...args);
    const redrawChoice: Ctx["redrawChoice"] = (...args) => ctx.redrawChoice(...args);
    const renderDiagram: Ctx["renderDiagram"] = (...args) => ctx.renderDiagram(...args);
    const renderHistory: Ctx["renderHistory"] = (...args) => ctx.renderHistory(...args);
    const renderLegend: Ctx["renderLegend"] = (...args) => ctx.renderLegend(...args);
    const setupDiagram: Ctx["setupDiagram"] = (...args) => ctx.setupDiagram(...args);
    const showCurrent: Ctx["showCurrent"] = (...args) => ctx.showCurrent(...args);

    function savedName(): string {
      const base = (config.path || "diagram").split(/[\\/]/).pop()!.replace(/\.[^.]*$/, "");
      return base + ".path.json";
    }

    function save(): void {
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

    // button is the part name, a button.
    const button = (name: string) => part(name) as HTMLButtonElement;

    function render(): void {
      for (const node of root.querySelectorAll<HTMLElement>("[data-msg]")) node.textContent = t(node.dataset.msg!);
      for (const node of root.querySelectorAll<HTMLElement>("[data-msg-label]")) {
        node.setAttribute("aria-label", t(node.dataset.msgLabel!));
        node.title = t(node.dataset.msgLabel!);
      }
      renderLegend();
      button("back").disabled = !canGoBack() || app.ui.disable.has("back");
      button("to-start").disabled = !canGoToStart() || app.ui.disable.has("toStart");
      button("save").disabled = sess.current < 0 || app.ui.disable.has("save");
      part("save").title = t("history.saveHint", { file: savedName(), diagram: (config.path || "").split(/[\\/]/).pop() });
      part("zoom-reset").title = t("diagram.zoomReset");
      renderHistory();
      renderControls();
      if (app.refillBlockChooser) app.refillBlockChooser();
      renderDiagram();
      ctx.renderViews();
      applyUI();
      centreOnStep();
    }

    // UI_PARTS are the parts setUI hides and disables, by their names, each
    // the elements it is; tabs and diagram, the tabs of the controls and
    // choosing by clicking the drawing, are drawn as the animator renders.
    const UI_PARTS: Record<string, string[]> = {
      history: ["history-pane"], back: ["back"], toStart: ["to-start"], save: ["save"],
      zoom: ["zoom-tools", "zoom-out", "zoom-reset", "zoom-in"], showCurrent: ["show-current"], blocks: ["view-block"],
      legend: ["legend"], controls: ["controls"], tabs: [], diagram: ["diagram-pane"], views: ["views"],
    };

    // setUI hides the parts named in hide and disables those in disable,
    // and shows and enables again every other part: the names are the keys
    // of UI_PARTS.
    function setUI({ hide = [], disable = [] }: { hide?: string[]; disable?: string[] } = {}): void {
      for (const [verb, names] of [["hide", hide], ["disable", disable]] as [string, string[]][]) {
        for (const name of names) {
          if (!Object.prototype.hasOwnProperty.call(UI_PARTS, name)) {
            throw new Error("no part " + JSON.stringify(name) + " to " + verb + ": " + Object.keys(UI_PARTS).join(", "));
          }
        }
      }
      app.ui = { hide: new Set(hide), disable: new Set(disable) };
      render();
    }

    // DRAWING_ONLY are the parts of UI_PARTS shown only with the drawing.
    const DRAWING_ONLY = ["zoom", "showCurrent", "blocks", "legend"];

    // applyUI shows the parts as setUI was told: hidden or not, and those
    // whose being enabled the session does not decide, enabled or not. The
    // tools of the drawing are hidden while another view is shown.
    function applyUI(): void {
      for (const [name, parts] of Object.entries(UI_PARTS)) {
        const hidden = app.ui.hide.has(name) || (DRAWING_ONLY.includes(name) && app.diagramView !== "diagram");
        for (const id of parts) part(id).hidden = hidden;
      }
      if (Object.keys(families).length === 0) part("view-block").hidden = true;
      for (const name of ["zoom", "showCurrent", "blocks"]) {
        for (const id of UI_PARTS[name]) button(id).disabled = app.ui.disable.has(name);
      }
      part("controls").toggleAttribute("inert", app.ui.disable.has("controls"));
    }

    function showWarnings(warnings: string[] | undefined): void {
      if (!warnings || warnings.length === 0) return;
      const box = part("warnings");
      box.appendChild(el("details", null, [
        el("summary", { text: t("app.warnings") }),
        el("pre", { text: warnings.join("\n") }),
      ]));
    }

    // reveal takes the loading cover off the drawing once what the first
    // render scrolled to has been painted; it is safe to call twice.
    function reveal(): void {
      const cover = part("diagram-loading");
      if (!cover) return;
      requestAnimationFrame(() => requestAnimationFrame(() => cover.remove()));
    }

    // The cover comes off at the latest after this long, whatever happens.
    const REVEAL_TIMEOUT_MS = 60000;

    function fail(message: string | undefined): void {
      reveal();
      part("controls").replaceChildren(el("p", { class: "error", role: "alert", text: t("app.failed", { message }) }));
    }

    // listeners are the functions on(event) was given, by the event.
    const listeners = new Map<string, ((value: unknown) => void)[]>();

    // on calls listener with what happened each time event happens:
    // "changed", after every change of the session, with change().
    function on(event: string, listener: (value: unknown) => void): void {
      if (!listeners.has(event)) listeners.set(event, []);
      listeners.get(event)!.push(listener);
    }

    function emit(event: string, value: unknown): void {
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
    let started!: { resolve: () => void; reject: (reason: unknown) => void };
    const ready = new Promise<void>((resolve, reject) => { started = { resolve, reject }; });
    ready.catch(() => { /* the animator says so itself */ });

    // ---- What the page around the animator does with it ----

    // done is what a step of the API answers: it rejects with the error
    // the step left, else resolves.
    function done(): void {
      if (sess.error) throw new Error(sess.error);
    }

    // enter enters values, the value of each variable the values asked
    // for, in order, as JSON values.
    async function enter(values: unknown[]): Promise<void> {
      await ready;
      await enterValues(values.map((v) => JSON.stringify(v)));
      done();
    }

    // choose chooses the transition out of the current state of the event
    // named, by its channel or as the diagram writes it (insert or
    // insert?coin).
    // A transition is told by its event and, given dst, where it goes;
    // given src, the animator must be there.
    async function chooseEvent(which: { event: string; src?: string; dst?: string }): Promise<void> {
      await ready;
      const v = sess.view!;
      if (v.mode === "values") throw new Error("the animator awaits the values of " + v.pending!.group.state_id + ": enter them first");
      const here = v.state!.state_id;
      if (which.src !== undefined && which.src !== here) throw new Error("the animator is in " + here + ", not " + which.src);
      const all = v.transitions || [];
      const found = all.filter((tr) => (tr.event === which.event || tr.channel === which.event) && (which.dst === undefined || tr.dst === which.dst));
      if (found.length === 0) {
        throw new Error("no transition of the event " + JSON.stringify(which.event) + " leads out of " + here + ": " + all.map((tr) => tr.event).join(", "));
      }
      if (found.length > 1) {
        throw new Error("more than one transition of the event " + JSON.stringify(which.event) + " leads out of " + here + ": give dst, one of " + found.map((tr) => tr.dst).join(", "));
      }
      await session.choose(found[0]);
      done();
    }

    // back and toStart go back as the buttons of the history pane do.
    async function back(): Promise<void> {
      await ready;
      await goBack();
      done();
    }

    async function toStart(): Promise<void> {
      await ready;
      await goToStart();
      done();
    }

    // reset starts the session again, with no path.
    async function reset(): Promise<void> {
      await ready;
      await session.reset();
      done();
    }

    // emphasize marks on the drawing what refs name (resolveTargets), in
    // place of what it marked before, until told otherwise.
    function emphasize(refs: TargetRefs): void {
      app.emphasis = ns.resolveTargets(config.index, refs);
      render();
    }

    // focus brings what refs name (resolveTargets) into the middle of the
    // drawing.
    function focus(refs: TargetRefs): void {
      const targets = ns.resolveTargets(config.index, refs);
      if (app.diagramView === "diagram") ctx.focusOn(targets); else ctx.focusLines(targets);
    }

    // setView shows the view name of the diagram pane: diagram, source or
    // table.
    function setView(name: string): void {
      ctx.setView(name);
      render();
    }

    async function start(connect: (tell: Tell) => Promise<Transport>): Promise<void> {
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
        // A page whose checker did not load names none, and takes typed
        // values: the engine refuses a session naming a checker the page
        // has not loaded.
        const opened = sess.suggesting ? config : { ...config, python: undefined, go: undefined };
        const created = await session.open(transport, opened);
        if (!created.ok) { fail(created.error); started.reject(new Error(created.error)); return; }
        showWarnings(created.warnings);
        await refresh();
        reveal();
        started.resolve();
      } catch (e) {
        fail(String((e as { message?: unknown } | null)?.message || e));
        started.reject(e);
      }
    }

    return { app, session, render, start, ready, on, view: () => sess.view, enter, choose: chooseEvent, back, toStart, reset, setUI, emphasize, focus, setView };
  }

  ns.createRepl = createRepl;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
