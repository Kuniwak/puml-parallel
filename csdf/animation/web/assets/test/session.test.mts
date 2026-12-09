// The session of an animator, driven on the engine without a page.
import { test } from "node:test";
import assert from "node:assert/strict";
import { engine, diagramConfig } from "./engine.mts";
import { waitFor, lineOf } from "./harness.mts";

import "../session.ts";
const { createTurns, createSession, nextToAsk, admitsKey } = globalThis.CSDFREPL;

// silent are hooks that tell nothing.
const silent: SessionHooks = { describe: () => "", changed() {}, refreshing() {}, moving() {}, admitted() {} };

const VENDING = "examples/csdfparallel/vending_machine.puml";

// opened is a session of the vending machine, its hooks counting what
// they are told.
async function opened() {
  const told = { changed: 0, refreshing: 0, moving: 0, admitted: 0 };
  const session = createSession({
    describe: (resp: EngineFailed) => "error: " + (resp.code || resp.error),
    changed: () => told.changed++,
    refreshing: () => told.refreshing++,
    moving: () => told.moving++,
    admitted: () => told.admitted++,
  });
  const created = await session.open(await engine(), diagramConfig(VENDING));
  assert.ok(created.ok, created.ok ? "" : created.error);
  await session.refresh();
  return { session, told };
}

// Steps taken in turn, the first slower than the second and failing or
// not: the second starts once the first is done, and the first's caller
// is told what it did.
for (const [name, fails] of [
  ["done", false],
  ["failed", true],
] as [string, boolean][]) {
  test("a step taken in turn starts once the step asked before it has " + name, async () => {
    // Setup
    const inTurn = createTurns();
    const told: string[] = [];
    const step = (name: string, ms: number, fails: boolean) => inTurn(async () => {
      told.push(name + " starts");
      await new Promise((resolve) => setTimeout(resolve, ms));
      told.push(name + " ends");
      if (fails) throw new Error(name + " failed");
    });

    // Execute
    const first = step("first", 20, fails)().then(() => "done", (e: Error) => e.message);
    const second = step("second", 0, false)();

    // Assert
    await second;
    assert.deepEqual(told, ["first starts", "first ends", "second starts", "second ends"]);
    assert.equal(await first, fails ? "first failed" : "done");
  });
}

const eventsOf = (session: Session) => session.state.view!.transitions!.map((tr) => tr.event);
const transition = (session: Session, event: string) => session.state.view!.transitions!.find((tr) => tr.event === event)!;

test("a session opened asks the values to start with", async () => {
  const { session } = await opened();
  assert.equal(session.state.view!.mode, "values");
  assert.equal(session.state.view!.pending!.group.state_id, "vmIdle");
  assert.equal(session.canGoBack(), false);
});

test("the start values are the first entry of the path", async () => {
  const { session } = await opened();
  await session.enterValues(['["cola"]']);
  assert.equal(session.state.view!.mode, "command");
  assert.deepEqual(eventsOf(session), ["showAvailable!availableProducts", "insert?coin"]);
  assert.deepEqual(session.state.entries, [{ kind: "initial", parent: null, path: { initial: '[["cola"]]', steps: [] } }]);
  assert.equal(session.state.current, 0);
});

test("choosing a transition tells of the move and awaits the values it leads to", async () => {
  const { session, told } = await opened();
  await session.enterValues(['["cola"]']);
  await session.choose(transition(session, "insert?coin"));
  assert.equal(told.moving, 1);
  assert.equal(session.state.view!.mode, "values");
  assert.equal(session.state.choice!.src, "vmIdle");
});

test("the path to the current entry is the file csdfrepl -replay walks", async () => {
  const { session } = await opened();
  await session.enterValues(['["cola"]']);
  await session.choose(transition(session, "insert?coin"));
  await session.enterValues(['["cola"]', '["c1"]']);
  assert.deepEqual(JSON.parse(session.pathReport()), {
    paths: [{
      trace: ["insert?coin"],
      replay: { initial: [["cola"]], steps: [{ event: "insert?coin", src: "vmIdle", dst: "vmCoinsInserted", drawn: [{ file: "vending_machine.puml", line: lineOf(VENDING, "vmIdle --> vmCoinsInserted") }], values: [["cola"], ["c1"]] }] },
    }],
  });
});

// When going back is asked: after the values of the step are taken, or
// while the engine is still taking them.
for (const [when, enter] of [
  ["after the values of the step are taken", async (session: Session, texts: string[]) => { await session.enterValues(texts); }],
  ["while the values of the step are being taken", async (session: Session, texts: string[]) => { void session.enterValues(texts); }],
] as [string, (session: Session, texts: string[]) => Promise<void>][]) {
  test("going back " + when + " jumps to the entry before, which the path then ends at", async () => {
    // Setup
    const { session } = await opened();
    await session.enterValues(['["cola"]']);
    await session.choose(transition(session, "insert?coin"));

    // Execute
    await enter(session, ['["cola"]', '["c1"]']);
    await session.goBack();

    // Assert
    assert.equal(session.state.view!.state!.state_id, "vmIdle");
    assert.deepEqual(session.chainOf(session.state.current), [2]);
    assert.equal(session.originOf(session.state.current), 0);
    assert.equal(session.canGoToStart(), false);
  });
}

test("values the engine refuses are kept as the error, told as a change", async () => {
  const { session, told } = await opened();
  const before = told.changed;
  await session.enterValues(["[1"]);
  assert.match(session.state.error!, /^error: /);
  assert.equal(told.changed, before + 1);
  assert.equal(session.state.view!.mode, "values");
});

test("a session of a diagram whose page suggests values names the checker it suggests with", async () => {
  const sent: EngineRequest[] = [];
  const transport = { send: async (req: EngineRequest) => { sent.push(req); return { ok: false, error: "no engine" }; } } as Transport;
  const session = createSession(silent);
  const checker = { checks: "c.py", evaluator_module: "csdfbmc.python_glue c.py" };
  await session.open(transport, { ...diagramConfig(VENDING), python: { checker } as PythonConfig });
  assert.deepEqual(sent[0].checker, checker);
});

test("a session of a diagram whose page suggests nothing names no checker", async () => {
  const sent: EngineRequest[] = [];
  const transport = { send: async (req: EngineRequest) => { sent.push(req); return { ok: false, error: "no engine" }; } } as Transport;
  const session = createSession(silent);
  await session.open(transport, diagramConfig(VENDING));
  assert.equal(sent[0].checker, undefined);
});

test("the checker is asked first of the transitions the user is shown, then of the rest in their order", async () => {
  // Setup
  const asked: (number | undefined)[] = [];
  const real = await engine();
  const transport = {
    send: async (request: EngineRequest) => {
      if (request.command !== "suggest") return real.send(request);
      asked.push(request.index);
      return { ok: true, data: { suggestions: [] } };
    },
  } as Transport;
  const session = createSession(silent);
  assert.ok((await session.open(transport, diagramConfig(VENDING))).ok);
  session.state.suggesting = true;
  await session.refresh();
  await session.enterValues(['["cola"]']);

  // Execute
  session.askFirst([transition(session, "insert?coin")]);
  await waitFor(() => asked.length === 2, "both transitions asked of");

  // Assert
  assert.deepEqual(asked, [transition(session, "insert?coin").index, transition(session, "showAvailable!availableProducts").index]);
});

// The transition the checker is asked of next, by the answers and the
// transitions shown, of a view of three transitions 0, 1 and 2.
for (const [name, answered, shown, next] of [
  ["none shown: the first not answered for", [], [], 0],
  ["none shown, the first answered for: the next in order", [0], [], 1],
  ["one shown: it", [], [2], 2],
  ["two shown: the latest shown", [], [1, 2], 1],
  ["the latest shown answered for: the one shown before", [1], [1, 2], 2],
  ["every one shown answered for: the first not answered for", [1, 2], [1, 2], 0],
  ["every one answered for: none", [0, 1, 2], [2], undefined],
] as [string, number[], number[], number | undefined][]) {
  test("the transition asked of next, " + name, () => {
    // Setup
    const s = { state_id: "s" } as EngineState;
    const v = { state: s, transitions: [0, 1, 2].map((index) => ({ index })) } as View;
    const admits = new Map(answered.map((i): [string, Admits] => [admitsKey(s, i), "none"]));

    // Execute
    const tr = nextToAsk(v, admits, shown.map((i) => admitsKey(s, i)));

    // Assert
    assert.equal(tr && tr.index, next);
  });
}
