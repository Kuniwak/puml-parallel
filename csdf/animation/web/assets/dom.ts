// The elements the animator builds its panes of: a node of a tag, a message
// with nodes in its slots, and the chips, buttons and lists every pane
// shows.
(function (ns: CsdfRepl) {
  "use strict";

  const MESSAGES = globalThis.CSDFREPL_MESSAGES;
  let helpCount = 0;

  // createDom makes them for the animator ctx, whose other parts they
  // reach through ctx.
  function createDom(ctx: Ctx): DomParts {
    const t: Ctx["t"] = (...args) => ctx.t(...args);

    // ---- Rendering ----

    function el<K extends keyof HTMLElementTagNameMap>(tag: K, props?: Props | null, children?: Child[]): HTMLElementTagNameMap[K] {
      const node = document.createElement(tag);
      if (props) {
        for (const [k, v] of Object.entries(props)) {
          if (k === "class") node.className = String(v);
          else if (k === "text") node.textContent = String(v);
          else if (k.startsWith("on")) node.addEventListener(k.slice(2), v as EventListener);
          else node.setAttribute(k, String(v));
        }
      }
      for (const child of children || []) if (child) node.appendChild(child);
      return node;
    }

    function show(value: unknown): string {
      return JSON.stringify(value);
    }

    // tNodes is the message id with its {name} slots filled by the nodes
    // (or texts) of args, as a span.
    function tNodes(id: string, args: Record<string, Node | string | number>): HTMLElement {
      const text = (MESSAGES[ctx.language()] && MESSAGES[ctx.language()][id]) || MESSAGES.en[id] || id;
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

    // helpButton is a "?" that shows text on demand: while the pointer is
    // over it, while it has the focus, or after a click or tap until the
    // next one or Escape.
    function helpButton(text: string): HTMLElement {
      const id = "help-" + (++helpCount);
      const tip = el("span", { class: "help-tip", role: "tooltip", id, text });
      const button = el("button", { type: "button", class: "help", "aria-label": t("help.label"), "aria-describedby": id, text: "?" });
      const wrap = el("span", { class: "help-wrap" }, [button, tip]);
      button.addEventListener("click", (e) => { e.preventDefault(); wrap.classList.toggle("open"); });
      button.addEventListener("keydown", (e: KeyboardEvent) => { if (e.key === "Escape") { wrap.classList.remove("open"); button.blur(); } });
      return wrap;
    }

    // stateChip shows the state named label as a state, wherever one is
    // named: a chip like the event's, grey as the boxes of the drawing are.
    function stateChip(label: string): HTMLElement {
      return el("span", { class: "state-chip" }, [
        el("span", { class: "state-tag", text: t("state.tag") }),
        el("span", { class: "state-body", text: label }),
      ]);
    }

    // eventChip shows the event of tr, {event, channel, fields}, as an
    // event, wherever one is named: one chip, a tag saying it is an event,
    // then its name, the fields of a channel told apart from it by tone.
    function eventChip(tr: ChipEvent): HTMLElement {
      const fields = tr.fields || [];
      const parts = tr.channel && fields.length > 0
        ? [el("span", { class: "event-channel", text: tr.channel }), ...fields.map(fieldPart)]
        : [el("span", { class: "event-channel", text: tr.event })];
      return el("span", { class: "event-chip", title: t("event.title", { event: tr.event }) }, [
        el("span", { class: "event-tag", text: t("event.tag") }),
        el("code", { class: "event-body" }, parts),
      ]);
    }

    function fieldPart(f: EventField): HTMLElement {
      return el("span", { class: "event-field", text: f.dir + f.name });
    }

    // fieldChip is a field of an event, {dir, name}, standing alone: a chip
    // like the event's, holding the field as the event chip shows it.
    function fieldChip(f: EventField): HTMLElement {
      return el("span", { class: "event-chip field-chip", title: t("event.fieldTitle", { field: f.dir + f.name }) }, [
        el("code", { class: "event-body" }, [fieldPart(f)]),
      ]);
    }

    function clausesList(rows: [string, string | Node][]): HTMLElement {
      const list = el("dl", { class: "clauses" });
      for (const [label, value] of rows) {
        list.appendChild(el("dt", { text: label }));
        list.appendChild(typeof value === "string" ? el("dd", { text: value }) : el("dd", {}, [value]));
      }
      return list;
    }

    function isMap(value: unknown): value is Record<string, unknown> {
      return value !== null && typeof value === "object" && !Array.isArray(value);
    }

    return { el, show, tNodes, helpButton, stateChip, eventChip, fieldPart, fieldChip, clausesList, isMap };
  }

  ns.createDom = createDom;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
