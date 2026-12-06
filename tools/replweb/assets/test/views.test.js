// The views of the diagram pane: the drawing, the source of the diagram and
// its transition table, each marked with where the session is.
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const { pageOf, open, closeAll, waitFor, lineOf, drawn, ROOT } = require("./harness.mts");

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
function linesMarked(doc, mark, i = 0) {
  const file = doc.querySelectorAll('[data-part=source] .source-file')[i];
  return [...file.querySelectorAll(".source-line." + mark)].map((l) => Number(l.dataset.line));
}

test("the drawing is shown first, the other views hidden", async () => {
  const { doc } = await opened();
  assert.equal(doc.querySelector('[data-part=diagram]').hidden, false);
  assert.equal(doc.querySelector('[data-part=source]').hidden, true);
  assert.equal(doc.querySelector('[data-part=table]').hidden, true);
  assert.deepEqual([...doc.querySelectorAll('[data-part=views] button')].map((b) => b.textContent), ["Drawing", "Source", "Table"]);
});

test("the source shows every line of the diagram, numbered", async () => {
  const { repl, doc } = await opened();
  repl.setView("source");
  assert.equal(doc.querySelector('[data-part=diagram]').hidden, true);
  const lines = [...doc.querySelectorAll('[data-part=source] .source-line')];
  const want = fs.readFileSync(path.join(ROOT, VENDING), "utf8").replace(/\n$/, "").split("\n");
  assert.deepEqual(lines.map((l) => l.querySelector(".line-number").textContent), want.map((_, i) => String(i + 1)));
  assert.deepEqual(lines.map((l) => l.querySelector(".line-text").textContent), want);
});

test("the source marks the lines of the current state and of what can happen next", async () => {
  const { repl, doc } = await opened();
  await repl.enter([["cola"]]);
  repl.setView("source");
  assert.deepEqual(linesMarked(doc, "csdf-current"), [lineOf(VENDING, 'state "vmIdle"'), lineOf(VENDING, "vmIdle :")]);
  assert.deepEqual(linesMarked(doc, "csdf-choosable"), [lineOf(VENDING, "vmIdle --> vmIdle"), lineOf(VENDING, "vmIdle --> vmCoinsInserted")]);
});

test("the source marks the lines of what is emphasized", async () => {
  const { repl, doc } = await opened();
  repl.setView("source");
  repl.emphasize({ states: ["vmDropping"], edges: [{ src: "vmDropping", event: "drop" }] });
  assert.deepEqual(linesMarked(doc, "csdf-emphasis"), [
    lineOf(VENDING, 'state "vmDropping"'), lineOf(VENDING, "vmDropping : availableProducts"),
    lineOf(VENDING, "vmDropping : dispensing"), lineOf(VENDING, "vmDropping --> vmIdle"),
  ]);
});

test("the source of a promotion marks the local states holding instances in the file of their family", async () => {
  const { repl, doc } = await opened("examples/csdfpromote/OPENCLOSE.puml", drawn("examples/csdfpromote/OPENCLOSE.puml"));
  await repl.enter([{}]);
  repl.setView("source");
  assert.equal(doc.querySelectorAll('[data-part=source] .source-file h3')[1].textContent, "local/USER.puml");
  await repl.choose({ event: "JOIN" });
  await repl.enter([{ u1: { at: "usrClosed", fields: {} } }]);
  assert.deepEqual(linesMarked(doc, "csdf-occupied", 1), [lineOf(USER, 'state "閉"')]);
  assert.deepEqual(linesMarked(doc, "csdf-choosable", 1), [lineOf(USER, "usrNone --> usrClosed"), lineOf(USER, "usrClosed --> usrOpened")]);
});

test("the table has a row a state, marking the current one and the events it refuses", async () => {
  const { repl, doc } = await opened();
  await repl.enter([["cola"]]);
  repl.setView("table");
  const table = doc.querySelector('[data-part=table] table');
  const rows = [...table.querySelectorAll("tbody tr")];
  assert.equal(rows.length, 4);
  assert.ok(rows[0].classList.contains("csdf-current"));
  assert.equal(rows[0].querySelectorAll("td.refuse").length, 3);
});

test("clicking a view's button shows it", async () => {
  const { doc } = await opened();
  [...doc.querySelectorAll('[data-part=views] button')].find((b) => b.textContent === "Table").click();
  assert.equal(doc.querySelector('[data-part=table]').hidden, false);
  assert.equal(doc.querySelector('[data-part=diagram]').hidden, true);
});

test("a diagram with no table says why", async () => {
  const { repl, doc } = await opened("examples/csdflivelockfree/countdown.puml", drawn("examples/csdflivelockfree/countdown.puml"));
  repl.setView("table");
  assert.match(doc.querySelector('[data-part=table]').textContent, /No table of this diagram:.*tau/);
});

test("setView refuses a view it does not have", async () => {
  const { repl } = await opened();
  assert.throws(() => repl.setView("graph"), { message: 'no view "graph": diagram, source, table' });
});
