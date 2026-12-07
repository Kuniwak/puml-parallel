// The controls pane of the animator: what can happen next, to choose, and
// the values it leads to, to choose or enter.
(function (ns: CsdfRepl) {
  "use strict";

  // A list longer than this starts with its groups closed.
  const OPEN_LIMIT = 20;
  // A suggestion lists at most this many of its changes.
  const CHANGE_LIMIT = 8;

  // The tabs of the controls: choose takes everything by a click, details
  // shows the clauses and takes every value typed.
  const TABS = ["choose", "details"];

  // chooseTab is the tab last chosen, else choose when a checker suggests
  // values to click, else details, where the values are typed.
  function chooseTab(): string {
    try {
      const saved = window.localStorage.getItem("csdfrepl.tab");
      if (saved !== null && TABS.includes(saved)) return saved;
    } catch (e) { /* storage may be blocked */ }
    return "choose";
  }

  // createControls makes them for the animator ctx, whose other parts they
  // reach through ctx.
  function createControls(ctx: Ctx): ControlsParts {
    const { app, sess, session } = ctx;
    const admitsOf: Ctx["admitsOf"] = (...args) => ctx.admitsOf(...args);
    const askFirst: Ctx["askFirst"] = (...args) => ctx.askFirst(...args);
    const cancelChoice: Ctx["cancelChoice"] = (...args) => ctx.cancelChoice(...args);
    const changesOf: Ctx["changesOf"] = (...args) => ctx.changesOf(...args);
    const changesTable: Ctx["changesTable"] = (...args) => ctx.changesTable(...args);
    const chooseByHand: Ctx["chooseByHand"] = (...args) => ctx.chooseByHand(...args);
    const takesNoValues: Ctx["takesNoValues"] = (...args) => ctx.takesNoValues(...args);
    const clauseRows: Ctx["clauseRows"] = (...args) => ctx.clauseRows(...args);
    const clausesList: Ctx["clausesList"] = (...args) => ctx.clausesList(...args);
    const edited: Ctx["edited"] = (...args) => ctx.edited(...args);
    const el: Ctx["el"] = (...args) => ctx.el(...args);
    const enterValues: Ctx["enterValues"] = (...args) => ctx.enterValues(...args);
    const eventChip: Ctx["eventChip"] = (...args) => ctx.eventChip(...args);
    const finish: Ctx["finish"] = (...args) => ctx.finish(...args);
    const formalClauses: Ctx["formalClauses"] = (...args) => ctx.formalClauses(...args);
    const helpButton: Ctx["helpButton"] = (...args) => ctx.helpButton(...args);
    const instancesEditor: Ctx["instancesEditor"] = (...args) => ctx.instancesEditor(...args);
    const localStateLabel: Ctx["localStateLabel"] = (...args) => ctx.localStateLabel(...args);
    const markHovered: Ctx["markHovered"] = (...args) => ctx.markHovered(...args);
    const namesOf: Ctx["namesOf"] = (...args) => ctx.namesOf(...args);
    const markingOf: Ctx["markingOf"] = (...args) => ctx.markingOf(...args);
    const paramsView: Ctx["paramsView"] = (...args) => ctx.paramsView(...args);
    const part: Ctx["part"] = (...args) => ctx.part(...args);
    const possible: Ctx["possible"] = (...args) => ctx.possible(...args);
    const proseOfEdge: Ctx["proseOfEdge"] = (...args) => ctx.proseOfEdge(...args);
    const proseOfEnd: Ctx["proseOfEnd"] = (...args) => ctx.proseOfEnd(...args);
    const proseOfPending: Ctx["proseOfPending"] = (...args) => ctx.proseOfPending(...args);
    const renderDiagram: Ctx["renderDiagram"] = (...args) => ctx.renderDiagram(...args);
    const show: Ctx["show"] = (...args) => ctx.show(...args);
    const showBlocks: Ctx["showBlocks"] = (...args) => ctx.showBlocks(...args);
    const stateChip: Ctx["stateChip"] = (...args) => ctx.stateChip(...args);
    const stateVars: Ctx["stateVars"] = (...args) => ctx.stateVars(...args);
    const t: Ctx["t"] = (...args) => ctx.t(...args);
    const tNodes: Ctx["tNodes"] = (...args) => ctx.tNodes(...args);
    const varEditor: Ctx["varEditor"] = (...args) => ctx.varEditor(...args);
    const variableView: Ctx["variableView"] = (...args) => ctx.variableView(...args);
    const withJSON: Ctx["withJSON"] = (...args) => ctx.withJSON(...args);

    function setTab(tab: string): void {
      app.tab = tab;
      try { window.localStorage.setItem("csdfrepl.tab", tab); } catch (e) { /* storage may be blocked */ }
      renderControls();
    }

    // determinedValue is the value the post determines of name, undefined
    // when it determines none.
    function determinedValue(pending: Pending, name: string): unknown {
      const d = (pending.determined || []).find((v) => v.name === name);
      return d ? d.value : undefined;
    }

    function errorBox(): Node {
      return sess.error ? el("div", { class: "error", role: "alert", text: sess.error }) : document.createTextNode("");
    }

    function renderControls(): void {
      const pane = part("controls");
      pane.replaceChildren();
      const v = sess.view;
      if (!v) return;
      // The tabs are the top of the panel they switch.
      const root = el("div", { class: "tab-panel", role: "tabpanel", "aria-labelledby": "tab-" + app.tab });
      if (!app.ui.hide.has("tabs")) pane.append(tabBar());
      pane.append(root);
      if (v.mode === "values") { renderValueForm(root, v.pending!); return; }
      const state = v.state!;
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
            clausesList(clauseRows(["guard"], end, proseOfEnd(state.state_id, end.index), markingOf(namesOf(stateVars(state), null)))),
          ]));
          const formal = formalClauses(["guard"], end, proseOfEnd(state.state_id, end.index));
          if (formal) root.appendChild(formal);
        }
      }
    }

    function tabBar(): HTMLElement {
      return el("div", { class: "tabs", role: "tablist" }, TABS.map((tab) => el("button", {
        type: "button", role: "tab", id: "tab-" + tab, class: tab === app.tab ? "tab selected" : "tab",
        "aria-selected": String(tab === app.tab), text: t("tabs." + tab), onclick: () => setTab(tab),
        ...(app.ui.disable.has("tabs") ? { disabled: "" } : {}),
      })));
    }

    // choiceButton is a transition to click: in the details tab with its
    // clauses.
    function choiceButton(tr: Transition): HTMLElement {
      const details = app.tab === "details";
      const state = sess.view!.state!;
      const written = proseOfEdge(state.state_id, tr.index);
      const marking = markingOf(namesOf(stateVars(state), tr.event));
      const admits = admitsOf(tr);
      const blocked = admits === "none";
      const checking = admits === "checking";
      // Where it goes is said only when it leaves the current state.
      const goesTo: [string, string][] = tr.dst !== state.state_id ? [[t("controls.goesTo"), tr.dst_name]] : [];
      const rows = details
        ? [...clauseRows(["guard", "post"], tr, written, marking), ...goesTo]
        : [...(blocked ? clauseRows(["guard"], tr, written, marking) : []), ...goesTo];
      const button = el("button", {
        type: "button", class: blocked ? "choice blocked" : checking ? "choice checking" : "choice", onclick: () => chooseByHand(tr),
        onmouseenter: () => hover(tr), onmouseleave: () => hover(null),
        onfocus: () => hover(tr), onblur: () => hover(null),
      }, [
        el("div", { class: "event" }, [eventChip(tr)]),
        blocked ? el("p", { class: "reason", text: t("controls.conditionFails") }) : document.createTextNode(""),
        clausesList(rows),
      ]);
      if (blocked) button.disabled = true;
      if (checking) button.setAttribute("aria-busy", "true");
      const formal = details ? formalClauses(["guard", "post"], tr, written) : null;
      const item = formal ? el("div", { class: "choice-item" }, [button, formal]) : button;
      item.dataset.transition = String(tr.index);
      return item;
    }

    // redrawChoice draws again where the list shows tr, leaving the rest of
    // the list, and the groups the user opened or closed, as they are.
    function redrawChoice(tr: Transition): void {
      for (const item of part("controls").querySelectorAll('[data-transition="' + tr.index + '"]')) item.replaceWith(choiceButton(tr));
      for (const box of part("controls").querySelectorAll<HTMLDetailsElement>("details.group")) countGroup(box);
    }

    function hover(tr: Transition | null): void {
      if (app.hovered === tr) return;
      app.hovered = tr;
      markHovered();
    }

    // ---- The list of a promoted diagram's transitions ----

    function takesMove(tr: Transition, filter: { map: string; edge: number }): boolean {
      return (tr.moves || []).some((m) => m.map === filter.map && m.local_edge === filter.edge);
    }

    function matchesText(tr: Transition, words: string[]): boolean {
      if (words.length === 0) return true;
      const written: ProseClauses = proseOfEdge(sess.view!.state!.state_id, tr.index) || {};
      const text = [tr.event, tr.guard, tr.post, (written.guard || { text: undefined }).text, (written.post || { text: undefined }).text, tr.dst_name].join(" ").toLowerCase();
      return words.every((w) => text.includes(w));
    }

    function moveName(m: Move): HTMLElement {
      const src = stateChip(localStateLabel(m.map, m.src)), dst = stateChip(localStateLabel(m.map, m.dst));
      return m.parallel > 0 ? tNodes("moves.edgeParallel", { src, dst, n: m.parallel + 1 }) : tNodes("moves.edge", { src, dst });
    }

    // groupTransitions groups transitions by the family of each of their
    // moves, then by its local edge; a sync is in the group of each move.
    // Those of no move, a controller's own, are in a group of their own.
    function groupTransitions(transitions: Transition[]): TransitionGroups {
      const byMap: TransitionGroups["byMap"] = new Map();
      const own: Transition[] = [];
      for (const tr of transitions) {
        const moves = tr.moves || [];
        if (moves.length === 0) { own.push(tr); continue; }
        for (const m of moves) {
          if (!byMap.has(m.map)) byMap.set(m.map, new Map());
          const edges = byMap.get(m.map)!;
          if (!edges.has(m.local_edge)) edges.set(m.local_edge, { move: m, transitions: [] });
          const group = edges.get(m.local_edge)!;
          if (!group.transitions.includes(tr)) group.transitions.push(tr);
        }
      }
      return { byMap, own };
    }

    function renderGroupedTransitions(root: HTMLElement, transitions: Transition[]): void {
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

    // groupBox is a group of the list holding transitions, open when the
    // filters narrow the list to it (forceOpen), else as the user left it,
    // else when what holds it lists no more than OPEN_LIMIT transitions
    // (outer).
    function groupBox(key: string, summary: string | Node, transitions: Transition[], fill: (body: HTMLElement) => void, forceOpen: boolean, outer: number, onOpen?: () => void): HTMLDetailsElement {
      const remembered = app.openGroups.get(key);
      const open = forceOpen || (remembered !== undefined ? remembered : outer <= OPEN_LIMIT);
      const body = el("div", { class: "group-body" });
      const box = el("details", { class: "group" }, [
        el("summary", null, [typeof summary === "string" ? el("span", { text: summary }) : summary, el("span", { class: "count" })]),
        body,
      ]);
      held.set(box, transitions);
      countGroup(box);
      let filled = false;
      const fillOnce = () => { if (!filled) { filled = true; fill(body); } };
      // Opening the group here fires a toggle too, later: that one is not
      // the user's, so it neither is remembered nor calls onOpen.
      let opening = open;
      if (open) { box.open = true; fillOnce(); }
      box.addEventListener("toggle", () => {
        if (opening) { opening = false; return; }
        app.openGroups.set(key, box.open);
        if (box.open) askFirst(transitions);
        if (box.open) fillOnce();
        if (box.open && onOpen) onOpen();
      });
      return box;
    }

    // held are the transitions each group of the list holds.
    const held = new WeakMap<Element, Transition[]>();

    // countGroup says in box's summary how many transitions it holds and,
    // when the page suggests values, how many of them the checker has not
    // refused; a group whose every transition is refused is marked so.
    function countGroup(box: Element): void {
      const transitions = held.get(box)!;
      const said = transitions.map((tr) => admitsOf(tr));
      const open = said.filter((a) => a !== "none").length;
      const checking = said.includes("checking");
      const count = box.querySelector(":scope > summary > .count")!;
      count.textContent = !sess.suggesting ? t("controls.count", { n: transitions.length })
        : checking ? t("controls.countChecking", { total: transitions.length })
        : t("controls.countAdmitted", { n: open, total: transitions.length });
      box.classList.toggle("checking", sess.suggesting && checking);
      box.classList.toggle("refused", sess.suggesting && !checking && open === 0);
    }

    function renderTransitionGroups(list: HTMLElement, transitions: Transition[]): void {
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
        const inMap = [...new Set([...edges.values()].flatMap((g) => g.transitions))];
        list.appendChild(groupBox("map:" + map, map, inMap, (body) => {
          const sources = [...edges.values()].map((g) => g.move.src);
          for (const [edge, group] of edges) {
            // A group is named by where it leaves from, and by where it goes
            // only when another group leaves from there too.
            const shared = sources.filter((src) => src === group.move.src).length > 1;
            const name = shared ? moveName(group.move) : tNodes("moves.from", { src: stateChip(localStateLabel(map, group.move.src)) });
            body.appendChild(groupBox("edge:" + map + "/" + edge, name, group.transitions, (inner) => {
              for (const tr of group.transitions) inner.appendChild(choiceButton(tr));
            }, narrowed && edges.size === 1, inMap.length));
          }
        }, narrowed, transitions.length, () => showBlocks([map])));
      }
      if (own.length > 0) {
        list.appendChild(groupBox("own", t("controls.own"), own, (body) => {
          for (const tr of own) body.appendChild(choiceButton(tr));
        }, narrowed, transitions.length));
      }
    }

    // renderValueForm asks for the values of the pending state: in the
    // choose tab by the checker's suggestions, in the details tab typed. A
    // promoted diagram's prompt speaks of the local diagrams, not the mode.
    // After a transition chosen it is the second of the two steps, under
    // the transition; the initial values are a step of their own.
    function renderValueForm(root: HTMLElement, pending: Pending): void {
      const group = pending.group;
      const promoted = (pending.families || []).length > 0;
      if (sess.choice) {
        root.appendChild(stepBar(2));
      }
      if (app.tab === "details") {
        root.appendChild(el("h2", null, [
          promoted ? el("span", { text: t("values.titleNext") }) : tNodes("values.title", { state: stateChip(group.state_name) }),
          (group.vars || []).length > 0 ? helpButton(t("values.hint")) : null,
        ]));
        renderValueDetails(root, pending);
      } else {
        if (!sess.choice) root.appendChild(el("h2", null, [el("span", { text: t("suggest.titleInitial") }), helpButton(t("suggest.hintInitial"))]));
        renderValueChoices(root, pending);
      }
    }

    // stepBar shows the two steps of going on, choosing a transition and
    // then the values it leads to, with the step active marked.
    function stepBar(active: number): HTMLElement {
      const step = (n: number, key: string) => {
        const item = el("li", { class: n === active ? "active" : n < active ? "done" : "", text: t(key) });
        if (n === active) item.setAttribute("aria-current", "step");
        return item;
      };
      return el("ol", { class: "steps", "aria-label": t("steps.label") }, [step(1, "steps.choose"), step(2, "steps.values")]);
    }

    function renderValueChoices(root: HTMLElement, pending: Pending): void {
      const vars = pending.group.vars || [];
      root.appendChild(errorBox());
      const previous = pending.previous ? pending.previous.values || [] : [];
      const suggestions = pending.suggestions || [];
      if (takesNoValues(sess.view)) {
        root.appendChild(el("div", { class: "row" }, [
          el("button", { type: "button", class: "primary go-on", text: t("values.goOn"), onclick: () => enterValues([]) }),
        ]));
      } else if (sess.suggesting && !pending.suggest_error && suggestions.length > 0) {
        renderSuggestions(root, vars, previous, suggestions);
      } else {
        const why = !sess.suggesting ? "choose.noChecker" : pending.suggest_error ? "choose.failed" : "choose.none";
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
    function valueProblem(labels: string[], texts: string[]): string | null {
      for (let i = 0; i < texts.length; i++) {
        const text = texts[i].trim();
        if (text === "") return t("values.empty", { name: labels[i] });
        try { JSON.parse(text); } catch (e) { return t("values.notJSON", { name: labels[i] }); }
      }
      return null;
    }

    // varLabel is how the prompt names the variable name.
    function varLabel(pending: Pending, name: string): string {
      return name;
    }

    function renderValueDetails(root: HTMLElement, pending: Pending): void {
      const group = pending.group;
      const vars = group.vars || [];
      const rows: [string, string | Node][] = [];
      const keys: ClauseKey[] = pending.previous ? ["guard", "post"] : ["post"];
      const written = proseOfPending(pending);
      const before = pending.previous ? stateVars(pending.previous) : [];
      rows.push(...clauseRows(keys, pending, written, markingOf(namesOf(before.concat(vars), sess.choice ? sess.choice.transition.event : null))));
      root.appendChild(clausesList(rows));
      const formal = formalClauses(keys, pending, written);
      if (formal) root.appendChild(formal);
      root.appendChild(errorBox());
      // The form stays while the same values are asked for, so that what
      // was entered outlives a refusal.
      const key = ctx.language();
      if (app.valueForm && app.valueForm.key === key) { root.appendChild(app.valueForm.form); app.valueForm.focus(); return; }
      const previous = pending.previous ? pending.previous.values || [] : [];
      type Read = { problem: string } | { text: string };
      const fields: { focus(): void; empty(): boolean; read(): Read }[] = [];
      const form = el("form", {
        onsubmit: (e: SubmitEvent) => {
          e.preventDefault();
          const read = fields.map((f) => f.read());
          const problem = read.find((r): r is { problem: string } => "problem" in r && !!r.problem);
          if (problem) { session.fail(problem.problem); return; }
          enterValues(read.map((r) => (r as { text: string }).text));
        },
      });
      if (vars.length === 0) form.appendChild(el("p", { class: "hint" }, [tNodes("values.none", { state: stateChip(group.state_name) })]));
      const types: Record<string, string> = group.types || {};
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
        const box = editor ? editor.node : input!;
        box.id = id;
        if (fixed !== undefined) {
          box.classList.add("fixed");
          for (const c of [box, ...box.querySelectorAll("input, select, button, textarea")]) (c as HTMLInputElement).disabled = true;
        }
        fields.push({
          focus: () => (editor || input!).focus(),
          empty: () => editor ? "problem" in editor.get() : input!.value === "",
          read: (): Read => {
            if (!editor) { const problem = valueProblem([label], [input!.value]); return problem ? { problem } : { text: input!.value }; }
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
              if (editor) { editor.set(before.value); edited(editor.node); } else input!.value = show(before.value);
              (editor || input!).focus();
            } }),
          ]));
        }
      });
      form.appendChild(el("div", { class: "row" }, [
        el("button", { type: "submit", class: "primary", text: t("values.continue") }),
        sess.choice ? el("button", { type: "button", text: t("values.cancel"), onclick: cancelChoice }) : null,
      ]));
      root.appendChild(form);
      const open = vars.map((name) => determinedValue(pending, name) === undefined);
      const focus = () => { const first = fields.find((f, i) => open[i] && f.empty()) || fields.find((_f, i) => open[i]); if (first) first.focus(); };
      app.valueForm = { key, form, focus };
      focus();
    }

    // renderSuggestions shows the values the checker admits as buttons, each
    // saying what changes from before.
    function renderSuggestions(root: HTMLElement, vars: string[], previous: NamedValue[], suggestions: Suggestion[]): void {
      const list = el("div", { class: "suggestions" });
      suggestions.forEach((s, i) => {
        const lines: (string | Node)[] = [];
        const params = Object.entries(s.params || {});
        if (params.length > 0) lines.push(paramsView(s.params, sess.choice && sess.choice.transition));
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

    return { setTab, determinedValue, errorBox, renderControls, tabBar, choiceButton, redrawChoice, hover, takesMove, matchesText, moveName, groupTransitions, renderGroupedTransitions, groupBox, renderTransitionGroups, renderValueForm, stepBar, renderValueChoices, valueProblem, varLabel, renderValueDetails, renderSuggestions };
  }

  ns.createControls = createControls;
  ns.chooseTab = chooseTab;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
