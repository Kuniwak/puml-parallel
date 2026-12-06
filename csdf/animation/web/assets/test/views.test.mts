// The views of the diagram pane: the drawing, the source of the diagram and
// its transition table, each marked with where the session is.
import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { pageOf, open, closeAll, waitFor, lineOf, drawn, one, all, ROOT } from "./harness.mts";

const VENDING = "examples/csdfparallel/vending_machine.puml";
const USER = "examples/csdfpromote/local/USER.puml";

test.afterEach(closeAll);

async function opened(file = VENDING, svg = drawn(file)) {
  const w = open(pageOf(file, svg));
  await waitFor(() => w.csdfrepl, "the animator", { window: w });
  await w.csdfrepl.ready;
  return { w, repl: w.csdfrepl, doc: w.document };
}

// linesMarked are the numbers of the lines of the source file i marked
// with the class mark.
function linesMarked(doc: Document, mark: string, i = 0) {
  const file = all(doc, "[data-part=source] .source-file")[i];
  return all(file, ".source-line." + mark).map((l) => Number(l.dataset.line));
}

test("the drawing is shown first, the other views hidden", async () => {
  // Execute
  const { doc } = await opened();

  // Assert
  assert.equal(one(doc, '[data-part=diagram]').hidden, false);
  assert.equal(one(doc, '[data-part=source]').hidden, true);
  assert.equal(one(doc, '[data-part=table]').hidden, true);
  assert.deepEqual(all(doc, '[data-part=views] button').map((b) => b.textContent), ["Drawing", "Source", "Table"]);
});

test("the source shows every line of the diagram, numbered", async () => {
  // Setup
  const { repl, doc } = await opened();

  // Execute
  repl.setView("source");

  // Assert
  assert.equal(one(doc, '[data-part=diagram]').hidden, true);
  const lines = all(doc, '[data-part=source] .source-line');
  const want = fs.readFileSync(path.join(ROOT, VENDING), "utf8").replace(/\n$/, "").split("\n");
  assert.deepEqual(lines.map((l) => one(l, ".line-number").textContent), want.map((_, i) => String(i + 1)));
  assert.deepEqual(lines.map((l) => one(l, ".line-text").textContent), want);
});

test("the source marks the lines of the current state and of what can happen next", async () => {
  // Setup
  const { repl, doc } = await opened();
  await repl.enter([["cola"]]);

  // Execute
  repl.setView("source");

  // Assert
  assert.deepEqual(linesMarked(doc, "csdf-current"), [lineOf(VENDING, 'state "vmIdle"'), lineOf(VENDING, "vmIdle :")]);
  assert.deepEqual(linesMarked(doc, "csdf-choosable"), [lineOf(VENDING, "vmIdle --> vmIdle"), lineOf(VENDING, "vmIdle --> vmCoinsInserted")]);
});

test("the source marks the lines of what is emphasized", async () => {
  // Setup
  const { repl, doc } = await opened();
  repl.setView("source");

  // Execute
  repl.emphasize({ states: ["vmDropping"], edges: [{ src: "vmDropping", event: "drop" }] });

  // Assert
  assert.deepEqual(linesMarked(doc, "csdf-emphasis"), [
    lineOf(VENDING, 'state "vmDropping"'), lineOf(VENDING, "vmDropping : availableProducts"),
    lineOf(VENDING, "vmDropping : dispensing"), lineOf(VENDING, "vmDropping --> vmIdle"),
  ]);
});

test("the source of a promotion shows the file of each family", async () => {
  // Setup
  const { repl, doc } = await opened("examples/csdfpromote/OPENCLOSE.puml", drawn("examples/csdfpromote/OPENCLOSE.puml"));
  await repl.enter([{}]);

  // Execute
  repl.setView("source");

  // Assert
  assert.equal(doc.querySelectorAll('[data-part=source] .source-file h3')[1].textContent, "local/USER.puml");
});

test("the source of a promotion marks the local states holding instances in the file of their family", async () => {
  // Setup
  const { repl, doc } = await opened("examples/csdfpromote/OPENCLOSE.puml", drawn("examples/csdfpromote/OPENCLOSE.puml"));
  await repl.enter([{}]);
  repl.setView("source");

  // Execute
  await repl.choose({ event: "JOIN" });
  await repl.enter([{ u1: { at: "usrClosed", fields: {} } }]);

  // Assert
  assert.deepEqual(linesMarked(doc, "csdf-occupied", 1), [lineOf(USER, 'state "閉"')]);
  assert.deepEqual(linesMarked(doc, "csdf-choosable", 1), [lineOf(USER, "usrNone --> usrClosed"), lineOf(USER, "usrClosed --> usrOpened")]);
});

test("the table has a row a state, marking the current one and the events it refuses", async () => {
  // Setup
  const { repl, doc } = await opened();
  await repl.enter([["cola"]]);

  // Execute
  repl.setView("table");

  // Assert
  const table = one(doc, '[data-part=table] table');
  const rows = all(table, "tbody tr");
  assert.equal(rows.length, 4);
  assert.ok(rows[0].classList.contains("csdf-current"));
  assert.equal(rows[0].querySelectorAll("td.refuse").length, 3);
});

test("clicking a view's button shows it", async () => {
  // Setup
  const { doc } = await opened();

  // Execute
  all(doc, '[data-part=views] button').find((b) => b.textContent === "Table")!.click();

  // Assert
  assert.equal(one(doc, '[data-part=table]').hidden, false);
  assert.equal(one(doc, '[data-part=diagram]').hidden, true);
});

test("a diagram with no table says why", async () => {
  // Setup
  const { repl, doc } = await opened("examples/csdflivelockfree/countdown.puml", drawn("examples/csdflivelockfree/countdown.puml"));

  // Execute
  repl.setView("table");

  // Assert
  assert.match(one(doc, '[data-part=table]').textContent, /No table of this diagram:.*tau/);
});

test("setView refuses a view it does not have", async () => {
  // Setup
  const { repl } = await opened();

  // Execute, Assert
  assert.throws(() => repl.setView("graph"), { message: 'no view "graph": diagram, source, table' });
});
