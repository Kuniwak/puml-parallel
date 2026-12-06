// Telling the states and edges of a diagram by what they are, as the page
// around an animator names them, by the diagram's index (replweb.Index).

// TargetRefs are the states and edges the page names: a state by its ID or
// {map, state} for a local state, an edge by {src, event, dst} (event and
// dst optional), with map for a local edge.
interface TargetRefs {
  states?: (string | { map: string; state: string })[];
  edges?: { src: string; event?: string; dst?: string; map?: string }[];
}

// Targets are what TargetRefs name: the states, the lines of the edges, the
// local states and the local edges.
interface Targets {
  states: string[];
  edges: number[];
  localStates: { map: string; state: string }[];
  localEdges: { map: string; edge: number }[];
}

interface CsdfRepl {
  resolveTargets(index: DiagramIndex, refs: TargetRefs): Targets;
}

(function (ns: CsdfRepl) {
  "use strict";

  // resolveTargets is what refs name of the diagram of index: refs.states,
  // each a state ID or {map, state} for a local state, and refs.edges,
  // each {src, event, dst} (event and dst optional), with map for a local
  // edge, the event matched as written or by its channel. It answers the
  // states, the lines of the edges, the local states {map, state} and the
  // local edges {map, edge}, and throws when a ref names none, or more than
  // one edge.
  function resolveTargets(index: DiagramIndex, refs: TargetRefs): Targets {
    const out: Targets = { states: [], edges: [], localStates: [], localEdges: [] };
    for (const ref of refs.states || []) {
      if (typeof ref === "string") {
        if (!index.states.includes(ref)) throw new Error("no state " + JSON.stringify(ref) + ": " + index.states.join(", "));
        out.states.push(ref);
        continue;
      }
      const states = familyOf(index.local_states, ref.map);
      if (!states.includes(ref.state)) throw new Error("no state " + JSON.stringify(ref.state) + " of " + ref.map + ": " + states.join(", "));
      out.localStates.push({ map: ref.map, state: ref.state });
    }
    for (const ref of refs.edges || []) {
      const edges: (IndexedEdge | IndexedLocalEdge)[] = ref.map === undefined ? index.edges : familyOf(index.local, ref.map);
      const found = edges.filter((e) => e.src === ref.src && (ref.dst === undefined || e.dst === ref.dst) &&
        (ref.event === undefined || ("event" in e && e.event === ref.event) || e.channel === ref.event));
      const what = "edge from " + ref.src + (ref.event === undefined ? "" : " of the event " + JSON.stringify(ref.event)) + (ref.dst === undefined ? "" : " to " + ref.dst);
      const listed = (es: (IndexedEdge | IndexedLocalEdge)[]) => es.map((e) => e.src + " --" + (("event" in e && e.event) || e.channel) + "--> " + e.dst).join(", ");
      if (found.length === 0) throw new Error("no " + what + ": " + listed(edges.filter((e) => e.src === ref.src)));
      if (found.length > 1) throw new Error("more than one " + what + ": " + listed(found) + "; give dst");
      if (ref.map === undefined) out.edges.push((found[0] as IndexedEdge).line);
      else out.localEdges.push({ map: ref.map, edge: (found[0] as IndexedLocalEdge).edge });
    }
    return out;
  }

  // familyOf is what byMap holds of the family map, refused when there is
  // no such family.
  function familyOf<T>(byMap: Record<string, T[]> | undefined, map: string): T[] {
    const families = byMap || {};
    if (!Object.prototype.hasOwnProperty.call(families, map)) throw new Error("no family " + JSON.stringify(map) + ": " + Object.keys(families).join(", "));
    return families[map];
  }

  ns.resolveTargets = resolveTargets;
  if (typeof module === "object" && module.exports) module.exports = { resolveTargets };
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
