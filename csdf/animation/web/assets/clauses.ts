// How the animator shows the clauses of an edge: the prose version's
// (-prose) or the engine's, the names of variables in them marked.
(function (ns: CsdfRepl) {
  "use strict";

  // createClauses makes them for the animator ctx, whose other parts they
  // reach through ctx.
  function createClauses(ctx: Ctx): ClausesParts {
    const { config } = ctx;
    const clausesList: Ctx["clausesList"] = (...args) => ctx.clausesList(...args);
    const el: Ctx["el"] = (...args) => ctx.el(...args);
    const t: Ctx["t"] = (...args) => ctx.t(...args);

    function clause(text: string, noneId: string): string {
      return text === "(none)" || text === "" ? t(noneId) : text;
    }

    // ---- The clauses shown: the prose version's (-prose), else the engine's ----

    const proses: Record<string, Prose> = config.prose || {};

    const NONE_IDS: Record<ClauseKey, string> = { guard: "clause.noGuard", post: "clause.noPost" };

    const CLAUSE_LABELS: Record<ClauseKey, string> = { guard: "controls.when", post: "controls.then" };

    // shownProse is the prose version written in the page's language, else
    // the English one, else any; null when there is none.
    function shownProse(): Prose | null {
      const any = Object.values(proses)[0];
      return proses[ctx.language()] || proses.en || any || null;
    }

    // proseOfEdge is the clauses the prose version writes of the index-th
    // edge out of the state src, or null. A clause of the prose version is
    // spelled: its text, and its lines, its conjuncts, which it is shown by.
    function proseOfEdge(src: string, index: number): ProseClauses | null {
      const prose = shownProse();
      return prose ? ((prose.edges || {})[src] || [])[index] || null : null;
    }

    // proseOfEnd is the guard the prose version writes of the index-th end
    // edge out of the state src, or null.
    function proseOfEnd(src: string, index: number): ProseClauses | null {
      const prose = shownProse();
      const guard = prose ? ((prose.ends || {})[src] || [])[index] : undefined;
      return guard === undefined ? null : { guard };
    }

    // proseOfPending is the clauses the prose version writes of the edge a
    // value prompt follows, or null.
    function proseOfPending(pending: Pending): ProseClauses | null {
      const prose = shownProse();
      if (!prose) return null;
      return pending.previous ? proseOfEdge(pending.previous.state_id, pending.edge) : { post: prose.init_post };
    }

    // clauseRows are the rows of the clauses keys names (guard, post) of an
    // edge: the prose version's when it writes them, else formal's, the
    // engine's.
    // The engine's clauses are shown by the lines it gives, its post by the
    // rows of its frame, which the engine lays out as every display tool
    // does. A clause and the variables kept are shown as marking marks
    // them (markingOf, UNMARKED).
    function clauseRows(keys: ClauseKey[], formal: FormalClauses, written: ProseClauses | null, marking: Marking): [string, string | Node][] {
      const shownSpelled = (spelled: Spelled, noneId: string): string | Node => {
        const plain = clause(spelled.text, noneId);
        return plain === spelled.text ? markedLines(spelled.lines, marking, ledBy(shownProse()!.and)) : plain;
      };
      // shownLines is the lines of an engine's clause, the conjuncts it
      // gives a line each, led by no word of the page's own.
      const shownLines = (lines: string[] | undefined, noneId: string): string | Node => {
        if (!lines || lines.length === 0) return t(noneId);
        return markedLines(lines.map((line) => ({ text: line })), marking, unled);
      };
      const listed = (vars: string[]): string | Node => marking.vars(vars);
      return keys.flatMap((k): [string, string | Node][] => {
        if (written) return [[t(CLAUSE_LABELS[k]), shownSpelled(written[k]!, NONE_IDS[k])]];
        if (k === "guard") return [[t(CLAUSE_LABELS[k]), shownLines(formal.guard_lines, NONE_IDS[k])]];
        return formal.post_frame!.rows.map((row): [string, string | Node] => row.kind === "kept"
          ? [t("clause.unchanged"), listed(row.lines || [])]
          : [t(CLAUSE_LABELS[k]), shownLines(row.lines, NONE_IDS[k])]);
      });
    }

    // ---- Variables in clauses, marked as the diagram's own pictures mark them ----

    // namesOf are the names a clause may mention: the state variables and
    // the fields of the event, each the event's label names after ? or !.
    function namesOf(vars: string[], event?: string | null): Names {
      return { vars: new Set(vars), fields: new Set(event ? event.split(/[?!]/).slice(1) : []) };
    }

    const NAME = /(\$?)([\p{L}\p{N}_]+)(')?/gu;

    // origin is where a name a clause mentions comes from, when its notation
    // tells: after the step when primed, else the event's when the event
    // carries it, else before the step when written $x; "" when it does not.
    function origin(dollar: string, name: string, primed: string | undefined, names: Names): string {
      if (primed) return "after";
      if (names.fields.has(name)) return "event";
      return dollar ? "before" : "";
    }

    // markingOf marks the variables and event fields names holds: in a
    // clause's text each in the variables' colour, followed by its origin,
    // small and grey (markedText), and a list of variables (markedNames).
    function markingOf(names: Names): Marking {
      return { text: (into, text) => markedText(into, text, names), vars: (vars) => markedNames(vars) };
    }

    // UNMARKED marks nothing: a clause's text as it is, and a list of
    // variables as words.
    const UNMARKED: Marking = {
      text: (into, text) => {
        into.appendChild(document.createTextNode(text));
        return into;
      },
      vars: (vars) => vars.join(t("list.separator")),
    };

    // ledBy leads a conjunct after the first by and, the word for "and" of
    // the prose version; unled leads it by nothing, as the engine's.
    function ledBy(and: string): Lead {
      return () => [el("span", { class: "and", text: and })];
    }

    const unled: Lead = () => [];

    // markedLines is lines, the conjuncts of a clause, one to a line, each
    // after the first led as lead leads it, an ∃'s body indented under its
    // head, and the text of each marked as marking marks it.
    function markedLines(lines: Conjunct[], marking: Marking, lead: Lead): HTMLElement {
      return el("span", { class: "marked" }, conjunctLines(lines, marking, lead));
    }

    function conjunctLines(lines: Conjunct[], marking: Marking, lead: Lead): HTMLElement[] {
      return lines.map((cj, i) => {
        const line = el("span", { class: "conjunct" }, i > 0 ? lead() : []);
        if (cj.exists === undefined) return marking.text(line, cj.text);
        line.appendChild(marking.text(el("span", { class: "head" }), cj.exists));
        line.appendChild(el("span", { class: "body" }, conjunctLines(cj.body || [], marking, lead)));
        return line;
      });
    }

    // markedText is into with text appended, the names it mentions marked.
    function markedText(into: HTMLElement, text: string, names: Names): HTMLElement {
      let at = 0;
      for (const m of text.matchAll(NAME)) {
        const [whole, dollar, name, primed] = m;
        if (!dollar && !names.vars.has(name) && !names.fields.has(name)) continue;
        into.appendChild(document.createTextNode(text.slice(at, m.index)));
        into.appendChild(markedName(name, origin(dollar, name, primed, names)));
        at = m.index + whole.length;
      }
      into.appendChild(document.createTextNode(text.slice(at)));
      return into;
    }

    function markedName(name: string, from: string): HTMLElement {
      return el("span", {}, [el("span", { class: "var", text: name }), from ? el("span", { class: "origin", text: t("origin." + from) }) : null]);
    }

    function markedNames(vars: string[]): HTMLElement {
      const out = el("span");
      vars.forEach((v, i) => {
        if (i > 0) out.appendChild(document.createTextNode(t("list.separator")));
        out.appendChild(markedName(v, ""));
      });
      return out;
    }

    // formalClauses shows, folded, the engine's clauses in place of which the
    // prose version's are shown; null when they are not.
    function formalClauses(keys: ClauseKey[], formal: FormalClauses, written: ProseClauses | null): HTMLElement | null {
      if (!written) return null;
      return el("details", { class: "formal" }, [
        el("summary", { text: t("clause.formal") }),
        clausesList(clauseRows(keys, formal, null, UNMARKED)),
      ]);
    }

    function stateVars(state: { values?: { name: string }[] }): string[] {
      return (state.values || []).map((v) => v.name);
    }

    return { clause, shownProse, proseOfEdge, proseOfEnd, proseOfPending, clauseRows, namesOf, markingOf, origin, markedLines, markedName, markedNames, formalClauses, stateVars };
  }

  ns.createClauses = createClauses;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
