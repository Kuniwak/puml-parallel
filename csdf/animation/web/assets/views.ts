// The views of the diagram pane besides the drawing: the source of the
// diagram, its lines marked as the drawing marks what they write, and its
// transition table, the current state's row marked.
(function (ns: CsdfRepl) {
  "use strict";

  // VIEWS are the views of the diagram pane, by the part each is shown in.
  const VIEWS = ["diagram", "source", "table"];

  // createViews makes them for the animator ctx, whose other parts they
  // reach through ctx.
  function createViews(ctx: Ctx): ViewsParts {
    const { config, app, sess } = ctx;
    const el: Ctx["el"] = (...args) => ctx.el(...args);
    const t: Ctx["t"] = (...args) => ctx.t(...args);
    const part: Ctx["part"] = (...args) => ctx.part(...args);
    const possible: Ctx["possible"] = (...args) => ctx.possible(...args);
    const files = (config.source && config.source.files) || [];

    // setView chooses the view name of VIEWS to show in the diagram pane,
    // which the next render shows.
    function setView(name: string): void {
      if (!VIEWS.includes(name)) throw new Error("no view " + JSON.stringify(name) + ": " + VIEWS.join(", "));
      app.diagramView = name;
    }

    // renderViews shows the view chosen, its button pressed, and draws it
    // when it is the source or the table.
    function renderViews(): void {
      const bar = part("views");
      bar.replaceChildren(...VIEWS.filter(available).map((name) => el("button", {
        type: "button", class: name === app.diagramView ? "view selected" : "view",
        "aria-pressed": String(name === app.diagramView), text: t("views." + name), onclick: () => { setView(name); ctx.render(); },
      })));
      for (const name of VIEWS) part(name).hidden = name !== app.diagramView;
      if (app.diagramView === "source") renderSource();
      if (app.diagramView === "table") renderTable();
    }

    function available(name: string): boolean {
      return name !== "table" || !!config.table;
    }

    // ---- The source ----

    function renderSource(): void {
      const marks = sourceMarks();
      part("source").replaceChildren(...files.map((file, i) => el("section", { class: "source-file" }, [
        el("h3", { text: file.path }),
        el("pre", null, [el("code", null, file.text.replace(/\n$/, "").split("\n").map((text, k) => {
          const n = k + 1;
          const classes = ["source-line", ...(marks.get(i + ":" + n) || [])];
          return el("span", { class: classes.join(" "), "data-line": String(n) }, [
            el("span", { class: "line-number", text: String(n) }), el("span", { class: "line-text", text }),
          ]);
        }))]),
      ])));
    }

    // local is the index of the file of the local diagram of map, -1 when
    // there is none.
    function local(map: string): number {
      return files.findIndex((f) => f.map === map);
    }

    // stateLines are the lines of the diagram's own file that write the
    // state id; localStateLines and localEdgeLine those of the file of map
    // that write its local state, and its local edge of the index edge.
    function stateLines(id: string): number[] {
      return (files[0] && files[0].states[id]) || [];
    }

    function localStateLines(map: string, state: string): number[] {
      const i = local(map);
      return i < 0 ? [] : files[i].states[state] || [];
    }

    function localEdgeLine(map: string, edge: number): number[] {
      const i = local(map);
      return i < 0 ? [] : [files[i].edges![edge]];
    }

    // linesOf are the lines, [file, line], that write targets, what
    // resolveTargets answers.
    function linesOf(targets: Targets): [number, number][] {
      return [
        ...targets.states.flatMap((id) => stateLines(id).map((n): [number, number] => [0, n])),
        ...targets.edges.map((n): [number, number] => [0, n]),
        ...targets.localStates.flatMap((x) => localStateLines(x.map, x.state).map((n): [number, number] => [local(x.map), n])),
        ...targets.localEdges.flatMap((x) => localEdgeLine(x.map, x.edge).map((n): [number, number] => [local(x.map), n])),
      ];
    }

    // sourceMarks are the marks of the lines of the source, by "file:line",
    // as the drawing marks what they write.
    function sourceMarks(): Map<string, string[]> {
      const marks = new Map<string, string[]>();
      const mark = (file: number, lines: (number | undefined)[] | undefined, cls: string) => {
        for (const n of lines || []) {
          const key = file + ":" + n;
          if (!marks.has(key)) marks.set(key, []);
          if (!marks.get(key)!.includes(cls)) marks.get(key)!.push(cls);
        }
      };
      const markMoves = (moves: Move[] | undefined, cls: string) => {
        for (const m of moves || []) mark(local(m.map), localEdgeLine(m.map, m.local_edge), cls);
      };
      for (const entry of sess.entries) {
        if (entry.kind !== "step") continue;
        mark(0, [ns.lineIn(entry.drawn, config.path)], "csdf-visited");
        markMoves(entry.moves, "csdf-visited");
      }
      for (const [file, n] of linesOf(app.emphasis)) mark(file, [n], "csdf-emphasis");
      const v = sess.view;
      if (!v) return marks;
      for (const fv of v.families || []) {
        for (const [state, ids] of Object.entries(fv.instances || {})) {
          if (ids.length > 0) mark(local(fv.map), localStateLines(fv.map, state), "csdf-occupied");
        }
      }
      if (v.mode === "values") {
        const pending = v.pending!;
        mark(0, stateLines(pending.group.state_id), "csdf-pending");
        if (pending.previous) mark(0, stateLines(pending.previous.state_id), "csdf-current");
        if (sess.choice) {
          mark(0, [ns.lineIn(sess.choice.transition.drawn, config.path)], "csdf-choosable");
          markMoves(sess.choice.transition.moves, "csdf-choosable");
        }
        return marks;
      }
      mark(0, stateLines(v.state!.state_id), "csdf-current");
      if (v.mode === "command") {
        for (const tr of (v.transitions || []).filter((x) => possible(v, x))) {
          const line = ns.lineIn(tr.drawn, config.path);
          mark(0, line ? [line] : [], "csdf-choosable");
          markMoves(tr.moves, "csdf-choosable");
        }
      }
      return marks;
    }

    // ---- The table ----

    function renderTable(): void {
      const table = config.table!;
      if (table.error) {
        part("table").replaceChildren(el("p", { class: "notice", text: t("table.none", { reason: table.error }) }));
        return;
      }
      const v = sess.view;
      const here = v && v.mode !== "values" ? v.state!.state_id : v && v.pending!.previous ? v.pending!.previous.state_id : null;
      const emphasized = new Set(app.emphasis.states);
      part("table").replaceChildren(el("table", { class: "transtable" }, [
        el("thead", null, [el("tr", null, [
          el("th", { text: t("table.state") }), el("th", { text: t("table.name") }),
          ...table.columns.map((c) => el("th", null, [el("code", { text: c })])),
        ])]),
        el("tbody", null, table.rows.map((row) => {
          const classes = [row.state === here ? "csdf-current" : "", emphasized.has(row.state) ? "csdf-emphasis" : ""].filter(Boolean);
          return el("tr", { class: classes.join(" "), "data-state": row.state }, [
            el("th", { text: row.state }), el("td", { text: row.name }),
            ...row.cells.map((cell) => el("td", { class: cell.every((o) => o.refuse) ? "refuse" : "" },
              cell.map((o) => el("div", { class: o.refuse ? "outcome refuse" : "outcome", text: o.text })))),
          ]);
        })),
      ]));
    }

    // focusLines brings what targets name into view in the source or the
    // table, whichever is shown.
    function focusLines(targets: Targets): void {
      if (app.diagramView === "table") {
        const row = targets.states.map((id) => part("table").querySelector('tr[data-state="' + id + '"]')).find((r) => r !== null);
        if (row) row.scrollIntoView({ block: "center" });
        return;
      }
      const first = linesOf(targets)[0];
      if (!first) return;
      const file = part("source").querySelectorAll(".source-file")[first[0]];
      const line = file && file.querySelector('.source-line[data-line="' + first[1] + '"]');
      if (line) line.scrollIntoView({ block: "center" });
    }

    return { setView, renderViews, focusLines };
  }

  ns.createViews = createViews;
  ns.VIEWS = VIEWS;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
