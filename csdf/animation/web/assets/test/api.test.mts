// What an animator lets the page around it do: the API createRepl answers,
// which a tutorial drives the animator through. The page csdfreplweb
// writes keeps its animator in window.csdfrepl.
import { test } from "node:test";
import assert from "node:assert/strict";
import { pageOf, open, closeAll, waitFor, drawn, one, all } from "./harness.mts";

test.afterEach(closeAll);

const VENDING: [string, string] = ["examples/csdfparallel/vending_machine.puml", drawn("examples/csdfparallel/vending_machine.puml")];

// opened is the animator of the page of the diagram, once it can be
// driven.
async function opened(file = VENDING[0], svg = VENDING[1]) {
  const w = open(pageOf(file, svg));
  await waitFor(() => w.csdfrepl, "the animator", { window: w });
  await w.csdfrepl.ready;
  return { w, repl: w.csdfrepl, doc: w.document };
}

test("ready resolves once the session has started", async () => {
  // Execute
  const { repl } = await opened();

  // Assert
  assert.equal(repl.view()!.mode, "values");
  assert.equal(repl.view()!.pending!.group.state_id, "vmIdle");
});

test("a listener of changed is told the view after every change", async () => {
  // Setup
  const { repl, doc } = await opened();
  const told: string[] = [];
  repl.on("changed", (change) => told.push((change as { view: View }).view.mode));
  doc.getElementById("tab-details")!.click();
  (doc.getElementById("value-0") as HTMLInputElement).value = '["cola"]';

  // Execute
  one(doc, "[data-part=controls] form button[type=submit]").click();
  await waitFor(() => told.length > 0, "a change");

  // Assert
  assert.deepEqual(told, ["command"]);
});

test("enter takes the values to start with", async () => {
  // Setup
  const { repl, doc } = await opened();

  // Execute
  await repl.enter([["cola"]]);

  // Assert
  assert.equal(repl.view()!.mode, "command");
  assert.equal(one(doc, "[data-part=diagram] g.entity.csdf-current").getAttribute("data-qualified-name"), "vmIdle");
});

test("choose takes the transition of the event named by its channel", async () => {
  // Setup
  const { repl } = await opened();
  await repl.enter([["cola"]]);

  // Execute
  await repl.choose({ event: "insert" });

  // Assert
  assert.equal(repl.view()!.pending!.group.state_id, "vmCoinsInserted");
});

test("choose takes the transition of the event named as written", async () => {
  // Setup
  const { repl } = await opened();
  await repl.enter([["cola"]]);
  await repl.choose({ event: "insert" });
  await repl.enter([["cola"], ["c1"]]);

  // Execute
  await repl.choose({ event: "showPurchasable?purchasableProducts" });

  // Assert
  assert.equal(repl.view()!.pending!.group.state_id, "vmWaitingChoosing");
});

test("choose refuses an event no transition out of the current state takes, naming those that do", async () => {
  // Setup
  const { repl } = await opened();
  await repl.enter([["cola"]]);

  // Execute, Assert
  await assert.rejects(repl.choose({ event: "drop" }), {
    message: 'no transition of the event "drop" leads out of vmIdle: showAvailable!availableProducts, insert?coin',
  });
});

test("choose refuses a transition from a state the animator is not in", async () => {
  // Setup
  const { repl } = await opened();
  await repl.enter([["cola"]]);

  // Execute, Assert
  await assert.rejects(repl.choose({ event: "insert", src: "vmWaitingChoosing" }), {
    message: 'the animator is in vmIdle, not vmWaitingChoosing',
  });
});

const CHOICE: [string, string] = ["csdf/animation/web/testdata/choice.puml", drawn("csdf/animation/web/testdata/choice.puml")];

test("choose tells transitions of the same event apart by where they go", async () => {
  // Setup
  const { repl } = await opened(...CHOICE);
  await repl.enter([]);
  await repl.choose({ event: "coin" });
  await repl.enter([]);

  // Execute
  await repl.choose({ event: "tau", dst: "coffee" });
  await repl.enter([]);

  // Assert
  assert.equal(repl.view()!.state!.state_id, "coffee");
});

test("choose refuses an event of more than one transition unless told where it goes", async () => {
  // Setup
  const { repl } = await opened(...CHOICE);
  await repl.enter([]);
  await repl.choose({ event: "coin" });
  await repl.enter([]);

  // Execute, Assert
  await assert.rejects(repl.choose({ event: "tau" }), {
    message: 'more than one transition of the event "tau" leads out of paid: give dst, one of tea, coffee',
  });
});

test("choose refuses while the animator awaits values", async () => {
  // Setup
  const { repl } = await opened();

  // Execute, Assert
  await assert.rejects(repl.choose({ event: "insert" }), { message: "the animator awaits the values of vmIdle: enter them first" });
});

test("back goes back one step along the path as its button does", async () => {
  // Setup
  const { repl } = await opened();
  await repl.enter([["cola"]]);
  await repl.choose({ event: "insert" });
  await repl.enter([["cola"], ["c1"]]);
  await repl.choose({ event: "showPurchasable" });
  await repl.enter([["cola"], ["c1"]]);

  // Execute
  await repl.back();

  // Assert
  assert.equal(repl.view()!.state!.state_id, "vmCoinsInserted");
});

test("toStart goes back to the start of the path as its button does", async () => {
  // Setup
  const { repl } = await opened();
  await repl.enter([["cola"]]);
  await repl.choose({ event: "insert" });
  await repl.enter([["cola"], ["c1"]]);
  await repl.choose({ event: "showPurchasable" });
  await repl.enter([["cola"], ["c1"]]);
  await repl.back();

  // Execute
  await repl.toStart();

  // Assert
  assert.equal(repl.view()!.state!.state_id, "vmIdle");
});

test("reset starts the session again, with no path", async () => {
  // Setup
  const { repl, doc } = await opened();
  await repl.enter([["cola"]]);
  await repl.choose({ event: "insert" });
  await repl.enter([["cola"], ["c1"]]);

  // Execute
  await repl.reset();

  // Assert
  assert.equal(repl.view()!.mode, "values");
  assert.equal(repl.view()!.pending!.group.state_id, "vmIdle");
  assert.equal(doc.querySelectorAll("[data-part=diagram] .csdf-visited, [data-part=diagram] .csdf-visited-state").length, 0);
  assert.equal(doc.querySelectorAll("[data-part=history] > li:not(.pending)").length, 0);
});

test("setUI hides the parts named", async () => {
  // Setup
  const { repl, doc } = await opened();

  // Execute
  repl.setUI({ hide: ["history", "save", "zoom", "tabs", "views"] });
  await repl.enter([["cola"]]);

  // Assert
  assert.equal(one(doc, '[data-part=history-pane]').hidden, true);
  assert.equal(one(doc, '[data-part=save]').hidden, true);
  assert.equal(one(doc, '[data-part=zoom-in]').hidden, true);
  assert.equal(doc.querySelector("[data-part=controls] .tabs"), null);
  assert.equal(one(doc, '[data-part=views]').hidden, true);
  assert.equal(one(doc, '[data-part=back]').hidden, false);
});

test("setUI shows the parts hidden again when they are no longer named", async () => {
  // Setup
  const { repl, doc } = await opened();
  repl.setUI({ hide: ["history", "save", "zoom", "tabs", "views"] });
  await repl.enter([["cola"]]);

  // Execute
  repl.setUI({});

  // Assert
  assert.equal(one(doc, '[data-part=history-pane]').hidden, false);
  assert.ok(doc.querySelector("[data-part=controls] .tabs"));
});

test("setUI disables the parts named, whatever the session allows", async () => {
  // Setup
  const { repl, doc } = await opened();
  await repl.enter([["cola"]]);
  await repl.choose({ event: "insert" });
  await repl.enter([["cola"], ["c1"]]);

  // Execute
  repl.setUI({ disable: ["back", "controls", "diagram"] });

  // Assert
  assert.equal(one<HTMLInputElement>(doc, '[data-part=back]').disabled, true);
  assert.equal(one(doc, '[data-part=controls]').hasAttribute("inert"), true);
});

test("a diagram setUI disables takes no transition clicked", async () => {
  // Setup
  const { repl, doc } = await opened();
  await repl.enter([["cola"]]);
  await repl.choose({ event: "insert" });
  await repl.enter([["cola"], ["c1"]]);
  repl.setUI({ disable: ["back", "controls", "diagram"] });

  // Execute
  one(doc, "[data-part=diagram] g.link.csdf-choosable").dispatchEvent(new doc.defaultView!.MouseEvent("click", { bubbles: true }));
  await new Promise((resolve) => setTimeout(resolve, 30));

  // Assert
  assert.equal(repl.view()!.mode, "command");
});

test("setUI enables the parts disabled again when they are no longer named", async () => {
  // Setup
  const { repl, doc } = await opened();
  await repl.enter([["cola"]]);
  await repl.choose({ event: "insert" });
  await repl.enter([["cola"], ["c1"]]);
  repl.setUI({ disable: ["back", "controls", "diagram"] });

  // Execute
  repl.setUI({});

  // Assert
  assert.equal(one<HTMLInputElement>(doc, '[data-part=back]').disabled, false);
  assert.equal(one(doc, '[data-part=controls]').hasAttribute("inert"), false);
});

test("setUI refuses a part it does not know, naming those it does", () => {
  // Execute, Assert
  return opened().then(({ repl }) => assert.throws(() => repl.setUI({ hide: ["histroy"] }), {
    message: 'no part "histroy" to hide: history, back, toStart, save, zoom, showCurrent, blocks, legend, controls, tabs, diagram, views',
  }));
});

// emphasized are the qualified names of the entities, and the number of
// the links, the drawing emphasizes.
function emphasized(doc: Document) {
  return {
    states: all(doc, "[data-part=diagram] g.entity.csdf-emphasis").map((n) => n.getAttribute("data-qualified-name")),
    links: doc.querySelectorAll("[data-part=diagram] g.link.csdf-emphasis").length,
  };
}

test("emphasize marks the states and edges named", async () => {
  // Setup
  const { repl, doc } = await opened();

  // Execute
  repl.emphasize({ states: ["vmDropping"], edges: [{ src: "vmIdle", event: "insert" }] });

  // Assert
  assert.deepEqual(emphasized(doc), { states: ["vmDropping"], links: 1 });
});

test("the states and edges emphasize marks stay marked as the session goes on", async () => {
  // Setup
  const { repl, doc } = await opened();
  repl.emphasize({ states: ["vmDropping"], edges: [{ src: "vmIdle", event: "insert" }] });

  // Execute
  await repl.enter([["cola"]]);

  // Assert
  assert.deepEqual(emphasized(doc), { states: ["vmDropping"], links: 1 });
});

test("emphasize naming nothing unmarks what it marked", async () => {
  // Setup
  const { repl, doc } = await opened();
  repl.emphasize({ states: ["vmDropping"], edges: [{ src: "vmIdle", event: "insert" }] });
  await repl.enter([["cola"]]);

  // Execute
  repl.emphasize({});

  // Assert
  assert.deepEqual(emphasized(doc), { states: [], links: 0 });
});

test("emphasize refuses a state the diagram does not have, naming those it does", async () => {
  // Setup
  const { repl } = await opened();
  repl.emphasize({ states: ["vmIdle"] });

  // Execute, Assert
  assert.throws(() => repl.emphasize({ states: ["vmBroken"] }), { message: /^no state "vmBroken": vmIdle, / });
});

test("emphasize keeps what it marked when it refuses a state the diagram does not have", async () => {
  // Setup
  const { repl, doc } = await opened();
  repl.emphasize({ states: ["vmIdle"] });

  // Execute
  assert.throws(() => repl.emphasize({ states: ["vmBroken"] }));

  // Assert
  assert.deepEqual(emphasized(doc).states, ["vmIdle"]);
});

test("emphasize marks the local states and edges of a promotion", async () => {
  // Setup
  const { repl, doc } = await opened("examples/csdfpromote/OPENCLOSE.puml", drawn("examples/csdfpromote/OPENCLOSE.puml"));

  // Execute
  repl.emphasize({ states: [{ map: "users", state: "usrOpened" }], edges: [{ map: "users", src: "usrClosed", event: "OPEN" }] });

  // Assert
  assert.deepEqual(emphasized(doc), { states: ["running.runningUsers.usrOpened"], links: 1 });
});

test("focus on a local state shows the block of its family", async () => {
  // Setup
  const { repl, doc } = await opened("examples/csdfpromote/OPENCLOSE.puml", drawn("examples/csdfpromote/OPENCLOSE.puml"));

  // Execute
  repl.focus({ states: [{ map: "users", state: "usrOpened" }] });

  // Assert
  assert.equal(one<HTMLInputElement>(doc, '[data-part=view-block]').value, "users");
});

test("focus on a state of no family shows no block", async () => {
  // Setup
  const { repl, doc } = await opened("examples/csdfpromote/OPENCLOSE.puml", drawn("examples/csdfpromote/OPENCLOSE.puml"));
  repl.focus({ states: [{ map: "users", state: "usrOpened" }] });

  // Execute
  repl.focus({ states: ["running"] });

  // Assert
  assert.equal(one<HTMLInputElement>(doc, '[data-part=view-block]').value, "");
});
