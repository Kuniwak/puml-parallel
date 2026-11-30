// What an animator lets the page around it do: the API createRepl answers,
// which a tutorial drives the animator through. The page csdfreplweb
// writes keeps its animator in window.csdfrepl.
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const { pageOf, open, closeAll, waitFor } = require("./harness.js");

test.afterEach(closeAll);

const VENDING = ["examples/valid/vending_machine.puml", "vending_machine.svg"];

// opened is the animator of the page of the diagram, once it can be
// driven.
async function opened(file = VENDING[0], svg = VENDING[1]) {
  const w = open(pageOf(file, svg));
  await waitFor(() => w.csdfrepl, "the animator", { window: w });
  await w.csdfrepl.ready;
  return { w, repl: w.csdfrepl, doc: w.document };
}

test("ready resolves once the session has started", async () => {
  const { repl } = await opened();
  assert.equal(repl.view().mode, "values");
  assert.equal(repl.view().pending.group.state_id, "vmIdle");
});

test("a listener of changed is told the view after every change", async () => {
  const { repl, doc } = await opened();
  const told = [];
  repl.on("changed", (change) => told.push(change.view.mode));
  doc.getElementById("tab-details").click();
  doc.getElementById("value-0").value = '["cola"]';
  doc.querySelector("#controls form button[type=submit]").click();
  await waitFor(() => told.length > 0, "a change");
  assert.deepEqual(told, ["command"]);
});
