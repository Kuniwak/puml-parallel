// The history pane of the animator: the path to the current entry, one step
// each.
(function (ns: CsdfRepl) {
  "use strict";

  // createHistory makes them for the animator ctx, whose other parts they
  // reach through ctx.
  function createHistory(ctx: Ctx): HistoryParts {
    const { app, sess } = ctx;
    const cancelChoice: Ctx["cancelChoice"] = (...args) => ctx.cancelChoice(...args);
    const chainOf: Ctx["chainOf"] = (...args) => ctx.chainOf(...args);
    const el: Ctx["el"] = (...args) => ctx.el(...args);
    const eventChip: Ctx["eventChip"] = (...args) => ctx.eventChip(...args);
    const jump: Ctx["jump"] = (...args) => ctx.jump(...args);
    const originOf: Ctx["originOf"] = (...args) => ctx.originOf(...args);
    const paramsView: Ctx["paramsView"] = (...args) => ctx.paramsView(...args);
    const part: Ctx["part"] = (...args) => ctx.part(...args);
    const stateChip: Ctx["stateChip"] = (...args) => ctx.stateChip(...args);
    const t: Ctx["t"] = (...args) => ctx.t(...args);
    const tNodes: Ctx["tNodes"] = (...args) => ctx.tNodes(...args);
    const valuesList: Ctx["valuesList"] = (...args) => ctx.valuesList(...args);

    // shownBeside says whether the values of history entry i are shown
    // beside the boxes of the value form, as the values from before, and so
    // are not repeated in the history.
    function shownBeside(i: number): boolean {
      const v = sess.view;
      return i === sess.current && app.tab === "details" && !!v && v.mode === "values" && !!v.pending!.previous;
    }

    // renderHistory lists the path to the current entry, one step each.
    function renderHistory(): void {
      const list = part("history");
      list.replaceChildren();
      const awaiting = sess.view && sess.view.mode === "values";
      if (sess.history.length === 0 && !awaiting) list.appendChild(el("li", { class: "hint", text: t("history.empty") }));
      const chain = sess.current >= 0 ? chainOf(sess.current) : [];
      chain.forEach((i, k) => {
        const h = sess.history[i];
        if (!h) return;
        const entry: Entry | { kind: "initial"; parent: null } = sess.entries[originOf(i)] || { kind: "initial", parent: null };
        const parent = k > 0 ? sess.history[chain[k - 1]] : null;
        // An event is named alone; the state it led to only when it is not
        // the one before, which under a promotion it always is.
        const moved = parent && parent.state.state_id !== h.state.state_id;
        const label = entry.kind === "step"
          ? [el("span", { class: "step-number", text: t("history.eventNumber", { n: k }) }), eventChip(entry),
            moved ? el("span", { class: "to" }, [tNodes("history.to", { state: stateChip(h.state.state_name) })]) : null]
          : [el("span", { class: "step-number", text: t("history.start") }), stateChip(h.state.state_name)];
        const head = el("div", { class: "history-head" }, [
          ...label,
          i === sess.current ? el("span", { class: "here", text: t("history.current") }) : null,
        ]);
        const item = el("li", {
          class: i === sess.current ? "current" : "",
          tabindex: "0",
          onclick: () => jump(i),
          onkeydown: (e: KeyboardEvent) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); jump(i); } },
        }, [head,
          entry.kind === "step" && entry.params && Object.keys(entry.params).length > 0 ? el("p", { class: "params-line" }, [paramsView(entry.params, entry)]) : null,
          shownBeside(i) ? el("p", { class: "hint", text: t("history.valuesBeside") }) : valuesList(h.state.values, parent ? parent.state.values : null)]);
        list.appendChild(item);
      });
      if (awaiting) list.appendChild(pendingEntry(sess.choice, chain.length, sess.view!.pending!));
      const current = list.querySelector<HTMLElement>("li.current");
      if (current) current.scrollIntoView({ block: "nearest" });
    }

    // pendingEntry is the entry of the history to be whose values, pending,
    // are awaited: the n-th, of the event chosen, choice, with a way back to
    // choosing another, or the start when there is none; tentative until the
    // values are chosen, and holding those the diagram fixes.
    function pendingEntry(choice: SessionState["choice"], n: number, pending: Pending): HTMLElement {
      const tr = choice ? choice.transition : null;
      const head = tr
        ? [el("span", { class: "step-number", text: t("history.eventNumber", { n }) }), eventChip(tr),
          tr.dst !== choice!.src ? el("span", { class: "to" }, [tNodes("history.to", { state: stateChip(tr.dst_name) })]) : null]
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

    return { shownBeside, renderHistory, pendingEntry };
  }

  ns.createHistory = createHistory;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
