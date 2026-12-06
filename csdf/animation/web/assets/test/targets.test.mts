// Telling the states and edges of a diagram by what they are, as the page
// around an animator names them.
import { test } from "node:test";
import assert from "node:assert/strict";
import "../targets.ts";

const { resolveTargets } = globalThis.CSDFREPL;

// INDEX is the index (web.IndexOf) of a diagram of three states, two
// tau edges from paid, and a family users.
const INDEX: DiagramIndex = {
  states: ["ready", "paid", "tea", "coffee"],
  edges: [
    { src: "ready", dst: "paid", event: "insert?coin", channel: "insert", line: 8 },
    { src: "paid", dst: "tea", event: "tau", channel: "tau", line: 9 },
    { src: "paid", dst: "coffee", event: "tau", channel: "tau", line: 10 },
  ],
  local_states: { users: ["none", "closed", "opened"] },
  local: { users: [{ edge: 0, src: "none", dst: "closed", channel: "JOIN" }, { edge: 1, src: "closed", dst: "opened", channel: "OPEN" }] },
};

// resolved are the targets named, each resolved as the page resolves it.
const resolved: { name: string; named: TargetRefs; want: Targets }[] = [
  {
    name: "nothing named is nothing",
    named: {},
    want: { states: [], edges: [], localStates: [], localEdges: [] },
  },
  {
    name: "a state is named by its ID, a local one by its map and ID",
    named: { states: ["paid", { map: "users", state: "opened" }] },
    want: { states: ["paid"], edges: [], localStates: [{ map: "users", state: "opened" }], localEdges: [] },
  },
  {
    name: "an edge is named by where it leaves from and its event, as written or by its channel",
    named: { edges: [{ src: "ready", event: "insert" }, { src: "ready", event: "insert?coin" }] },
    want: { states: [], edges: [8, 8], localStates: [], localEdges: [] },
  },
  {
    name: "an edge is told from the others of its event by where it goes",
    named: { edges: [{ src: "paid", event: "tau", dst: "coffee" }] },
    want: { states: [], edges: [10], localStates: [], localEdges: [] },
  },
  {
    name: "a local edge is named by its map and ends, and answers its index",
    named: { edges: [{ map: "users", src: "closed", event: "OPEN" }] },
    want: { states: [], edges: [], localStates: [], localEdges: [{ map: "users", edge: 1 }] },
  },
];

for (const { name, named, want } of resolved) {
  test(name, () => {
    // Execute
    const got = resolveTargets(INDEX, named);

    // Assert
    assert.deepEqual(got, want);
  });
}

// refused are the targets the diagram does not have, each refused saying
// what it does have.
const refused: { name: string; named: TargetRefs; message: string }[] = [
  { name: "a state it does not have", named: { states: ["idle"] }, message: 'no state "idle": ready, paid, tea, coffee' },
  { name: "a local state its family does not have", named: { states: [{ map: "users", state: "gone" }] }, message: 'no state "gone" of users: none, closed, opened' },
  { name: "a family it does not have", named: { states: [{ map: "rooms", state: "x" }] }, message: 'no family "rooms": users' },
  {
    name: "an edge that is none",
    named: { edges: [{ src: "ready", event: "drop" }] },
    message: 'no edge from ready of the event "drop": ready --insert?coin--> paid',
  },
  {
    name: "an edge that is more than one",
    named: { edges: [{ src: "paid", event: "tau" }] },
    message: 'more than one edge from paid of the event "tau": paid --tau--> tea, paid --tau--> coffee; give dst',
  },
];

for (const { name, named, message } of refused) {
  test(`${name} is refused, naming those it has`, () => {
    // Execute, Assert
    assert.throws(() => resolveTargets(INDEX, named), { message });
  });
}
