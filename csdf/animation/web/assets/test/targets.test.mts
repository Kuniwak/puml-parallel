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

test("nothing named is nothing", () => {
  // Execute, Assert
  assert.deepEqual(resolveTargets(INDEX, {}), { states: [], edges: [], localStates: [], localEdges: [] });
});

test("a state is named by its ID, a local one by its map and ID", () => {
  // Execute, Assert
  assert.deepEqual(resolveTargets(INDEX, { states: ["paid", { map: "users", state: "opened" }] }), {
    states: ["paid"], edges: [], localStates: [{ map: "users", state: "opened" }], localEdges: [],
  });
});

test("an edge is named by where it leaves from and its event, as written or by its channel", () => {
  // Execute
  const got = resolveTargets(INDEX, { edges: [{ src: "ready", event: "insert" }, { src: "ready", event: "insert?coin" }] });

  // Assert
  assert.deepEqual(got.edges, [8, 8]);
});

test("an edge is told from the others of its event by where it goes", () => {
  // Execute, Assert
  assert.deepEqual(resolveTargets(INDEX, { edges: [{ src: "paid", event: "tau", dst: "coffee" }] }).edges, [10]);
});

test("a local edge is named by its map and ends, and answers its index", () => {
  // Execute, Assert
  assert.deepEqual(resolveTargets(INDEX, { edges: [{ map: "users", src: "closed", event: "OPEN" }] }).localEdges, [{ map: "users", edge: 1 }]);
});

test("a state the diagram does not have is refused, naming those it has", () => {
  // Execute, Assert
  assert.throws(() => resolveTargets(INDEX, { states: ["idle"] }), { message: 'no state "idle": ready, paid, tea, coffee' });
  assert.throws(() => resolveTargets(INDEX, { states: [{ map: "users", state: "gone" }] }), { message: 'no state "gone" of users: none, closed, opened' });
  assert.throws(() => resolveTargets(INDEX, { states: [{ map: "rooms", state: "x" }] }), { message: 'no family "rooms": users' });
});

test("an edge that is none or more than one is refused, saying which there are", () => {
  // Execute, Assert
  assert.throws(() => resolveTargets(INDEX, { edges: [{ src: "ready", event: "drop" }] }), {
    message: 'no edge from ready of the event "drop": ready --insert?coin--> paid',
  });
  assert.throws(() => resolveTargets(INDEX, { edges: [{ src: "paid", event: "tau" }] }), {
    message: 'more than one edge from paid of the event "tau": paid --tau--> tea, paid --tau--> coffee; give dst',
  });
});
