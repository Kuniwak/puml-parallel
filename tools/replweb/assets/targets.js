// Telling the states and edges of a diagram by what they are, as the page
// around an animator names them, by the diagram's index (replweb.Index).
(function (ns) {
  "use strict";

  // resolveTargets is what refs name of the diagram of index: refs.states,
  // each a state ID or {map, state} for a local state, and refs.edges,
  // each {src, event, dst} (event and dst optional), with map for a local
  // edge, the event matched as written or by its channel. It answers the
  // states, the lines of the edges, the local states {map, state} and the
  // local edges {map, edge}, and throws when a ref names none, or more than
  // one edge.
  function resolveTargets(index, refs) {
    const out = { states: [], edges: [], localStates: [], localEdges: [] };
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
      const edges = ref.map === undefined ? index.edges : familyOf(index.local, ref.map);
      const found = edges.filter((e) => e.src === ref.src && (ref.dst === undefined || e.dst === ref.dst) &&
        (ref.event === undefined || e.event === ref.event || e.channel === ref.event));
      const what = "edge from " + ref.src + (ref.event === undefined ? "" : " of the event " + JSON.stringify(ref.event)) + (ref.dst === undefined ? "" : " to " + ref.dst);
      const listed = (es) => es.map((e) => e.src + " --" + (e.event || e.channel) + "--> " + e.dst).join(", ");
      if (found.length === 0) throw new Error("no " + what + ": " + listed(edges.filter((e) => e.src === ref.src)));
      if (found.length > 1) throw new Error("more than one " + what + ": " + listed(found) + "; give dst");
      if (ref.map === undefined) out.edges.push(found[0].line);
      else out.localEdges.push({ map: ref.map, edge: found[0].edge });
    }
    return out;
  }

  // familyOf is what byMap holds of the family map, refused when there is
  // no such family.
  function familyOf(byMap, map) {
    const families = byMap || {};
    if (!Object.prototype.hasOwnProperty.call(families, map)) throw new Error("no family " + JSON.stringify(map) + ": " + Object.keys(families).join(", "));
    return families[map];
  }

  ns.resolveTargets = resolveTargets;
  if (typeof module === "object" && module.exports) module.exports = { resolveTargets };
})(globalThis.CSDFREPL = globalThis.CSDFREPL || {});
