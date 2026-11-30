// The spec animator. An animator (createRepl) drives one exploration
// session through a transport, an object whose send(request) answers a
// proto.Response as a Promise; the engine compiled to WebAssembly is one, a
// server would be another. The page of csdfreplweb is one animator.
(function () {
  "use strict";

  const MESSAGES = window.CSDFREPL_MESSAGES;
  // A list longer than this starts with its groups closed.
  const OPEN_LIMIT = 20;
  // A local state with more instances than this shows the first of them
  // and the number of the others, until clicked.
  const PIECE_LIMIT = 6;
  // The colours of the pieces of the instances, each with the colour of
  // its text; none is the colour of the whole's piece.
  const PALETTE = [
    { fill: "#e69f00", text: "#000000" }, { fill: "#56b4e9", text: "#000000" },
    { fill: "#009e73", text: "#ffffff" }, { fill: "#f0e442", text: "#000000" },
    { fill: "#cc79a7", text: "#000000" }, { fill: "#d55e00", text: "#ffffff" },
    { fill: "#7f3c8d", text: "#ffffff" }, { fill: "#8c6d31", text: "#ffffff" },
  ];
  const WHOLE_COLOUR = { fill: "#0b57d0", text: "#ffffff" };
  const MORE_COLOUR = { fill: "#ffffff", text: "#333333" };

  // ---- Words ----

  function chooseLanguage() {
    // A link names the language as ?lang=ja; the tester's choice saved on
    // the page comes next.
    const asked = new URLSearchParams(window.location.search).get("lang");
    if (asked && MESSAGES[asked]) return asked;
    try {
      const saved = window.localStorage.getItem("csdfrepl.language");
      if (saved && MESSAGES[saved]) return saved;
    } catch (e) { /* storage may be blocked */ }
    const wanted = navigator.languages || [navigator.language || "en"];
    for (const tag of wanted) {
      const base = String(tag).toLowerCase().split("-")[0];
      if (MESSAGES[base]) return base;
    }
    return "en";
  }
  // translate is the message id in language, its {name} slots filled by
  // args.
  function translate(language, id, args) {
    const text = (MESSAGES[language] && MESSAGES[language][id]) || MESSAGES.en[id] || id;
    return text.replace(/\{(\w+)\}/g, (whole, name) =>
      args && Object.prototype.hasOwnProperty.call(args, name) ? String(args[name]) : whole);
  }


  // ---- Transports ----

  async function wasmTransport() {
    const encoded = document.getElementById("csdfrepl-engine").textContent.trim();
    const bytes = Uint8Array.from(atob(encoded), (c) => c.charCodeAt(0));
    const stream = new Blob([bytes]).stream().pipeThrough(new DecompressionStream("gzip"));
    const wasm = await new Response(stream).arrayBuffer();
    const go = new window.Go();
    const { instance } = await WebAssembly.instantiate(wasm, go.importObject);
    go.run(instance);
    const engine = window.csdfreplEngine;
    return { send: async (request) => JSON.parse(engine.handle(JSON.stringify(request))) };
  }

  const transports = { wasm: wasmTransport };

  // ---- Python ----

  // loadPython loads Pyodide from python.url, keeps python.files in it and
  // sets globalThis.csdfreplPython, the host the engine asks csdfbmc next
  // through (pyhost.Global).
  async function loadPython(python) {
    await new Promise((resolve, reject) => {
      const script = document.createElement("script");
      script.src = python.url + "pyodide.js";
      script.onload = resolve;
      script.onerror = () => reject(new Error("cannot load " + script.src));
      document.head.appendChild(script);
    });
    const py = await window.loadPyodide({ indexURL: python.url });
    const writeFile = (path, text) => {
      const dir = path.slice(0, path.lastIndexOf("/"));
      if (dir) py.FS.mkdirTree(dir);
      py.FS.writeFile(path, text);
    };
    for (const [path, text] of Object.entries(python.files)) writeFile(path, text);
    py.FS.mkdirTree(python.work);
    py.FS.chdir(python.work);
    const sys = py.pyimport("sys");
    sys.path.insert(0, python.lib);
    sys.path.insert(0, python.work);
    const inprocess = py.pyimport("csdfbmc.inprocess");
    const sessions = inprocess.Sessions(py.pyimport("csdfbmc.next").explorer_of);
    const run = (args) => inprocess.run(args, sessions);
    window.csdfreplPython = {
      checker: JSON.stringify(python.checker),
      writeFile,
      remove: (path) => py.FS.unlink(path),
      run: (args) => {
        const result = run(py.toPy(args));
        const [code, stdout, stderr] = result.toJs();
        result.destroy();
        return JSON.stringify({ code, stdout, stderr });
      },
    };
  }

  let helpCount = 0;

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

    // The tabs of the controls: choose takes everything by a click, details
    // shows the clauses and takes every value typed.
    const TABS = ["choose", "details"];

    // chooseTab is the tab last chosen, else choose when a checker suggests
    // values to click, else details, where the values are typed.
    function chooseTab() {
      try {
        const saved = window.localStorage.getItem("csdfrepl.tab");
        if (TABS.includes(saved)) return saved;
      } catch (e) { /* storage may be blocked */ }
      return "choose";
    }

    const app = {
      transport: null,
      session: "",
      view: null,
      history: [],
      // entries[i] says how the engine's history entry i came about, and the
      // path that leads to it: {kind, event, line, parent, path}.
      entries: [],
      current: -1,
      // choice is the transition chosen whose values are awaited.
      choice: null,
      error: null,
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
      // suggesting says the page's Python is ready to suggest values.
      suggesting: false,
      // admits says, by the state and the index of a transition out of it
      // (admitsKey), whether the checker admits any values after it: "none"
      // or "some"; a transition not asked yet, or whose asking failed, is
      // not there.
      admits: new Map(),
      tab: chooseTab(),
      // familyLabels are the labels of the local states of each family, by
      // map, as the views give them.
      familyLabels: new Map(),
    };

    function setTab(tab) {
      app.tab = tab;
      try { window.localStorage.setItem("csdfrepl.tab", tab); } catch (e) { /* storage may be blocked */ }
      renderControls();
    }

    async function send(request) {
      request.session = app.session;
      return app.transport.send(request);
    }

    async function refresh() {
      app.valueForm = null;
      const read = await send({ command: "read" });
      if (!read.ok) { app.error = errorText(read); render(); return; }
      app.view = read.data;
      for (const fv of read.data.families || []) app.familyLabels.set(fv.map, fv.labels || {});
      const history = await send({ command: "history" });
      app.history = history.ok ? history.data.history || [] : [];
      render();
      checkAdmits();
    }

    function admitsKey(state, index) {
      return JSON.stringify(state) + "#" + index;
    }

    // checkAdmits asks the checker, one transition at a time and after the
    // choices are shown, whether any values satisfy each transition out of
    // the current state, and shows again those it says none do.
    async function checkAdmits() {
      const v = app.view;
      if (!app.suggesting || !v || v.mode !== "command") return;
      for (const tr of v.transitions || []) {
        const key = admitsKey(v.state, tr.index);
        if (app.admits.has(key)) continue;
        await new Promise((resolve) => setTimeout(resolve, 0));
        if (app.view !== v) return;
        const resp = await send({ command: "suggest", index: tr.index });
        if (app.view !== v) return;
        if (!resp.ok || !resp.data || !Array.isArray(resp.data.suggestions)) continue;
        const admits = resp.data.suggestions.length > 0 ? "some" : "none";
        app.admits.set(key, admits);
        if (admits === "none") { renderControls(); renderDiagram(); }
      }
    }

    // admitsNone says whether the checker said no values satisfy tr from the
    // current state.
    function admitsNone(tr) {
      return app.admits.get(admitsKey(app.view.state, tr.index)) === "none";
    }

    // determinedValue is the value the post determines of name, undefined
    // when it determines none.
    function determinedValue(pending, name) {
      const d = (pending.determined || []).find((v) => v.name === name);
      return d ? d.value : undefined;
    }

    async function choose(transition) {
      app.error = null;
      const resp = await send({ command: "select", index: transition.index });
      if (!resp.ok) { app.error = errorText(resp); render(); return; }
      app.choice = { transition, src: app.view.state.state_id };
      app.edgeFilter = null;
      app.hovered = null;
      await refresh();
    }

    // enterValues enters the values texts, which the event's fields took
    // the values params of, when known.
    async function enterValues(texts, params) {
      const values = "[" + texts.join(", ") + "]";
      const resp = await send({ command: "statevar", values });
      if (!resp.ok) { app.error = errorText(resp); render(); return; }
      app.error = null;
      const c = app.choice;
      if (!c) {
        app.entries.push({ kind: "initial", parent: null, path: { initial: values, steps: [] } });
      } else {
        const parent = app.entries[app.current];
        const step = { event: c.transition.event, src: c.src, dst: c.transition.dst, line: c.transition.line || 0, values };
        app.entries.push({
          kind: "step", event: c.transition.event, channel: c.transition.channel, fields: c.transition.fields || [], params: params || null, line: c.transition.line || 0, moves: c.transition.moves || [], parent: app.current,
          path: { initial: parent.path.initial, steps: parent.path.steps.concat([step]) },
        });
      }
      app.current = app.entries.length - 1;
      app.choice = null;
      await refresh();
    }

    async function cancelChoice() {
      app.error = null;
      const resp = await send({ command: "back" });
      if (!resp.ok) { app.error = errorText(resp); render(); return; }
      app.choice = null;
      await refresh();
    }

    async function finish(end) {
      app.error = null;
      const resp = await send({ command: "end", index: end.index });
      if (!resp.ok) { app.error = errorText(resp); render(); return; }
      await refresh();
    }

    async function jump(index) {
      app.error = null;
      if (app.view && app.view.mode === "values") {
        const back = await send({ command: "back" });
        if (!back.ok) { app.error = errorText(back); render(); return; }
        app.choice = null;
      }
      app.edgeFilter = null;
      app.hovered = null;
      const resp = await send({ command: "jump", index });
      if (!resp.ok) { app.error = errorText(resp); render(); return; }
      const from = app.entries[index];
      app.entries.push({ kind: "jump", from: index, parent: from.parent, path: from.path });
      app.current = app.entries.length - 1;
      await refresh();
    }

    async function goBack() {
      const mode = app.view && app.view.mode;
      if (mode === "values" || mode === "ended") { await cancelChoice(); return; }
      const entry = app.entries[app.current];
      if (entry && entry.parent !== null && entry.parent !== undefined) await jump(entry.parent);
    }

    // goToStart goes back to the first entry of the path to the current one,
    // as clicking it in the history pane does.
    async function goToStart() {
      if (canGoToStart()) await jump(chainOf(app.current)[0]);
    }

    function canGoToStart() {
      const v = app.view;
      if (!v || app.current < 0) return false;
      return v.mode === "values" || v.mode === "ended" || chainOf(app.current).length > 1;
    }

    function canGoBack() {
      const v = app.view;
      if (!v) return false;
      if (v.mode === "values" || v.mode === "ended") return app.history.length > 0;
      const entry = app.entries[app.current];
      return !!entry && entry.parent !== null && entry.parent !== undefined;
    }

    // ---- Saving the path ----

    function pathReport() {
      const entry = app.entries[app.current];
      const trace = app.history[app.current] ? app.history[app.current].trace : [];
      const steps = entry.path.steps.map((s) =>
        '{"event":' + JSON.stringify(s.event) + ',"src":' + JSON.stringify(s.src) + ',"dst":' + JSON.stringify(s.dst) +
        ',"line":' + s.line + ',"values":' + s.values + "}");
      return '{"paths":[{"trace":' + JSON.stringify(trace) + ',"replay":{"initial":' + entry.path.initial +
        ',"steps":[' + steps.join(",") + "]}}]}\n";
    }

    function savedName() {
      const base = (config.path || "diagram").split(/[\\/]/).pop().replace(/\.[^.]*$/, "");
      return base + ".path.json";
    }

    function save() {
      if (app.current < 0) return;
      const blob = new Blob([pathReport()], { type: "application/json" });
      const a = document.createElement("a");
      a.href = URL.createObjectURL(blob);
      a.download = savedName();
      document.body.appendChild(a);
      a.click();
      a.remove();
      setTimeout(() => URL.revokeObjectURL(a.href), 1000);
    }

    // ---- Rendering ----

    function el(tag, props, children) {
      const node = document.createElement(tag);
      if (props) {
        for (const [k, v] of Object.entries(props)) {
          if (k === "class") node.className = v;
          else if (k === "text") node.textContent = v;
          else if (k.startsWith("on")) node.addEventListener(k.slice(2), v);
          else node.setAttribute(k, v);
        }
      }
      for (const child of children || []) if (child) node.appendChild(child);
      return node;
    }

    function show(value) {
      return JSON.stringify(value);
    }

    // tNodes is the message id with its {name} slots filled by the nodes
    // (or texts) of args, as a span.
    function tNodes(id, args) {
      const text = (MESSAGES[language] && MESSAGES[language][id]) || MESSAGES.en[id] || id;
      const out = el("span");
      let at = 0;
      for (const m of text.matchAll(/\{(\w+)\}/g)) {
        if (!Object.prototype.hasOwnProperty.call(args, m[1])) continue;
        out.appendChild(document.createTextNode(text.slice(at, m.index)));
        const arg = args[m[1]];
        out.appendChild(arg instanceof Node ? arg : document.createTextNode(String(arg)));
        at = m.index + m[0].length;
      }
      out.appendChild(document.createTextNode(text.slice(at)));
      return out;
    }

    // valueView shows value as a reader sees it: a record as a table of its
    // keys and values, a list as a list (as a table of rows when its items
    // are records of the same keys), a string without quotes. Given before
    // (compare), the parts that differ from before are marked changed.
    function valueView(value, before, compare) {
      const differs = (a, b) => show(a) !== show(b);
      const mark = (node, a, b) => {
        if (compare && differs(a, b)) { node.classList.add("changed"); node.title = t("history.changed"); }
        return node;
      };
      if (isMap(value)) {
        const keys = Object.keys(value);
        if (keys.length === 0) return el("span", { class: "value-scalar", text: "{}" });
        const inner = compare && isMap(before);
        const table = el("table", { class: "value-table" });
        for (const k of keys) {
          const prev = inner ? before[k] : undefined;
          const cell = el("td", null, [valueView(value[k], prev, inner && k in before)]);
          if (inner && !(k in before)) mark(cell, value[k], undefined);
          table.appendChild(el("tr", null, [el("th", { text: k }), cell]));
        }
        return compare && !inner ? mark(table, value, before) : table;
      }
      if (Array.isArray(value)) {
        if (value.length === 0) return mark(el("span", { class: "value-scalar", text: "[]" }), value, before);
        const keys = value.every(isMap) ? Object.keys(value[0]) : null;
        const sameKeys = keys && keys.length > 0 && value.every((x) => show(Object.keys(x)) === show(keys));
        const inner = compare && Array.isArray(before);
        if (sameKeys) {
          const table = el("table", { class: "value-table value-rows" }, [el("tr", null, keys.map((k) => el("th", { text: k })))]);
          value.forEach((row, i) => {
            const prev = inner && isMap(before[i]) ? before[i] : undefined;
            table.appendChild(el("tr", null, keys.map((k) =>
              el("td", null, [valueView(row[k], prev ? prev[k] : undefined, inner && !!prev && k in prev)]))));
          });
          return compare && !inner ? mark(table, value, before) : table;
        }
        const list = el("ul", { class: "value-list" }, value.map((x, i) =>
          el("li", null, [valueView(x, inner ? before[i] : undefined, inner && i < before.length)])));
        return compare && !inner ? mark(list, value, before) : list;
      }
      const text = typeof value === "string" ? value : show(value);
      return mark(el("span", { class: "value-scalar", text }), value, before);
    }

    // variableView shows the value of the variable name: the instances of
    // a family by instancesView, or in words when there are none, anything
    // else by valueView.
    function variableView(name, value, before, compare) {
      if (isInstances(name, value)) return instancesView(name, value, isMap(before) ? before : undefined, compare);
      if (isFamily(name) && isMap(value) && Object.keys(value).length === 0) {
        const none = el("span", { class: "hint", text: t("instances.none") });
        if (compare && show(before) !== show(value)) { none.classList.add("changed"); none.title = t("history.changed"); }
        return none;
      }
      return valueView(value, before, compare);
    }

    function isFamily(name) {
      return app.familyLabels.has(name) || Object.prototype.hasOwnProperty.call(families, name);
    }

    // isInstance says whether value is an instance of a family as the
    // engine writes it: {"at": local state, "fields": {...}}.
    function isInstance(value) {
      return isMap(value) && Object.keys(value).length === 2 && typeof value.at === "string" && isMap(value.fields);
    }

    function isInstances(name, value) {
      return isFamily(name) && isMap(value) && Object.keys(value).length > 0 && Object.values(value).every(isInstance);
    }

    // instancesView shows the instances of the family map one by one, as
    // the history shows a state: where each is, then its fields.
    function instancesView(map, value, before, compare) {
      return el("ul", { class: "instances" }, Object.keys(value).sort().map((id) =>
        instanceItem(map, id, value[id], before ? before[id] : undefined, compare)));
    }

    // instanceItem is the instance id of map, inst, in its piece's colour:
    // the label of its local state, then its fields as the history lists
    // the values of a state. Given before (compare), what differs from
    // before is marked changed; a new instance is marked whole.
    function instanceItem(map, id, inst, before, compare) {
      const known = compare && isInstance(before);
      const dot = el("span", { class: "dot" });
      dot.style.background = pieceColour(map, id).fill;
      const at = el("span", { class: "instance-at" }, [stateChip(localStateLabel(map, inst.at))]);
      if (known && before.at !== inst.at) { at.classList.add("changed"); at.title = t("history.changed"); }
      const fields = Object.entries(inst.fields).map(([name, value]) => ({ name, value }));
      const beforeFields = known ? Object.entries(before.fields).map(([name, value]) => ({ name, value })) : null;
      const item = el("li", { class: "instance" }, [
        el("div", { class: "instance-head" }, [dot, el("span", { class: "instance-id", text: id }), at]),
        fields.length > 0 ? valuesList(fields, beforeFields) : null,
      ]);
      if (compare && !known) { item.classList.add("changed"); item.title = t("history.changed"); }
      return item;
    }

    // localStateLabel is the label of the local state id of the diagram map.
    function localStateLabel(map, id) {
      return (app.familyLabels.get(map) || {})[id] || id;
    }

    function clause(text, noneId) {
      return text === "(none)" || text === "" ? t(noneId) : text;
    }

    // ---- The clauses shown: the prose version's (-prose), else the engine's ----

    const proses = config.prose || {};
    const NONE_IDS = { guard: "clause.noGuard", post: "clause.noPost" };
    const CLAUSE_LABELS = { guard: "controls.when", post: "controls.then" };

    // shownProse is the prose version written in the page's language, else
    // the English one, else any; null when there is none.
    function shownProse() {
      const any = Object.values(proses)[0];
      return proses[language] || proses.en || any || null;
    }

    // proseOfEdge is the clauses the prose version writes of the index-th
    // edge out of the state src, or null.
    function proseOfEdge(src, index) {
      const prose = shownProse();
      return prose ? ((prose.edges || {})[src] || [])[index] || null : null;
    }

    // proseOfEnd is the guard the prose version writes of the index-th end
    // edge out of the state src, or null.
    function proseOfEnd(src, index) {
      const prose = shownProse();
      const guard = prose ? ((prose.ends || {})[src] || [])[index] : undefined;
      return guard === undefined ? null : { guard };
    }

    // proseOfPending is the clauses the prose version writes of the edge a
    // value prompt follows, or null.
    function proseOfPending(pending) {
      const prose = shownProse();
      if (!prose) return null;
      return pending.previous ? proseOfEdge(pending.previous.state_id, pending.edge) : { post: prose.init_post };
    }

    // clauseRows are the rows of the clauses keys names (guard, post) of an
    // edge: the prose version's when it writes them, else formal's, the
    // engine's.
    // The engine's post is shown as its frame: what it empties and keeps
    // apart, one row each, then the rest. Given names (namesOf), a clause is
    // shown marked (marked); without, as written.
    function clauseRows(keys, formal, written, names) {
      const shown = (text, noneId) => {
        const plain = clause(text, noneId);
        return names && plain === text ? marked(text, names) : plain;
      };
      const listed = (vars) => names ? markedNames(vars, names) : vars.join(t("list.separator"));
      return keys.flatMap((k) => {
        const frame = k === "post" && !written ? formal.post_frame : null;
        if (!frame) return [[t(CLAUSE_LABELS[k]), shown((written || formal)[k], NONE_IDS[k])]];
        const rows = [];
        if (frame.emptied) rows.push([t("clause.emptied"), listed(frame.emptied)]);
        if (frame.unchanged) rows.push([t("clause.unchanged"), listed(frame.unchanged)]);
        if (rows.length === 0 || frame.rest !== "(none)") rows.unshift([t(CLAUSE_LABELS[k]), shown(frame.rest, NONE_IDS[k])]);
        return rows;
      });
    }

    // ---- Variables in clauses, marked as the diagram's own pictures mark them ----

    // namesOf are the names a clause may mention: the state variables and
    // the fields of the event, each the event's label names after ? or !.
    function namesOf(vars, event) {
      return { vars: new Set(vars), fields: new Set(event ? event.split(/[?!]/).slice(1) : []) };
    }

    const NAME = /(\$?)([\p{L}\p{N}_]+)(')?/gu;

    // origin is where a name a clause mentions comes from, when its notation
    // tells: after the step when primed, else the event's when the event
    // carries it, else before the step when written $x; "" when it does not.
    function origin(dollar, name, primed, names) {
      if (primed) return "after";
      if (names.fields.has(name)) return "event";
      return dollar ? "before" : "";
    }

    // marked is text with the variables and event fields it mentions in the
    // variables' colour, each followed by its origin, small and grey, and
    // one conjunct to a line.
    function marked(text, names) {
      return el("span", { class: "marked" }, text.split(" ∧ ").map((part) => {
        const line = el("span", { class: "conjunct" });
        let at = 0;
        for (const m of part.matchAll(NAME)) {
          const [whole, dollar, name, primed] = m;
          if (!dollar && !names.vars.has(name) && !names.fields.has(name)) continue;
          line.appendChild(document.createTextNode(part.slice(at, m.index)));
          line.appendChild(markedName(name, origin(dollar, name, primed, names)));
          at = m.index + whole.length;
        }
        line.appendChild(document.createTextNode(part.slice(at)));
        return line;
      }));
    }

    function markedName(name, from) {
      return el("span", {}, [el("span", { class: "var", text: name }), from ? el("span", { class: "origin", text: t("origin." + from) }) : null]);
    }

    function markedNames(vars, names) {
      const out = el("span");
      vars.forEach((v, i) => {
        if (i > 0) out.appendChild(document.createTextNode(t("list.separator")));
        out.appendChild(markedName(v, ""));
      });
      return out;
    }

    // formalClauses shows, folded, the engine's clauses in place of which the
    // prose version's are shown; null when they are not.
    function formalClauses(keys, formal, written) {
      if (!written) return null;
      return el("details", { class: "formal" }, [
        el("summary", { text: t("clause.formal") }),
        clausesList(clauseRows(keys, formal, null, null)),
      ]);
    }

    // renderLegend shows what each mark on the drawing means, by a small
    // sample of the mark.
    function renderLegend() {
      const legend = part("legend");
      if (!config.highlighted) { legend.replaceChildren(el("span", { text: t("diagram.noHighlights") })); return; }
      const items = [["whole", "legend.current"]];
      if (Object.keys(families).length > 0) items.push(["piece", "legend.piece"]);
      items.push(["choosable", "legend.choosable"], ["visited", "legend.visited"], ["filtered", "legend.filtered"]);
      legend.replaceChildren(...items.map(([kind, id]) =>
        el("span", { class: "legend-item" }, [el("span", { class: "swatch swatch-" + kind }), el("span", { text: t(id) })])));
    }

    function render() {
      for (const node of root.querySelectorAll("[data-msg]")) node.textContent = t(node.dataset.msg);
      renderLegend();
      part("back").disabled = !canGoBack();
      part("to-start").disabled = !canGoToStart();
      part("save").disabled = app.current < 0;
      part("save").title = t("history.saveHint", { file: savedName(), diagram: (config.path || "").split(/[\\/]/).pop() });
      renderHistory();
      renderControls();
      if (app.refillBlockChooser) app.refillBlockChooser();
      renderDiagram();
      centreOnStep();
    }

    function valuesList(values, before) {
      if (!values || values.length === 0) return el("p", { class: "hint", text: t("history.noValues") });
      const list = el("dl", { class: "values" });
      for (const v of values) {
        const prev = before ? before.find((b) => b.name === v.name) : undefined;
        list.appendChild(el("dt", { text: v.name }));
        const dd = el("dd", null, [variableView(v.name, v.value, prev ? prev.value : undefined, !!prev)]);
        if (before && !prev) {
          dd.classList.add("changed");
          dd.title = t("history.changed");
        }
        list.appendChild(dd);
      }
      return list;
    }

    // shownBeside says whether the values of history entry i are shown
    // beside the boxes of the value form, as the values from before, and so
    // are not repeated in the history.
    function shownBeside(i) {
      const v = app.view;
      return i === app.current && app.tab === "details" && v && v.mode === "values" && !!v.pending.previous;
    }

    // chainOf is the path to the engine's history entry i, as the indices of
    // the entries along it: a jump is a clone of the entry it jumps to, so it
    // stands in that entry's place.
    function chainOf(i) {
      const entry = app.entries[i];
      if (!entry || entry.kind === "initial") return [i];
      if (entry.kind === "jump") return chainOf(entry.from).slice(0, -1).concat([i]);
      return chainOf(entry.parent).concat([i]);
    }

    // originOf is the entry, not a jump, that the entry i is a clone of.
    function originOf(i) {
      const entry = app.entries[i];
      return entry && entry.kind === "jump" ? originOf(entry.from) : i;
    }

    // renderHistory lists the path to the current entry, one step each.
    function renderHistory() {
      const list = part("history");
      list.replaceChildren();
      const awaiting = app.view && app.view.mode === "values";
      if (app.history.length === 0 && !awaiting) list.appendChild(el("li", { class: "hint", text: t("history.empty") }));
      const chain = app.current >= 0 ? chainOf(app.current) : [];
      chain.forEach((i, k) => {
        const h = app.history[i];
        if (!h) return;
        const entry = app.entries[originOf(i)] || { kind: "initial", parent: null };
        const parent = k > 0 ? app.history[chain[k - 1]] : null;
        // An event is named alone; the state it led to only when it is not
        // the one before, which under a promotion it always is.
        const moved = parent && parent.state.state_id !== h.state.state_id;
        const label = entry.kind === "step"
          ? [el("span", { class: "step-number", text: t("history.eventNumber", { n: k }) }), eventChip(entry),
            moved ? el("span", { class: "to" }, [tNodes("history.to", { state: stateChip(h.state.state_name) })]) : null]
          : [el("span", { class: "step-number", text: t("history.start") }), stateChip(h.state.state_name)];
        const head = el("div", { class: "history-head" }, [
          ...label,
          i === app.current ? el("span", { class: "here", text: t("history.current") }) : null,
        ]);
        const item = el("li", {
          class: i === app.current ? "current" : "",
          tabindex: "0",
          onclick: () => jump(i),
          onkeydown: (e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); jump(i); } },
        }, [head,
          entry.params && Object.keys(entry.params).length > 0 ? el("p", { class: "params-line" }, [paramsView(entry.params, entry)]) : null,
          shownBeside(i) ? el("p", { class: "hint", text: t("history.valuesBeside") }) : valuesList(h.state.values, parent ? parent.state.values : null)]);
        list.appendChild(item);
      });
      if (awaiting) list.appendChild(pendingEntry(app.choice, chain.length, app.view.pending));
      const current = list.querySelector("li.current");
      if (current) current.scrollIntoView({ block: "nearest" });
    }

    // pendingEntry is the entry of the history to be whose values, pending,
    // are awaited: the n-th, of the event chosen, choice, with a way back to
    // choosing another, or the start when there is none; tentative until the
    // values are chosen, and holding those the diagram fixes.
    function pendingEntry(choice, n, pending) {
      const tr = choice ? choice.transition : null;
      const head = tr
        ? [el("span", { class: "step-number", text: t("history.eventNumber", { n }) }), eventChip(tr),
          tr.dst !== choice.src ? el("span", { class: "to" }, [tNodes("history.to", { state: stateChip(tr.dst_name) })]) : null]
        : [el("span", { class: "step-number", text: t("history.start") }), stateChip(pending.group.state_name)];
      const determined = pending.determined || [];
      return el("li", { class: "pending" }, [
        el("div", { class: "history-head" }, [...head, el("span", { class: "here", text: t("history.pending") })]),
        tr ? el("button", { type: "button", id: "back-to-choose", text: t("chosen.back"), onclick: cancelChoice }) : null,
        determined.length > 0 ? el("div", { class: "determined" }, [
          el("p", { class: "hint", text: t("values.determined") }),
          valuesList(determined.map((d) => ({ name: d.name, value: d.value })), null),
        ]) : null,
      ]);
    }

    function clausesList(rows) {
      const list = el("dl", { class: "clauses" });
      for (const [label, value] of rows) {
        list.appendChild(el("dt", { text: label }));
        list.appendChild(typeof value === "string" ? el("dd", { text: value }) : el("dd", {}, [value]));
      }
      return list;
    }

    function errorBox() {
      return app.error ? el("div", { class: "error", role: "alert", text: app.error }) : document.createTextNode("");
    }

    function renderControls() {
      const pane = part("controls");
      pane.replaceChildren();
      const v = app.view;
      if (!v) return;
      // The tabs are the top of the panel they switch.
      const root = el("div", { class: "tab-panel", role: "tabpanel", "aria-labelledby": "tab-" + app.tab });
      pane.append(tabBar(), root);
      if (v.mode === "values") { renderValueForm(root, v.pending); return; }
      const state = v.state;
      if (v.mode === "ended") {
        root.appendChild(el("p", { class: "notice" }, [tNodes("controls.ended", { state: stateChip(state.state_name) })]));
        root.appendChild(errorBox());
        return;
      }
      root.appendChild(stepBar(1));
      root.appendChild(errorBox());
      const all = v.transitions || [];
      const transitions = app.tab === "details" ? all : all.filter((tr) => possible(v, tr));
      const ends = v.ends || [];
      if (transitions.length === 0 && ends.length === 0) {
        root.appendChild(el("p", { class: "error" }, [tNodes("controls.deadlock", { state: stateChip(state.state_name) })]));
        return;
      }
      if (transitions.some((tr) => (tr.moves || []).length > 0)) {
        renderGroupedTransitions(root, transitions);
      } else {
        for (const tr of transitions) root.appendChild(choiceButton(tr));
      }
      if (ends.length > 0) {
        root.appendChild(el("h3", { text: t("controls.ends") }));
        for (const end of ends) {
          root.appendChild(el("button", { type: "button", class: "choice", onclick: () => finish(end) }, [
            el("div", { class: "event", text: t("controls.finish") }),
            clausesList(clauseRows(["guard"], end, proseOfEnd(state.state_id, end.index), namesOf(stateVars(state), null))),
          ]));
          const formal = formalClauses(["guard"], end, proseOfEnd(state.state_id, end.index));
          if (formal) root.appendChild(formal);
        }
      }
    }

    function tabBar() {
      return el("div", { class: "tabs", role: "tablist" }, TABS.map((tab) => el("button", {
        type: "button", role: "tab", id: "tab-" + tab, class: tab === app.tab ? "tab selected" : "tab",
        "aria-selected": String(tab === app.tab), text: t("tabs." + tab), onclick: () => setTab(tab),
      })));
    }

    // choiceButton is a transition to click: in the details tab with its
    // clauses.
    function choiceButton(tr) {
      const details = app.tab === "details";
      const written = proseOfEdge(app.view.state.state_id, tr.index);
      const names = namesOf(stateVars(app.view.state), tr.event);
      const blocked = admitsNone(tr);
      // Where it goes is said only when it leaves the current state.
      const goesTo = tr.dst !== app.view.state.state_id ? [[t("controls.goesTo"), tr.dst_name]] : [];
      const rows = details
        ? [...clauseRows(["guard", "post"], tr, written, names), ...goesTo]
        : [...(blocked ? clauseRows(["guard"], tr, written, names) : []), ...goesTo];
      const button = el("button", {
        type: "button", class: blocked ? "choice blocked" : "choice", onclick: () => choose(tr),
        onmouseenter: () => hover(tr), onmouseleave: () => hover(null),
        onfocus: () => hover(tr), onblur: () => hover(null),
      }, [
        el("div", { class: "event" }, [eventChip(tr)]),
        blocked ? el("p", { class: "reason", text: t("controls.conditionFails") }) : document.createTextNode(""),
        clausesList(rows),
      ]);
      if (blocked) button.disabled = true;
      const formal = details ? formalClauses(["guard", "post"], tr, written) : null;
      return formal ? el("div", { class: "choice-item" }, [button, formal]) : button;
    }

    function hover(tr) {
      if (app.hovered === tr) return;
      app.hovered = tr;
      markHovered();
    }

    // ---- The list of a promoted diagram's transitions ----

    function takesMove(tr, filter) {
      return (tr.moves || []).some((m) => m.map === filter.map && m.local_edge === filter.edge);
    }

    function matchesText(tr, words) {
      if (words.length === 0) return true;
      const written = proseOfEdge(app.view.state.state_id, tr.index) || {};
      const text = [tr.event, tr.guard, tr.post, written.guard, written.post, tr.dst_name].join(" ").toLowerCase();
      return words.every((w) => text.includes(w));
    }

    // localLabel is the label the local diagram of map gives its state id.
    function localLabel(map, id) {
      return (app.familyLabels.get(map) || {})[id] || id;
    }

    function moveName(m) {
      const src = stateChip(localLabel(m.map, m.src)), dst = stateChip(localLabel(m.map, m.dst));
      return m.parallel > 0 ? tNodes("moves.edgeParallel", { src, dst, n: m.parallel + 1 }) : tNodes("moves.edge", { src, dst });
    }

    // groupTransitions groups transitions by the family of each of their
    // moves, then by its local edge; a sync is in the group of each move.
    // Those of no move, a controller's own, are in a group of their own.
    function groupTransitions(transitions) {
      const byMap = new Map();
      const own = [];
      for (const tr of transitions) {
        const moves = tr.moves || [];
        if (moves.length === 0) { own.push(tr); continue; }
        for (const m of moves) {
          if (!byMap.has(m.map)) byMap.set(m.map, new Map());
          const edges = byMap.get(m.map);
          if (!edges.has(m.local_edge)) edges.set(m.local_edge, { move: m, transitions: [] });
          const group = edges.get(m.local_edge);
          if (!group.transitions.includes(tr)) group.transitions.push(tr);
        }
      }
      return { byMap, own };
    }

    function renderGroupedTransitions(root, transitions) {
      const input = el("input", {
        type: "search", class: "filter", placeholder: t("controls.filter"), "aria-label": t("controls.filter"),
        autocomplete: "off", spellcheck: "false",
      });
      input.value = app.filterText;
      const list = el("div", { class: "groups" });
      input.addEventListener("input", () => { app.filterText = input.value; renderTransitionGroups(list, transitions); });
      if (app.tab === "details") root.appendChild(input);
      root.appendChild(list);
      renderTransitionGroups(list, transitions);
    }

    // groupBox is a group of the list, open when the filters narrow the list
    // to it (forceOpen), else as the user left it, else when what holds it
    // lists no more than OPEN_LIMIT transitions (outer).
    function groupBox(key, summary, count, fill, forceOpen, outer, onOpen) {
      const remembered = app.openGroups.get(key);
      const open = forceOpen || (remembered !== undefined ? remembered : outer <= OPEN_LIMIT);
      const body = el("div", { class: "group-body" });
      const box = el("details", { class: "group" }, [
        el("summary", null, [typeof summary === "string" ? el("span", { text: summary }) : summary, el("span", { class: "count", text: t("controls.count", { n: count }) })]),
        body,
      ]);
      let filled = false;
      const fillOnce = () => { if (!filled) { filled = true; fill(body); } };
      // Opening the group here fires a toggle too, later: that one is not
      // the user's, so it neither is remembered nor calls onOpen.
      let opening = open;
      if (open) { box.open = true; fillOnce(); }
      box.addEventListener("toggle", () => {
        if (opening) { opening = false; return; }
        app.openGroups.set(key, box.open);
        if (box.open) fillOnce();
        if (box.open && onOpen) onOpen();
      });
      return box;
    }

    function renderTransitionGroups(list, transitions) {
      list.replaceChildren();
      const words = app.tab !== "details" ? [] : app.filterText.toLowerCase().split(/\s+/).filter((w) => w);
      const filter = app.edgeFilter;
      const shown = transitions.filter((tr) => matchesText(tr, words) && (!filter || takesMove(tr, filter)));
      const narrowed = words.length > 0 || !!filter;
      if (filter) {
        const sample = transitions.flatMap((tr) => tr.moves || []).find((m) => m.map === filter.map && m.local_edge === filter.edge);
        list.appendChild(el("div", { class: "edge-filter" }, [
          tNodes("controls.edgeFilter", { map: filter.map, edge: sample ? moveName(sample) : String(filter.edge) }),
          el("button", { type: "button", text: t("controls.clearFilter"), onclick: () => { app.edgeFilter = null; renderTransitionGroups(list, transitions); renderDiagram(); } }),
        ]));
      }
      if (shown.length === 0) { list.appendChild(el("p", { class: "hint", text: t("controls.noMatch") })); return; }
      const { byMap, own } = groupTransitions(shown);
      for (const [map, edges] of byMap) {
        const count = new Set([...edges.values()].flatMap((g) => g.transitions)).size;
        list.appendChild(groupBox("map:" + map, map, count, (body) => {
          const sources = [...edges.values()].map((g) => g.move.src);
          for (const [edge, group] of edges) {
            // A group is named by where it leaves from, and by where it goes
            // only when another group leaves from there too.
            const shared = sources.filter((src) => src === group.move.src).length > 1;
            const name = shared ? moveName(group.move) : tNodes("moves.from", { src: stateChip(localLabel(map, group.move.src)) });
            body.appendChild(groupBox("edge:" + map + "/" + edge, name, group.transitions.length, (inner) => {
              for (const tr of group.transitions) inner.appendChild(choiceButton(tr));
            }, narrowed && edges.size === 1, count));
          }
        }, narrowed, transitions.length, () => showBlocks([map])));
      }
      if (own.length > 0) {
        list.appendChild(groupBox("own", t("controls.own"), own.length, (body) => {
          for (const tr of own) body.appendChild(choiceButton(tr));
        }, narrowed, transitions.length));
      }
    }

    // renderValueForm asks for the values of the pending state: in the
    // choose tab by the checker's suggestions, in the details tab typed. A
    // promoted diagram's prompt speaks of the local diagrams, not the mode.
    // After a transition chosen it is the second of the two steps, under
    // the transition; the initial values are a step of their own.
    function renderValueForm(root, pending) {
      const group = pending.group;
      const promoted = (pending.families || []).length > 0;
      if (app.choice) {
        root.appendChild(stepBar(2));
      }
      if (app.tab === "details") {
        root.appendChild(el("h2", null, [
          promoted ? el("span", { text: t("values.titleNext") }) : tNodes("values.title", { state: stateChip(group.state_name) }),
          (group.vars || []).length > 0 ? helpButton(t("values.hint")) : null,
        ]));
        renderValueDetails(root, pending);
      } else {
        if (!app.choice) root.appendChild(el("h2", null, [el("span", { text: t("suggest.titleInitial") }), helpButton(t("suggest.hintInitial"))]));
        renderValueChoices(root, pending);
      }
    }

    // stepBar shows the two steps of going on, choosing a transition and
    // then the values it leads to, with the step active marked.
    function stepBar(active) {
      const step = (n, key) => {
        const item = el("li", { class: n === active ? "active" : n < active ? "done" : "", text: t(key) });
        if (n === active) item.setAttribute("aria-current", "step");
        return item;
      };
      return el("ol", { class: "steps", "aria-label": t("steps.label") }, [step(1, "steps.choose"), step(2, "steps.values")]);
    }

    // helpButton is a "?" that shows text on demand: while the pointer is
    // over it, while it has the focus, or after a click or tap until the
    // next one or Escape.
    function helpButton(text) {
      const id = "help-" + (++helpCount);
      const tip = el("span", { class: "help-tip", role: "tooltip", id, text });
      const button = el("button", { type: "button", class: "help", "aria-label": t("help.label"), "aria-describedby": id, text: "?" });
      const wrap = el("span", { class: "help-wrap" }, [button, tip]);
      button.addEventListener("click", (e) => { e.preventDefault(); wrap.classList.toggle("open"); });
      button.addEventListener("keydown", (e) => { if (e.key === "Escape") { wrap.classList.remove("open"); button.blur(); } });
      return wrap;
    }

    // stateChip shows the state named label as a state, wherever one is
    // named: a chip like the event's, grey as the boxes of the drawing are.
    function stateChip(label) {
      return el("span", { class: "state-chip" }, [
        el("span", { class: "state-tag", text: t("state.tag") }),
        el("span", { class: "state-body", text: label }),
      ]);
    }

    // eventChip shows the event of tr, {event, channel, fields}, as an
    // event, wherever one is named: one chip, a tag saying it is an event,
    // then its name, the fields of a channel told apart from it by tone.
    function eventChip(tr) {
      const fields = tr.fields || [];
      const parts = tr.channel && fields.length > 0
        ? [el("span", { class: "event-channel", text: tr.channel }), ...fields.map(fieldPart)]
        : [el("span", { class: "event-channel", text: tr.event })];
      return el("span", { class: "event-chip", title: t("event.title", { event: tr.event }) }, [
        el("span", { class: "event-tag", text: t("event.tag") }),
        el("code", { class: "event-body" }, parts),
      ]);
    }

    function fieldPart(f) {
      return el("span", { class: "event-field", text: f.dir + f.name });
    }

    // paramsView shows the values params, by field name, the fields of the
    // event of tr took, in the order of the fields: each field as fieldChip
    // shows it, then its value.
    function paramsView(params, tr) {
      const out = el("span", { class: "params" });
      const fields = (tr && tr.fields) || [];
      const at = (name) => { const i = fields.findIndex((f) => f.name === name); return i < 0 ? fields.length : i; };
      Object.entries(params).sort(([a], [b]) => at(a) - at(b)).forEach(([name, value], i) => {
        if (i > 0) out.appendChild(document.createTextNode(", "));
        const field = fields.find((f) => f.name === name);
        out.appendChild(tNodes("suggest.set", { name: field ? fieldChip(field) : name, value: valueView(value, undefined, false) }));
      });
      return out;
    }

    // fieldChip is a field of an event, {dir, name}, standing alone: a chip
    // like the event's, holding the field as the event chip shows it.
    function fieldChip(f) {
      return el("span", { class: "event-chip field-chip", title: t("event.fieldTitle", { field: f.dir + f.name }) }, [
        el("code", { class: "event-body" }, [fieldPart(f)]),
      ]);
    }

    function renderValueChoices(root, pending) {
      const vars = pending.group.vars || [];
      root.appendChild(errorBox());
      const previous = pending.previous ? pending.previous.values || [] : [];
      const suggestions = pending.suggestions || [];
      if (app.suggesting && !pending.suggest_error && suggestions.length > 0) {
        renderSuggestions(root, vars, previous, suggestions);
      } else {
        const why = !app.suggesting ? "choose.noChecker" : pending.suggest_error ? "choose.failed" : "choose.none";
        root.appendChild(el("p", { class: "notice", text: t(why) }));
        if (pending.suggest_error) {
          root.appendChild(el("details", null, [el("summary", { text: t("suggest.why") }), el("pre", { class: "error", text: pending.suggest_error })]));
        }
        root.appendChild(el("div", { class: "row" }, [
          el("button", { type: "button", class: "primary", id: "to-details", text: t("choose.toDetails"), onclick: () => setTab("details") }),
        ]));
      }
    }

    // valueProblem says, in the tester's words, what keeps the boxes from
    // being read: the first box left empty or not holding one JSON value.
    function valueProblem(labels, texts) {
      for (let i = 0; i < texts.length; i++) {
        const text = texts[i].trim();
        if (text === "") return t("values.empty", { name: labels[i] });
        try { JSON.parse(text); } catch (e) { return t("values.notJSON", { name: labels[i] }); }
      }
      return null;
    }

    // varLabel is how the prompt names the variable name.
    function varLabel(pending, name) {
      return name;
    }

    // typeShape is what csdfbmc shapes (-shapes) says the values of the type
    // named type look like, or null when it says nothing worth showing: for
    // a map type K ⇸ V, that of V, each value under its key.
    function typeShape(type) {
      const types = (config.shapes && config.shapes.types) || {};
      const known = (node) => node && (node.kind !== "scalar" || (node.values || []).length > 0 || (node.examples || []).length > 0 || node.numeric);
      if (known(types[type])) return { node: types[type], key: null };
      const [key, value] = String(type).split("⇸").map((x) => x.trim());
      return value && known(types[value]) ? { node: types[value], key } : null;
    }

    // ---- Value editors: a value of a known shape entered as a form ----

    // An editor is {node, get, set, focus}: get() is {value} when every box
    // holds a value, else {problem}; set(value) shows value in the boxes.
    // Each fires "input" on node when edited.

    // editorOf is the editor of a value of the shape node.
    function editorOf(node) {
      if (node.kind === "record") return recordEditor(node);
      if (node.kind === "collection") return listEditor(node.items);
      return leafEditor(node);
    }

    const UNKNOWN = { kind: "scalar" };

    // edited tells the editors around node that it was edited.
    function edited(node) {
      node.dispatchEvent(new Event("input", { bubbles: true }));
    }

    // leafEditor is the editor of a scalar: a list to pick from for one of
    // values known, with any other value still enterable but for a truth
    // value; a number box for a number; else one line of JSON.
    function leafEditor(node) {
      const values = node.values || [];
      const truth = values.length === 2 && values.includes(true) && values.includes(false);
      const free = node.numeric ? numberEditor() : jsonEditor(node.examples || []);
      if (values.length === 0) return free;
      const OTHER = "other";
      const select = el("select", { class: "leaf" }, [
        el("option", { value: "", text: t("editor.unset") }),
        ...values.map((v, i) => el("option", { value: String(i), text: typeof v === "string" ? v : show(v) })),
        truth ? null : el("option", { value: OTHER, text: t("editor.other") }),
      ]);
      const pick = el("span", { class: "leaf-pick" }, [select, free.node]);
      const sync = () => { free.node.hidden = select.value !== OTHER; };
      select.addEventListener("change", () => { sync(); if (select.value === OTHER) free.focus(); edited(pick); });
      sync();
      return {
        node: pick,
        get: () => select.value === OTHER ? free.get() : select.value === "" ? { problem: true } : { value: values[Number(select.value)] },
        set: (v) => {
          const i = values.findIndex((x) => show(x) === show(v) || (typeof v === "string" && typeof x !== "string" && String(x) === v));
          select.value = i >= 0 ? String(i) : OTHER;
          if (i < 0) free.set(v);
          sync();
        },
        focus: () => select.focus(),
      };
    }

    function numberEditor() {
      const box = el("input", { type: "number", class: "leaf", step: "any" });
      return {
        node: box,
        get: () => box.value === "" || !Number.isFinite(Number(box.value)) ? { problem: true } : { value: Number(box.value) },
        set: (v) => { box.value = typeof v === "number" || (typeof v === "string" && v.trim() !== "" && Number.isFinite(Number(v))) ? String(Number(v)) : ""; },
        focus: () => box.focus(),
      };
    }

    // jsonEditor is one line of JSON, the constants examples shown in it
    // while it is empty.
    function jsonEditor(examples) {
      const box = el("input", { type: "text", class: "leaf json", autocomplete: "off", spellcheck: "false" });
      if (examples && examples.length > 0) box.placeholder = examples.map(show).join(", ");
      return {
        node: box,
        get: () => { try { return box.value.trim() === "" ? { problem: true } : { value: JSON.parse(box.value) }; } catch (e) { return { problem: true }; } },
        set: (v) => { box.value = v === undefined ? "" : show(v); },
        focus: () => box.focus(),
      };
    }

    // rowTable is the editor of a value as a table of a key and a value a
    // row. keyOf(key, fixed) is the key of a row, valueOf(key) the editor of
    // its value; spread(value) are the rows of a value, {key, fixed, value},
    // and gather(pairs) the value of the rows' keys and values. Growing, rows
    // can be added; a row not fixed can be removed and moved by dragging its
    // key.
    function rowTable({ keyOf, valueOf, spread, gather, growing }) {
      const body = el("tbody");
      const table = el("table", { class: "value-table editor-table" }, [body]);
      const rows = [];
      const node = el("div", { class: "editor-wrap" }, [table]);
      const changed = () => edited(node);
      const renumber = () => rows.forEach((r, i) => { if (r.key.place) r.key.place(i); });
      let dragging = null;
      const addRow = (key, fixed) => {
        const row = { key: keyOf(key, fixed), value: valueOf(key), fixed, keyCell: null, tr: null };
        row.keyCell = el("th", null, [row.key.node]);
        const remove = fixed ? null : el("button", { type: "button", class: "row-remove", "aria-label": t("editor.remove"), title: t("editor.remove"), text: "×",
          onclick: () => { rows.splice(rows.indexOf(row), 1); row.tr.remove(); renumber(); changed(); } });
        row.tr = el("tr", null, [row.keyCell, el("td", null, [row.value.node]), remove ? el("td", { class: "row-tools" }, [remove]) : null]);
        if (!fixed) draggable(row);
        rows.push(row);
        body.appendChild(row.tr);
        renumber();
        return row;
      };
      // draggable lets row be dragged by its key to another place among the
      // rows of this table, not of a table nested in it or around it.
      const draggable = (row) => {
        const handle = row.keyCell;
        handle.classList.add("drag-handle");
        handle.setAttribute("draggable", "true");
        handle.title = t("editor.drag");
        handle.addEventListener("dragstart", (e) => { e.stopPropagation(); dragging = row; e.dataTransfer.effectAllowed = "move"; e.dataTransfer.setData("text/plain", ""); });
        handle.addEventListener("dragend", () => { dragging = null; });
        row.tr.addEventListener("dragover", (e) => { if (dragging && dragging !== row) { e.preventDefault(); e.stopPropagation(); } });
        row.tr.addEventListener("drop", (e) => {
          const from = dragging;
          if (!from || from === row) return;
          e.preventDefault();
          e.stopPropagation();
          const i = rows.indexOf(from), j = rows.indexOf(row);
          rows.splice(i, 1);
          rows.splice(j, 0, from);
          body.insertBefore(from.tr, i < j ? row.tr.nextSibling : row.tr);
          dragging = null;
          renumber();
          changed();
        });
      };
      const set = (v) => {
        for (const r of rows.splice(0)) r.tr.remove();
        for (const { key, fixed, value } of spread(v)) {
          const r = addRow(key, fixed);
          if (value !== undefined) r.value.set(value);
        }
      };
      set(undefined);
      if (growing) {
        node.appendChild(el("button", { type: "button", class: "row-add", text: t("editor.add"),
          onclick: () => { const r = addRow(undefined, false); (r.key.focus ? r.key : r.value).focus(); changed(); } }));
      }
      return {
        node,
        get: () => {
          const pairs = [];
          for (const r of rows) {
            const k = r.key.get(), v = r.value.get();
            if ("problem" in k || "problem" in v) return { problem: true };
            pairs.push([k.value, v.value]);
          }
          return { value: gather(pairs) };
        },
        // filled is the value of the rows whose key and value are filled in.
        filled: () => gather(rows.map((r) => [r.key.get(), r.value.get()])
          .filter(([k, v]) => "value" in k && "value" in v).map(([k, v]) => [k.value, v.value])),
        set,
        focus: () => { const r = rows[0]; if (r) (r.key.focus && !r.fixed ? r.key : r.value).focus(); else table.focus(); },
      };
    }

    // fixedKey is the key key, as it is.
    function fixedKey(key) {
      return { node: el("span", { text: key }), get: () => ({ value: key }) };
    }

    // writtenKey is a key written, as keyNode tells when it tells which
    // values or that a number, else as text; key is what it starts with.
    function writtenKey(keyNode, key) {
      const editor = keyNode && ((keyNode.values || []).length > 0 || keyNode.numeric) ? leafEditor(keyNode) : textKeyEditor();
      if (key !== undefined) editor.set(key);
      return {
        node: editor.node,
        focus: () => editor.focus(),
        get: () => { const k = editor.get(); return "problem" in k ? k : { value: typeof k.value === "string" ? k.value : show(k.value) }; },
      };
    }

    // placeKey is the key of a list's row, its place.
    function placeKey() {
      const node = el("span");
      let at = 0;
      return { node, place: (i) => { at = i; node.textContent = String(i); }, get: () => ({ value: at }) };
    }

    // recordEditor is the editor of a record of the shape node: a row each
    // attribute, which stay when the checks declare it; else attributes
    // can be added and removed. valueOf(key) is the editor of an attribute.
    function recordEditor(node, valueOf = (key) => editorOf(node.fields[key] || UNKNOWN)) {
      const open = !node.declared;
      const names = Object.keys(node.fields);
      return rowTable({
        keyOf: (key, fixed) => fixed ? fixedKey(key) : writtenKey(null, key),
        valueOf,
        spread: (v) => {
          const given = isMap(v) ? v : {};
          return names.concat(Object.keys(given).filter((k) => !names.includes(k)))
            .map((key) => ({ key, fixed: !open, value: given[key] }));
        },
        gather: (pairs) => Object.fromEntries(pairs),
        growing: open,
      });
    }

    // mapEditor is the editor of a map whose keys are of the shape keyNode,
    // or unknown when null, and whose values valueOf() edits.
    function mapEditor(keyNode, valueOf) {
      return rowTable({
        keyOf: (key) => writtenKey(keyNode, key),
        valueOf,
        spread: (v) => Object.entries(isMap(v) ? v : {}).map(([key, value]) => ({ key, fixed: false, value })),
        gather: (pairs) => Object.fromEntries(pairs),
        growing: true,
      });
    }

    // listEditor is the editor of a list of items of the shape items.
    function listEditor(items) {
      return rowTable({
        keyOf: () => placeKey(),
        valueOf: () => editorOf(items),
        spread: (v) => (Array.isArray(v) ? v : []).map((value) => ({ key: undefined, fixed: false, value })),
        gather: (pairs) => pairs.map(([, value]) => value),
        growing: true,
      });
    }

    // instancesEditor is the editor of the instances of a local diagram,
    // as shape tells of them: a row each instance by its ID, with the local
    // state it is at and the fields it holds there.
    function instancesEditor(shape) {
      return mapEditor(keyNodeOf(shape.key_type), () => instanceEditor(shape));
    }

    // keyNodeOf is the shape -shapes gives of the key type named type when
    // it is a scalar, else null.
    function keyNodeOf(type) {
      const node = ((config.shapes && config.shapes.types) || {})[type];
      return node && node.kind === "scalar" ? node : null;
    }

    // typeEditor is the editor of a value of the type named type: as -shapes
    // tells of it, else one line of JSON.
    function typeEditor(type) {
      return varEditor(type) || jsonEditor([]);
    }

    // instanceEditor is the editor of an instance: the local state it is at,
    // picked, and a table of the fields it holds there, which follows the
    // state picked, keeping the values of the fields of the same names.
    function instanceEditor(shape) {
      const at = el("select", { class: "leaf instance-state" }, [
        el("option", { value: "", text: t("editor.unset") }),
        ...shape.states.map((s) => el("option", { value: s.state, text: localStateLabel(shape.map, s.state) })),
      ]);
      const holder = el("div", { class: "instance-fields" });
      let fields = null;
      const local = () => shape.states.find((s) => s.state === at.value);
      const build = (values) => {
        const s = local();
        const names = s ? (s.fields || []).map((f) => f.name) : [];
        fields = s && names.length > 0 ? recordEditor(
          { declared: true, fields: Object.fromEntries(names.map((n) => [n, UNKNOWN])) },
          (key) => typeEditor(s.fields.find((f) => f.name === key).type)) : null;
        if (fields && values) fields.set(Object.fromEntries(names.filter((n) => n in values).map((n) => [n, values[n]])));
        holder.replaceChildren(...(fields ? [fields.node] : []));
      };
      const kept = () => fields ? fields.filled() : {};
      at.addEventListener("change", () => { build(kept()); edited(node); });
      const node = el("div", { class: "instance-editor" }, [at, holder]);
      build(undefined);
      return {
        node,
        get: () => {
          if (!local()) return { problem: true };
          const v = fields ? fields.get() : { value: {} };
          return "problem" in v ? v : { value: { at: at.value, fields: v.value } };
        },
        set: (v) => {
          at.value = isInstance(v) && shape.states.some((s) => s.state === v.at) ? v.at : "";
          build(isInstance(v) ? v.fields : undefined);
        },
        focus: () => at.focus(),
      };
    }

    // textKeyEditor is a key as written, a string.
    function textKeyEditor() {
      const box = el("input", { type: "text", class: "leaf key", autocomplete: "off", spellcheck: "false" });
      return {
        node: box,
        get: () => box.value === "" ? { problem: true } : { value: box.value },
        set: (v) => { box.value = v === undefined ? "" : String(v); },
        focus: () => box.focus(),
      };
    }

    // varEditor is the editor of a value of the type named type, as -shapes
    // tells of it, or null when it tells nothing. A record of a type the
    // checks declare keeps its attributes; one the clauses reveal may have
    // more, and so takes rows added.
    function varEditor(type) {
      const shape = typeShape(type);
      if (!shape) return null;
      const declared = (config.shapes && config.shapes.declared) || [];
      if (!shape.key) return editorOf(markDeep(shape.node, declared.includes(type)));
      const valueNode = markDeep(shape.node, declared.includes(String(type).split("⇸")[1].trim()));
      return mapEditor(keyNodeOf(shape.key), () => editorOf(valueNode));
    }

    // markDeep is node with every record in it marked declared, or not.
    function markDeep(node, declared) {
      if (node.kind === "record") return { ...node, declared, fields: Object.fromEntries(Object.entries(node.fields).map(([k, v]) => [k, markDeep(v, declared)])) };
      if (node.kind === "collection") return { ...node, items: markDeep(node.items, declared) };
      return node;
    }

    // withJSON is editor with a "{}" button, kept out of the way, that shows
    // a box of the value as JSON text, read and written both ways.
    function withJSON(editor) {
      const text = el("textarea", { class: "json-text", rows: "3", spellcheck: "false", hidden: "" });
      const toggle = el("button", { type: "button", class: "json-toggle", "aria-label": t("editor.json"), title: t("editor.json"), "aria-expanded": "false", text: "{}" });
      const fill = () => { const v = editor.get(); text.value = "value" in v ? show(v.value) : ""; };
      toggle.addEventListener("click", () => {
        text.hidden = !text.hidden;
        toggle.setAttribute("aria-expanded", String(!text.hidden));
        if (!text.hidden) { fill(); text.focus(); }
      });
      editor.node.addEventListener("input", () => { if (!text.hidden && document.activeElement !== text) fill(); });
      text.addEventListener("input", () => {
        try { editor.set(JSON.parse(text.value)); text.classList.remove("bad"); } catch (e) { text.classList.add("bad"); }
      });
      return { ...editor, toggle, node: el("div", { class: "editor" }, [editor.node, text]) };
    }

    function stateVars(state) {
      return (state.values || []).map((v) => v.name);
    }

    function renderValueDetails(root, pending) {
      const group = pending.group;
      const vars = group.vars || [];
      const rows = [];
      const keys = pending.previous ? ["guard", "post"] : ["post"];
      const written = proseOfPending(pending);
      const before = pending.previous ? stateVars(pending.previous) : [];
      rows.push(...clauseRows(keys, pending, written, namesOf(before.concat(vars), app.choice ? app.choice.transition.event : null)));
      root.appendChild(clausesList(rows));
      const formal = formalClauses(keys, pending, written);
      if (formal) root.appendChild(formal);
      root.appendChild(errorBox());
      // The form stays while the same values are asked for, so that what
      // was entered outlives a refusal.
      const key = language;
      if (app.valueForm && app.valueForm.key === key) { root.appendChild(app.valueForm.form); app.valueForm.focus(); return; }
      const previous = pending.previous ? pending.previous.values || [] : [];
      const fields = [];
      const form = el("form", {
        onsubmit: (e) => {
          e.preventDefault();
          const read = fields.map((f) => f.read());
          const problem = read.find((r) => r.problem);
          if (problem) { app.error = problem.problem; render(); return; }
          enterValues(read.map((r) => r.text));
        },
      });
      if (vars.length === 0) form.appendChild(el("p", { class: "hint" }, [tNodes("values.none", { state: stateChip(group.state_name) })]));
      const types = group.types || {};
      vars.forEach((name, i) => {
        const id = "value-" + i;
        const label = varLabel(pending, name);
        const before = previous.find((p) => p.name === name);
        const fixed = determinedValue(pending, name);
        const shape = (pending.shapes || []).find((s) => s.map === name);
        // A value of a known shape is entered as a form, else as JSON text.
        // A value the diagram fixes is filled in; any other starts empty,
        // with the value from before beside it, so that each is decided.
        const made = shape ? instancesEditor(shape) : types[name] ? varEditor(types[name]) : null;
        const editor = made ? withJSON(made) : null;
        const input = editor ? null : el("input", { type: "text", id, autocomplete: "off", spellcheck: "false" });
        if (editor && fixed !== undefined) editor.set(fixed);
        if (input) input.value = fixed !== undefined ? show(fixed) : "";
        const box = editor ? editor.node : input;
        box.id = id;
        if (fixed !== undefined) {
          box.classList.add("fixed");
          for (const c of [box, ...box.querySelectorAll("input, select, button, textarea")]) c.disabled = true;
        }
        fields.push({
          focus: () => (editor || input).focus(),
          empty: () => editor ? "problem" in editor.get() : input.value === "",
          read: () => {
            if (!editor) { const problem = valueProblem([label], [input.value]); return problem ? { problem } : { text: input.value }; }
            const v = editor.get();
            return "problem" in v ? { problem: t("values.incomplete", { name: label }) } : { text: show(v.value) };
          },
        });
        const instances = (pending.families || []).includes(name);
        form.appendChild(el("div", { class: "field-label" }, [
          el("label", { for: id }, [
            el("span", { text: label }),
            types[name] ? el("span", { class: "type", text: t("values.type", { type: types[name] }) }) : null,
          ]),
          fixed !== undefined ? helpButton(t("values.fixed")) : instances ? helpButton(t("values.instancesNote", { example: name })) : null,
          editor && fixed === undefined ? editor.toggle : null,
        ]));
        form.appendChild(box);
        if (fixed === undefined && before) {
          form.appendChild(el("div", { class: "before" }, [
            el("span", { text: t("values.before") }),
            variableView(name, before.value, undefined, false),
            el("button", { type: "button", text: t("values.keep"), onclick: () => {
              if (editor) { editor.set(before.value); edited(editor.node); } else input.value = show(before.value);
              (editor || input).focus();
            } }),
          ]));
        }
      });
      form.appendChild(el("div", { class: "row" }, [
        el("button", { type: "submit", class: "primary", text: t("values.continue") }),
        app.choice ? el("button", { type: "button", text: t("values.cancel"), onclick: cancelChoice }) : null,
      ]));
      root.appendChild(form);
      const open = vars.map((name) => determinedValue(pending, name) === undefined);
      const focus = () => { const first = fields.find((f, i) => open[i] && f.empty()) || fields.find((f, i) => open[i]); if (first) first.focus(); };
      app.valueForm = { key, form, focus };
      focus();
    }

    // renderSuggestions shows the values the checker admits as buttons, each
    // saying what changes from before.
    function renderSuggestions(root, vars, previous, suggestions) {
      const list = el("div", { class: "suggestions" });
      suggestions.forEach((s, i) => {
        const lines = [];
        const params = Object.entries(s.params || {});
        if (params.length > 0) lines.push(paramsView(s.params, app.choice && app.choice.transition));
        const changes = changesOf(vars, previous, s.values);
        const shown = changes.slice(0, CHANGE_LIMIT);
        if (changes.length === 0) lines.push(t("suggest.nothingChanges"));
        else lines.push(changesTable(shown));
        if (changes.length > shown.length) lines.push(t("suggest.more", { n: changes.length - shown.length }));
        list.appendChild(el("button", {
          type: "button", class: "choice suggestion", id: "suggestion-" + i,
          onclick: () => enterValues(s.values.map(show), s.params),
        }, lines.map((line) => typeof line === "string" ? el("div", { text: line }) : el("div", null, [line]))));
      });
      root.appendChild(list);
    }

    // A suggestion lists at most this many of its changes.
    const CHANGE_LIMIT = 8;

    // changesOf are the rows of what values make of the variables vars held
    // in previous, {name, before, after}, before or after null when there
    // was or is none: a map entry by entry, the instances of a family one
    // by one.
    function changesOf(vars, previous, values) {
      const rows = [];
      const view = (x) => valueView(x, undefined, false);
      vars.forEach((name, i) => {
        const before = previous.find((p) => p.name === name);
        const after = values[i];
        if (!before) { rows.push({ name, before: null, after: variableView(name, after, undefined, false) }); return; }
        if (show(before.value) === show(after)) return;
        if (isInstances(name, after) || (isFamily(name) && isInstances(name, before.value))) {
          rows.push(...instanceChanges(name, before.value, after));
          return;
        }
        if (isMap(before.value) && isMap(after)) {
          for (const key of new Set(Object.keys(before.value).concat(Object.keys(after)))) {
            const had = key in before.value, has = key in after;
            if (had && has && show(before.value[key]) === show(after[key])) continue;
            rows.push({
              name: name + "[" + key + "]",
              before: had ? view(before.value[key]) : null,
              after: has ? valueView(after[key], had ? before.value[key] : undefined, had) : null,
            });
          }
          return;
        }
        rows.push({ name, before: view(before.value), after: valueView(after, before.value, true) });
      });
      return rows;
    }

    // instanceChanges are the rows of what after makes of the instances of
    // map held in before, each shown as instanceItem shows it.
    function instanceChanges(map, before, after) {
      const rows = [];
      const prev = isMap(before) ? before : {};
      const next = isMap(after) ? after : {};
      const item = (id, inst, was, compare) => el("ul", { class: "instances" }, [instanceItem(map, id, inst, was, compare)]);
      for (const id of [...new Set(Object.keys(prev).concat(Object.keys(next)))].sort()) {
        if (show(prev[id]) === show(next[id])) continue;
        rows.push({
          name: map + "[" + id + "]",
          before: id in prev ? item(id, prev[id], undefined, false) : null,
          after: id in next ? item(id, next[id], prev[id], id in prev) : null,
        });
      }
      return rows;
    }

    // changesTable shows rows of changesOf as a table of each variable, its
    // value before and after, a dash where there is none.
    function changesTable(rows) {
      const none = () => el("span", { class: "none", text: t("changes.none") });
      return el("table", { class: "value-table changes" }, [
        el("tr", null, [el("th", { text: t("changes.variable") }), el("th", { text: t("changes.before") }), el("th", { text: t("changes.after") })]),
        ...rows.map((r) => el("tr", null, [
          el("th", { text: r.name }),
          el("td", null, [r.before || none()]),
          el("td", { class: r.before ? "" : "changed" }, [r.after || none()]),
        ])),
      ]);
    }

    function isMap(value) {
      return value !== null && typeof value === "object" && !Array.isArray(value);
    }

    // ---- The drawing ----

    const marks = ["csdf-occupied", "csdf-current", "csdf-pending", "csdf-choosable", "csdf-visited", "csdf-visited-state", "csdf-filtered"];

    // svgElement is the element of the drawing whose ID is id, or null.
    function svgElement(id) {
      if (!id) return null;
      if (!app.svgIds) app.svgIds = new Map([...part("diagram").querySelectorAll("svg [id]")].map((n) => [n.id, n]));
      return app.svgIds.get(id) || null;
    }

    function linkOf(line) {
      return line ? svgElement(highlights.links[String(line)]) : null;
    }

    function localLinkOf(move) {
      const f = families[move.map];
      return f && f.edges ? svgElement(f.edges[String(move.local_edge)]) : null;
    }

    // linksOf are the links that draw tr: its own, or those of its moves.
    function linksOf(tr) {
      const out = [];
      const own = linkOf(tr.line);
      if (own) out.push(own);
      for (const m of tr.moves || []) {
        const link = localLinkOf(m);
        if (link) out.push(link);
      }
      return out;
    }

    function markHovered() {
      for (const node of part("diagram").querySelectorAll(".csdf-hovered")) node.classList.remove("csdf-hovered");
      if (app.hovered) for (const link of linksOf(app.hovered)) link.classList.add("csdf-hovered");
    }

    // pieceColour is the colour of the piece of the instance id of map: the
    // colours of PALETTE in the order the page first meets the instances, so
    // an instance keeps its colour for the whole session.
    function pieceColour(map, id) {
      const key = map + "\u0000" + id;
      if (!app.colours.has(key)) app.colours.set(key, PALETTE[app.colours.size % PALETTE.length]);
      return app.colours.get(key);
    }

    // drawPiece draws on overlay a round badge reading label, its left end
    // at x and its middle at y, in colour, and answers it and its width.
    function drawPiece(overlay, x, y, label, colour, cls, tip) {
      const ns = "http://www.w3.org/2000/svg";
      const g = document.createElementNS(ns, "g");
      g.setAttribute("class", cls);
      const title = document.createElementNS(ns, "title");
      title.textContent = tip;
      const rect = document.createElementNS(ns, "rect");
      const text = document.createElementNS(ns, "text");
      text.textContent = label;
      text.setAttribute("y", y);
      text.setAttribute("dominant-baseline", "central");
      text.setAttribute("text-anchor", "middle");
      text.setAttribute("fill", colour.text);
      g.append(title, rect, text);
      overlay.appendChild(g);
      const h = cls.includes("csdf-piece-whole") ? 22 : 16;
      const w = Math.max(h, text.getComputedTextLength() + h * 0.7);
      text.setAttribute("x", x + w / 2);
      rect.setAttribute("x", x);
      rect.setAttribute("y", y - h / 2);
      rect.setAttribute("width", w);
      rect.setAttribute("height", h);
      rect.setAttribute("rx", h / 2);
      rect.setAttribute("fill", colour.fill);
      return { node: g, width: w };
    }

    // renderPieces draws the pieces on the drawing: the whole's piece on the
    // box of the state the diagram is in (whole), and on the box of each local
    // state one piece per instance there, in the instance's colour, side by
    // side along the top edge of the box. A state with no box gets no piece.
    function renderPieces(v, whole) {
      const svg = part("diagram").querySelector("svg");
      if (!svg) return;
      const old = svg.querySelector("#csdf-overlay");
      if (old) old.remove();
      const overlay = document.createElementNS("http://www.w3.org/2000/svg", "g");
      overlay.id = "csdf-overlay";
      svg.appendChild(overlay);
      if (whole) {
        const bbox = whole.getBBox();
        drawPiece(overlay, bbox.x + 6, bbox.y, t("piece.whole"), WHOLE_COLOUR, "csdf-piece csdf-piece-whole", t("legend.current"));
      }
      for (const fv of v.families || []) {
        const f = families[fv.map];
        if (!f) continue;
        for (const [state, ids] of Object.entries(fv.instances || {})) {
          const box = svgElement(f.states[state]);
          if (!box || ids.length === 0) continue;
          const key = fv.map + "/" + state;
          const shown = ids.length <= PIECE_LIMIT || app.expanded.has(key) ? ids : ids.slice(0, PIECE_LIMIT - 1);
          const bbox = box.getBBox();
          let x = bbox.x + 6;
          for (const id of shown) {
            const piece = drawPiece(overlay, x, bbox.y, id, pieceColour(fv.map, id), "csdf-piece", t("piece.title", { id, state }));
            piece.node.dataset.map = fv.map;
            piece.node.dataset.state = state;
            x += piece.width + 3;
          }
          if (ids.length > PIECE_LIMIT) {
            const label = app.expanded.has(key) ? "−" : t("instances.more", { n: ids.length - shown.length });
            const more = drawPiece(overlay, x, bbox.y, label, MORE_COLOUR, "csdf-piece csdf-piece-more", t("instances.title", { state, ids: ids.join(", ") }));
            more.node.dataset.key = key;
          }
        }
      }
      applyDrawing();
    }

    function renderDiagram() {
      for (const mark of marks) {
        for (const node of part("diagram").querySelectorAll("." + mark)) node.classList.remove(mark);
      }
      const v = app.view;
      if (!v) return;
      for (const entry of app.entries) {
        if (entry.kind !== "step") continue;
        const link = linkOf(entry.line);
        if (link) link.classList.add("csdf-visited");
        for (const m of entry.moves || []) {
          const local = localLinkOf(m);
          if (local) local.classList.add("csdf-visited");
        }
      }
      for (const o of [...occupiedStates(v), ...emptyInits(v)]) o.node.classList.add("csdf-occupied");
      markHovered();
      for (const h of app.history) {
        const node = svgElement(highlights.states[h.state.state_id]);
        if (node) node.classList.add("csdf-visited-state");
      }
      if (app.entries.length > 0) {
        const start = svgElement(highlights.start);
        if (start) start.classList.add("csdf-visited");
      }
      if (v.mode === "values") {
        const target = svgElement(highlights.states[v.pending.group.state_id]);
        if (target) target.classList.add("csdf-pending");
        if (v.pending.previous) {
          const from = svgElement(highlights.states[v.pending.previous.state_id]);
          if (from) from.classList.add("csdf-current");
          renderPieces(v, from);
        } else renderPieces(v, null);
        const links = app.choice ? linksOf(app.choice.transition) : [svgElement(highlights.start)];
        for (const link of links) if (link) link.classList.add("csdf-choosable");
        return;
      }
      const current = svgElement(highlights.states[v.state.state_id]);
      if (current) current.classList.add("csdf-current");
      renderPieces(v, current);
      if (v.mode === "command") {
        for (const tr of (v.transitions || []).filter((x) => possible(v, x) && !admitsNone(x))) {
          for (const link of linksOf(tr)) link.classList.add("csdf-choosable");
        }
        const filter = app.edgeFilter;
        if (filter) {
          const link = localLinkOf({ map: filter.map, local_edge: filter.edge });
          if (link) link.classList.add("csdf-filtered");
        }
      }
    }

    function onDiagramClick(e) {
      const v = app.view;
      if (!v || v.mode !== "command") return;
      const more = e.target.closest("g.csdf-piece-more");
      if (more) {
        const key = more.dataset.key;
        if (app.expanded.has(key)) app.expanded.delete(key); else app.expanded.add(key);
        renderDiagram();
        return;
      }
      const group = e.target.closest("g.csdf-choosable");
      if (!group) return;
      const local = localLinks[group.id];
      if (local) {
        const same = app.edgeFilter && app.edgeFilter.map === local.map && app.edgeFilter.edge === local.edge;
        app.edgeFilter = same ? null : local;
        renderControls();
        renderDiagram();
        return;
      }
      const tr = (v.transitions || []).find((x) => x.line && highlights.links[String(x.line)] === group.id);
      if (tr) choose(tr);
    }

    // Zoom by scaling the drawing; pan by dragging or scrolling.
    function setupDiagram() {
      const box = part("diagram");
      const svg = box.querySelector("svg");
      box.addEventListener("click", onDiagramClick);
      if (!svg) return;
      const width = parseFloat(svg.getAttribute("width")) || svg.getBoundingClientRect().width;
      const height = parseFloat(svg.getAttribute("height")) || svg.getBoundingClientRect().height;
      app.drawing = { svg, viewBox: svg.getAttribute("viewBox") || `0 0 ${width} ${height}`, width, height };
      const apply = applyDrawing;
      // zoomTo keeps the point of the drawing at the middle of the pane
      // where it was, as far as the edges of the drawing allow.
      const zoomTo = (scale) => {
        const [mx, my] = slackOf();
        const cx = (box.scrollLeft - mx + box.clientWidth / 2) / app.scale;
        const cy = (box.scrollTop - my + box.clientHeight / 2) / app.scale;
        app.scale = scale;
        apply();
        const [nx, ny] = slackOf();
        box.scrollLeft = cx * scale + nx - box.clientWidth / 2;
        box.scrollTop = cy * scale + ny - box.clientHeight / 2;
      };
      setupBlockChooser();
      part("zoom-in").addEventListener("click", () => zoomTo(app.scale * 1.25));
      part("zoom-out").addEventListener("click", () => zoomTo(app.scale / 1.25));
      part("zoom-reset").addEventListener("click", () => zoomTo(1));
      let drag = null;
      box.addEventListener("pointerdown", (e) => {
        if (e.target.closest("g.csdf-choosable, g.csdf-piece-more")) return;
        drag = { x: e.clientX, y: e.clientY, left: box.scrollLeft, top: box.scrollTop };
      });
      window.addEventListener("pointermove", (e) => {
        if (!drag) return;
        box.scrollLeft = drag.left - (e.clientX - drag.x);
        box.scrollTop = drag.top - (e.clientY - drag.y);
      });
      window.addEventListener("pointerup", () => { drag = null; });
      apply();
    }

    // focusOf is what the drawing centres on. In a block: the local edges of
    // the transition chosen, else where the last step moved pieces to, else
    // the local states holding instances, else the local start. Else: the
    // whole's piece, else the edges of the last step, else the state being
    // entered or the current one, unless that state is larger than the pane
    // (the mode of a promotion), then the start edge.
    function focusOf(v) {
      const last = app.entries.length > 0 ? app.entries[app.entries.length - 1] : null;
      if (app.block) {
        const inBlock = (m) => app.block.includes(m.map);
        const chosen = app.choice ? (app.choice.transition.moves || []).filter(inBlock) : [];
        if (chosen.length > 0) {
          const links = chosen.map(localLinkOf).filter(Boolean);
          if (links.length > 0) return links;
        }
        const moved = movedTo(last).filter((o) => inBlock(o));
        if (moved.length > 0) return moved.map((o) => o.pieces.length > 0 ? o.pieces : [o.node]).flat();
        const occupied = [...occupiedStates(v), ...emptyInits(v)].filter((o) => app.block.includes(o.map)).map((o) => o.node);
        if (occupied.length > 0) return occupied;
        return app.block.map(localInitOf).filter(Boolean);
      }
      const whole = part("diagram").querySelector("#csdf-overlay .csdf-piece-whole");
      if (whole) return [whole];
      if (last && last.kind === "step") {
        const links = [linkOf(last.line), ...(last.moves || []).map(localLinkOf)].filter(Boolean);
        if (links.length > 0) return links;
      }
      const box = part("diagram");
      const id = v.mode === "values" ? v.pending.group.state_id : v.state && v.state.state_id;
      const state = svgElement(highlights.states[id]);
      if (state) {
        const r = state.getBoundingClientRect();
        if (r.width <= box.clientWidth && r.height <= box.clientHeight) return [state];
      }
      return [svgElement(highlights.start)].filter(Boolean);
    }

    // movedTo are the local states the last step, entry last, moved
    // instances to: {map, node, pieces}, their boxes and the pieces on them.
    function movedTo(last) {
      if (!last || last.kind !== "step") return [];
      return (last.moves || []).map((m) => ({
        map: m.map,
        node: svgElement(families[m.map] && families[m.map].states[m.dst]),
        pieces: [...part("diagram").querySelectorAll("#csdf-overlay .csdf-piece")].filter((p) => p.dataset.map === m.map && p.dataset.state === m.dst),
      })).filter((o) => o.node);
    }

    // localInitOf is the box of the local start state of the family of map,
    // where an instance is before it exists: the end of the local start edge.
    function localInitOf(map) {
      const start = svgElement(families[map] && families[map].start);
      return start ? svgElement(start.getAttribute("data-entity-2")) : null;
    }

    // emptyInits are the local start states of the families, where every
    // instance not created yet is: an instance can always be created.
    function emptyInits(v) {
      if (!v.families && v.mode !== "command") return [];
      return Object.keys(families).map((m) => ({ map: m, node: localInitOf(m) })).filter((o) => o.node);
    }

    // possible says whether tr can be taken as far as where the instances
    // are tells: every move of it leaves a local state holding an instance,
    // or creates one. Its guard and post are checked only when it is taken.
    function possible(v, tr) {
      return (tr.moves || []).every((m) => {
        if (m.kind === "creation") return true;
        const fv = (v.families || []).find((f) => f.map === m.map);
        const ids = fv && fv.instances ? fv.instances[m.src] || [] : [];
        return ids.length > 0;
      });
    }

    // occupiedStates are the boxes of the local states that hold instances.
    function occupiedStates(v) {
      const out = [];
      for (const fv of v.families || []) {
        const f = families[fv.map];
        if (!f) continue;
        for (const [state, ids] of Object.entries(fv.instances || {})) {
          const node = ids.length > 0 ? svgElement(f.states[state]) : null;
          if (node) out.push({ map: fv.map, node });
        }
      }
      return out;
    }

    // centreOn scrolls the pane so that the box around nodes is in its
    // middle, as far as the edges of the drawing allow.
    function centreOn(nodes) {
      const box = part("diagram");
      if (nodes.length === 0) { box.scrollLeft = 0; box.scrollTop = 0; return; }
      const rects = nodes.map((n) => n.getBoundingClientRect());
      const left = Math.min(...rects.map((r) => r.left));
      const right = Math.max(...rects.map((r) => r.right));
      const top = Math.min(...rects.map((r) => r.top));
      const bottom = Math.max(...rects.map((r) => r.bottom));
      const pane = box.getBoundingClientRect();
      const margin = 40;
      // A box wider (taller) than the pane shows its left (top) edge, where
      // its title is, rather than its empty middle.
      const x = right - left > box.clientWidth - 2 * margin ? left - margin : (left + right) / 2 - box.clientWidth / 2;
      const y = bottom - top > box.clientHeight - 2 * margin ? top - margin : (top + bottom) / 2 - box.clientHeight / 2;
      box.scrollLeft += x - pane.left;
      box.scrollTop += y - pane.top;
    }




    // centreOnStep centres the drawing once per step, not on every redraw.
    // On a promotion it first shows the blocks of the families the last
    // step moved, or, before any, of the first family that can move.
    function centreOnStep() {
      const v = app.view;
      if (!v) return;
      const key = app.entries.length + ":" + v.mode;
      if (app.centredAt === key) return;
      app.centredAt = key;
      showCurrent();
    }

    // showCurrent brings the current piece into the middle of the pane: on
    // a promotion the local edges of the transition chosen, else the pieces
    // the last step moved, each in its block; else the whole's piece, in the
    // whole drawing.
    function showCurrent() {
      const v = app.view;
      if (!v) return;
      const last = app.entries.length > 0 ? app.entries[app.entries.length - 1] : null;
      const chosen = app.choice ? (app.choice.transition.moves || []).map((m) => m.map) : [];
      const moved = movedTo(last).map((o) => o.map);
      showBlocks([...new Set([...chosen, ...moved])].filter((m) => families[m]));
    }

    // ---- Showing one block at a time ----

    // viewBoxOf is the part of the drawing to show: the block shown, else
    // all of it, widened to take in the pieces on it, which may stick out
    // past the edges of the boxes they sit on.
    function viewBoxOf() {
      const [x, y, w, h] = shownArea();
      let x0 = x, y0 = y, x1 = x + w, y1 = y + h;
      for (const piece of part("diagram").querySelectorAll("#csdf-overlay .csdf-piece")) {
        const b = piece.getBBox();
        if (b.x > x1 || b.x + b.width < x0 || b.y > y1 || b.y + b.height < y0) continue;
        x0 = Math.min(x0, b.x - PIECE_MARGIN); y0 = Math.min(y0, b.y - PIECE_MARGIN);
        x1 = Math.max(x1, b.x + b.width + PIECE_MARGIN); y1 = Math.max(y1, b.y + b.height + PIECE_MARGIN);
      }
      return [x0, y0, x1 - x0, y1 - y0];
    }

    // The room left around a piece at an edge of the view.
    const PIECE_MARGIN = 4;

    // shownArea is the part of the drawing the block shown takes, else all
    // of it.
    function shownArea() {
      const d = app.drawing;
      if (!app.block) return d.viewBox.split(/[\s,]+/).map(Number);
      let x0 = Infinity, y0 = Infinity, x1 = -Infinity, y1 = -Infinity;
      for (const map of app.block) {
        const f = families[map];
        const ids = [...Object.values(f.states || {}), ...Object.values(f.edges || {}), f.start, f.block].filter(Boolean);
        for (const id of ids) {
          const node = svgElement(id);
          if (!node || !node.getBBox) continue;
          const b = node.getBBox();
          x0 = Math.min(x0, b.x); y0 = Math.min(y0, b.y);
          x1 = Math.max(x1, b.x + b.width); y1 = Math.max(y1, b.y + b.height);
        }
      }
      if (!isFinite(x0)) return d.viewBox.split(/[\s,]+/).map(Number);
      const pad = 60;
      return [x0 - pad, y0 - pad, x1 - x0 + 2 * pad, y1 - y0 + 2 * pad];
    }

    function viewWidth() { return viewBoxOf()[2]; }

    function applyDrawing() {
      const d = app.drawing;
      if (!d) return;
      const [x, y, w, h] = viewBoxOf();
      d.svg.setAttribute("viewBox", `${x} ${y} ${w} ${h}`);
      d.svg.style.width = w * app.scale + "px";
      d.svg.style.height = h * app.scale + "px";
      // Room around the drawing of half the pane lets any part of it be
      // scrolled to the middle of the pane.
      const box = part("diagram");
      d.svg.style.margin = `${Math.round(box.clientHeight / 2)}px ${Math.round(box.clientWidth / 2)}px`;
    }

    // slackOf is the room left of and above the drawing, [x, y].
    function slackOf() {
      const d = app.drawing;
      if (!d) return [0, 0];
      const style = d.svg.style;
      return [parseFloat(style.marginLeft) || 0, parseFloat(style.marginTop) || 0];
    }

    // showBlocks shows only the blocks of maps (all of the drawing for
    // none) and centres on what is to be seen there.
    function showBlocks(maps) {
      const known = (maps || []).filter((m) => families[m]);
      app.block = known.length > 0 ? known : null;
      const select = part("view-block");
      if (select) select.value = app.block ? app.block[0] : "";
      applyDrawing();
      const v = app.view;
      if (v) centreOn(focusOf(v));
    }

    function setupBlockChooser() {
      const select = part("view-block");
      const maps = Object.keys(families).sort();
      if (!select || maps.length === 0) return;
      select.hidden = false;
      const fill = () => {
        const value = select.value;
        select.replaceChildren(el("option", { value: "", text: t("diagram.whole") }),
          ...maps.map((m) => el("option", { value: m, text: m })));
        select.value = value;
      };
      fill();
      app.refillBlockChooser = fill;
      select.addEventListener("change", () => showBlocks(select.value ? [select.value] : []));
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
        app.transport = await connect({
          hint: (id) => part("controls").replaceChildren(el("p", { class: "hint", text: t(id) })),
          notice: (id, args) => part("warnings").appendChild(el("p", { class: "notice", role: "status", text: t(id, args) })),
          suggesting: (ms) => { app.suggesting = true; app.pythonLoadMs = ms; },
        });
        const created = await app.transport.send({
          command: "session_new", path: config.path, content: config.diagram, includes: config.includes || undefined,
        });
        if (!created.ok) { fail(created.error); return; }
        app.session = created.session;
        showWarnings(created.warnings);
        await refresh();
        reveal();
      } catch (e) {
        fail(String(e && e.message ? e.message : e));
      }
    }

    return { app, render, start, setLanguage };
  }

  // ---- The page of one animator ----

  // connectPage starts the engine the page carries and, when the page
  // suggests values, the Python it asks, telling the animator what it is
  // doing through tell; it answers the transport.
  async function connectPage(config, tell) {
    const engine = transports[config.transport || "wasm"]();
    if (config.python) {
      tell.hint("app.loadingChecker");
      try {
        const started = performance.now();
        await loadPython(config.python);
        tell.suggesting(performance.now() - started);
      } catch (e) {
        tell.notice("suggest.unavailable", { message: String(e && e.message ? e.message : e) });
      }
    }
    return engine;
  }

  // startPage starts the page of one animator: its header, in the language
  // chosen, and the animator, the rest of the page.
  function startPage() {
    const config = JSON.parse(document.getElementById("csdfrepl-config").textContent);
    let language = chooseLanguage();
    const repl = createRepl({ root: document.body, config, language });
    const renderHeader = () => {
      document.documentElement.lang = language;
      const title = translate(language, "app.title", { name: config.title });
      document.querySelector('[data-part="title"]').textContent = title;
      document.title = title;
      for (const node of document.querySelectorAll("header [data-msg]")) node.textContent = translate(language, node.dataset.msg);
    };
    const select = document.querySelector('[data-part="language"]');
    for (const code of Object.keys(MESSAGES)) {
      const option = document.createElement("option");
      option.value = code;
      option.textContent = MESSAGES[code]["language.name"];
      if (code === language) option.selected = true;
      select.appendChild(option);
    }
    select.addEventListener("change", () => {
      language = select.value;
      try { window.localStorage.setItem("csdfrepl.language", language); } catch (e) { /* storage may be blocked */ }
      renderHeader();
      repl.setLanguage(language);
    });
    renderHeader();
    window.csdfrepl = repl;
    repl.start((tell) => connectPage(config, tell));
  }

  window.CSDFREPL = Object.assign(window.CSDFREPL || {}, { createRepl });
  startPage();
})();
