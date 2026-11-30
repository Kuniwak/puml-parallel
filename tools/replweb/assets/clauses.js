// How the animator shows the clauses of an edge: the prose version's
// (-prose) or the engine's, the names of variables in them marked.
(function (ns) {
  "use strict";

  // createClauses makes them for the animator ctx, whose other parts they
  // reach through ctx.
  function createClauses(ctx) {
    const { config } = ctx;
    const clausesList = (...args) => ctx.clausesList(...args);
    const el = (...args) => ctx.el(...args);
    const part = (...args) => ctx.part(...args);
    const t = (...args) => ctx.t(...args);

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
      return proses[ctx.language()] || proses.en || any || null;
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

    function stateVars(state) {
      return (state.values || []).map((v) => v.name);
    }

    return { clause, shownProse, proseOfEdge, proseOfEnd, proseOfPending, clauseRows, namesOf, origin, marked, markedName, markedNames, formalClauses, stateVars };
  }

  ns.createClauses = createClauses;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || {});
