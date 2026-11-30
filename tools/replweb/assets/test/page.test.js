// The page csdfreplweb writes, opened as a tester opens it: these tests
// pin what the page shows and does through its elements alone.
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const { pageOf, open, closeAll, waitFor } = require("./harness.js");

test.afterEach(closeAll);

// settle lets the page finish what a click started: its requests to the
// engine are answered within a few turns of the event loop.
const settle = () => new Promise((resolve) => setTimeout(resolve, 30));

// Page is an opened page, read and clicked through its elements.
class Page {
  static async open(file, svg, options = {}) {
    const page = new Page(open(pageOf(file, svg, options.args), options));
    await waitFor(() => page.doc.querySelector("#controls .tabs"), "the page to start");
    return page;
  }

  constructor(window) {
    this.window = window;
    this.doc = window.document;
  }

  byId(id) { return this.doc.getElementById(id); }

  labels() { return [...this.doc.querySelectorAll("#controls label")].map((l) => l.firstChild.textContent); }

  choices() { return [...this.doc.querySelectorAll("#controls button.choice")]; }

  choice(event) {
    const found = this.choices().find((b) => b.querySelector(".event-channel").textContent === event);
    assert.ok(found, "no choice of the event " + event + " among " + this.choices().map((b) => b.textContent));
    return found;
  }

  // marked are the qualified names of the entities of the drawing marked
  // with the class mark.
  marked(mark) { return [...this.doc.querySelectorAll("#diagram g.entity." + mark)].map((n) => n.getAttribute("data-qualified-name")); }

  markedLinks(mark) { return this.doc.querySelectorAll("#diagram g.link." + mark).length; }

  historyHeads() { return [...this.doc.querySelectorAll("#history > li .history-head")].map((h) => h.textContent); }

  async click(node) { node.click(); await settle(); }

  async details() { await this.click(this.byId("tab-details")); }

  // enter types texts into the boxes of the value form and continues.
  async enter(...texts) {
    texts.forEach((text, i) => { this.byId("value-" + i).value = text; });
    await this.click(this.doc.querySelector("#controls form button[type=submit]"));
  }
}

const VENDING = ["examples/valid/vending_machine.puml", "vending_machine.svg"];

test("the page starts by asking the values to start with", async () => {
  const page = await Page.open(...VENDING);
  await page.details();
  assert.deepEqual(page.labels(), ["availableProducts"]);
  assert.deepEqual(page.historyHeads(), ["StartstatevmIdlechoosing its values"]);
});

test("the choose tab says values cannot be clicked without a checker", async () => {
  const page = await Page.open(...VENDING);
  assert.match(page.byId("controls").textContent, /cannot suggest values/);
});

test("the start values lead to the events out of the start state, marked on the drawing", async () => {
  const page = await Page.open(...VENDING);
  await page.details();
  await page.enter('["cola"]');
  assert.deepEqual(page.choices().map((b) => b.querySelector(".event-channel").textContent), ["showAvailable", "insert"]);
  assert.deepEqual(page.marked("csdf-current"), ["vmIdle"]);
  assert.equal(page.markedLinks("csdf-choosable"), 2);
  assert.deepEqual(page.historyHeads(), ["StartstatevmIdleYou are here"]);
});

test("a transition chosen asks the values of the state it goes to", async () => {
  const page = await Page.open(...VENDING);
  await page.details();
  await page.enter('["cola"]');
  await page.click(page.choice("insert"));
  assert.deepEqual(page.labels(), ["availableProducts", "coins"]);
  assert.deepEqual(page.marked("csdf-pending"), ["vmCoinsInserted"]);
  await page.enter('["cola"]', '["c1"]');
  assert.deepEqual(page.marked("csdf-current"), ["vmCoinsInserted"]);
  assert.deepEqual(page.historyHeads(), ["StartstatevmIdle", "#1eventinsert?coin→ statevmCoinsInsertedYou are here"]);
  assert.deepEqual(page.choices().map((b) => b.querySelector(".event-channel").textContent), ["showPurchasable"]);
});

test("back goes to the state before the last step, and to the start from further on", async () => {
  const page = await Page.open(...VENDING);
  await page.details();
  await page.enter('["cola"]');
  await page.click(page.choice("insert"));
  await page.enter('["cola"]', '["c1"]');
  await page.click(page.choice("showPurchasable"));
  await page.enter('["cola"]', '["c1"]');
  await page.click(page.byId("back"));
  assert.deepEqual(page.marked("csdf-current"), ["vmCoinsInserted"]);
  await page.click(page.byId("to-start"));
  assert.deepEqual(page.marked("csdf-current"), ["vmIdle"]);
  assert.equal(page.byId("to-start").disabled, true);
});

test("choosing something else drops the transition chosen", async () => {
  const page = await Page.open(...VENDING);
  await page.details();
  await page.enter('["cola"]');
  await page.click(page.choice("insert"));
  await page.click([...page.doc.querySelectorAll("#controls button")].find((b) => b.textContent === "Choose something else"));
  assert.deepEqual(page.marked("csdf-current"), ["vmIdle"]);
  assert.equal(page.choices().length, 2);
});

test("clicking a step of the history jumps back to it", async () => {
  const page = await Page.open(...VENDING);
  await page.details();
  await page.enter('["cola"]');
  await page.click(page.choice("insert"));
  await page.enter('["cola"]', '["c1"]');
  await page.click(page.doc.querySelector("#history > li"));
  assert.deepEqual(page.marked("csdf-current"), ["vmIdle"]);
  assert.deepEqual(page.marked("csdf-visited-state"), ["vmIdle", "vmCoinsInserted"]);
});

test("values that are not JSON are refused, naming the box", async () => {
  const page = await Page.open(...VENDING);
  await page.details();
  await page.enter("[cola");
  assert.match(page.doc.querySelector("#controls .error").textContent, /“availableProducts” cannot be read as a value/);
});

test("a link asking for Japanese shows the page in Japanese", async () => {
  const page = await Page.open(...VENDING, { url: "http://localhost/page.html?lang=ja" });
  assert.equal(page.doc.documentElement.lang, "ja");
  assert.equal(page.byId("back").textContent, "一つ戻る");
});

test("choosing a language shows the page in it", async () => {
  const page = await Page.open(...VENDING);
  const select = page.byId("language");
  select.value = "ja";
  select.dispatchEvent(new page.window.Event("change"));
  assert.equal(page.byId("back").textContent, "一つ戻る");
});

test("a promoted diagram offers its blocks and groups the transitions by family", async () => {
  const page = await Page.open("examples/promote/OPENCLOSE.puml", "OPENCLOSE.svg");
  const select = page.byId("view-block");
  assert.equal(select.hidden, false);
  assert.deepEqual([...select.options].map((o) => o.value), ["", "users"]);
  await page.details();
  await page.enter("{}");
  assert.deepEqual([...page.doc.querySelectorAll("#controls .groups > details.group > summary")].map((s) => s.firstChild.textContent), ["users"]);
});
