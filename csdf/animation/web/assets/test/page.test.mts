// The page csdfreplweb writes, opened as a tester opens it: these tests
// pin what the page shows and does through its elements alone.
import { test } from "node:test";
import assert from "node:assert/strict";
import { pageOf, pageConfig, open, closeAll, waitFor, fakeChecker, drawn, one, all, type PageWindow } from "./harness.mts";

test.afterEach(closeAll);

// settle lets the page finish what a click started: its requests to the
// engine are answered within a few turns of the event loop.
const settle = () => new Promise<void>((resolve) => setTimeout(resolve, 30));

// Page is an opened page, read and clicked through its elements.
class Page {
  window: PageWindow;
  doc: Document;

  static async open(file: string, svg: string, options: { args?: string[]; url?: string; beforeParse?: (w: PageWindow) => void } = {}) {
    const page = new Page(open(pageOf(file, svg, options.args), options));
    await waitFor(() => page.started(), "the page to start", { window: page.window });
    return page;
  }

  constructor(window: PageWindow) {
    this.window = window;
    this.doc = window.document;
  }

  // started says whether the page has started, failing when it says it
  // could not.
  started() {
    const failed = this.doc.querySelector("[data-part=controls] > p.error[role=alert]");
    if (failed) throw new Error(failed.textContent);
    return !!this.doc.querySelector("[data-part=controls] .tabs");
  }

  // byId is the element of the ID id, else the part id plays.
  byId(id: string): HTMLElement { return (this.doc.getElementById(id) || this.doc.querySelector<HTMLElement>('[data-part="' + id + '"]'))!; }

  labels() { return all(this.doc, "[data-part=controls] label").map((l) => l.firstChild!.textContent); }

  choices() { return all(this.doc, "[data-part=controls] button.choice") as HTMLButtonElement[]; }

  choice(event: string) {
    const found = this.choices().find((b) => one(b, ".event-channel").textContent === event);
    assert.ok(found, "no choice of the event " + event + " among " + this.choices().map((b) => b.textContent));
    return found;
  }

  // marked are the qualified names of the entities of the drawing marked
  // with the class mark.
  marked(mark: string) { return all(this.doc, "[data-part=diagram] g.entity." + mark).map((n) => n.getAttribute("data-qualified-name")); }

  markedLinks(mark: string) { return this.doc.querySelectorAll("[data-part=diagram] g.link." + mark).length; }

  historyHeads() { return all(this.doc, "[data-part=history] > li .history-head").map((h) => h.textContent); }

  async click(node: HTMLElement) { node.click(); await settle(); }

  // until waits for what ok says the page shows: the engine answers a
  // click in its own time, which a loaded machine stretches.
  async until(ok: () => unknown, what: string) { await waitFor(ok, what, { window: this.window }); }

  // ready waits for the transitions out of the current state.
  async ready(n: number) { await this.until(() => this.choices().length === n, n + " transitions to choose"); }

  // asking waits for the boxes of the values labelled names.
  async asking(...names: string[]) { await this.until(() => this.labels().join() === names.join(), "the boxes of " + names.join(", ")); }

  // offering waits for a transition of the event to choose.
  async offering(event: string) { await this.until(() => this.choices().some((b) => one(b, ".event-channel").textContent === event), "the transition " + event); }

  // at waits for the current state to be state.
  async at(state: string) { await this.until(() => this.marked("csdf-current").join() === state, "the current state " + state); }

  async details() { await this.click(this.byId("tab-details")); }

  // insertCoin, on a page of the vending machine or of its formal twin,
  // starts with cola in the machine, in the details tab, and chooses to
  // insert a coin, waiting for the boxes of the values it leads to.
  async insertCoin() {
    await this.details();
    await this.enter('["cola"]');
    await this.ready(2);
    await this.click(this.choice("insert"));
    await this.asking("availableProducts", "coins");
  }

  // enter types texts into the boxes of the value form and continues: into
  // a box of text, or as JSON into the editor of a known shape.
  async enter(...texts: string[]) {
    this.submit(...texts);
    await settle();
  }

  // submit is enter without letting the page finish what it starts.
  submit(...texts: string[]) {
    texts.forEach((text, i) => {
      const box = this.byId("value-" + i);
      if (box.matches("input")) { (box as HTMLInputElement).value = text; return; }
      const json = one<HTMLTextAreaElement>(box, "textarea.json-text");
      json.value = text;
      json.dispatchEvent(new this.window.Event("input"));
    });
    one(this.doc, "[data-part=controls] form button[type=submit]").click();
  }
}

const VENDING: [string, string] = ["examples/csdfparallel/vending_machine.puml", drawn("examples/csdfparallel/vending_machine.puml")];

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
  await page.ready(2);
  assert.deepEqual(page.choices().map((b) => one(b, ".event-channel").textContent), ["showAvailable", "insert"]);
  assert.deepEqual(page.marked("csdf-current"), ["vmIdle"]);
  assert.equal(page.markedLinks("csdf-choosable"), 2);
  assert.deepEqual(page.historyHeads(), ["StartstatevmIdleYou are here"]);
});

test("a transition chosen asks the values of the state it goes to", async () => {
  const page = await Page.open(...VENDING);
  await page.insertCoin();
  assert.deepEqual(page.labels(), ["availableProducts", "coins"]);
  assert.deepEqual(page.marked("csdf-pending"), ["vmCoinsInserted"]);
  await page.enter('["cola"]', '["c1"]');
  await page.at("vmCoinsInserted");
  assert.deepEqual(page.marked("csdf-current"), ["vmCoinsInserted"]);
  assert.deepEqual(page.historyHeads(), ["StartstatevmIdle", "#1eventinsert?coin→ statevmCoinsInsertedYou are here"]);
  assert.deepEqual(page.choices().map((b) => one(b, ".event-channel").textContent), ["showPurchasable"]);
});

test("back goes to the state before the last step, and to the start from further on", async () => {
  const page = await Page.open(...VENDING);
  await page.insertCoin();
  await page.enter('["cola"]', '["c1"]');
  await page.at("vmCoinsInserted");
  await page.click(page.choice("showPurchasable"));
  await page.asking("availableProducts", "coins");
  await page.enter('["cola"]', '["c1"]');
  await page.click(page.byId("back"));
  await page.at("vmCoinsInserted");
  assert.deepEqual(page.marked("csdf-current"), ["vmCoinsInserted"]);
  await page.click(page.byId("to-start"));
  await page.at("vmIdle");
  assert.deepEqual(page.marked("csdf-current"), ["vmIdle"]);
  assert.equal((page.byId("to-start") as HTMLButtonElement).disabled, true);
});

test("back clicked while the values entered are being taken goes back from the step they take", async () => {
  // Setup
  const page = await Page.open(...VENDING);
  await page.insertCoin();

  // Execute
  // Clicked without settling, so that back is clicked before the engine
  // has taken the values.
  page.submit('["cola"]', '["c1"]');
  await page.click(page.byId("back"));

  // Assert
  await page.at("vmIdle");
  await page.ready(2);
  // The step was taken, then gone back from: its state is visited.
  assert.deepEqual(page.marked("csdf-visited-state"), ["vmIdle", "vmCoinsInserted"]);
  assert.deepEqual(page.historyHeads(), ["StartstatevmIdleYou are here"]);
  assert.equal((page.byId("to-start") as HTMLButtonElement).disabled, true);
});

test("choosing something else drops the transition chosen", async () => {
  const page = await Page.open(...VENDING);
  await page.insertCoin();
  await page.click(all(page.doc, "[data-part=controls] button").find((b) => b.textContent === "Choose something else")!);
  await page.ready(2);
  assert.deepEqual(page.marked("csdf-current"), ["vmIdle"]);
  assert.equal(page.choices().length, 2);
});

test("clicking a step of the history jumps back to it", async () => {
  const page = await Page.open(...VENDING);
  await page.insertCoin();
  await page.enter('["cola"]', '["c1"]');
  await page.at("vmCoinsInserted");
  await page.click(one(page.doc, "[data-part=history] > li"));
  await page.at("vmIdle");
  assert.deepEqual(page.marked("csdf-current"), ["vmIdle"]);
  assert.deepEqual(page.marked("csdf-visited-state"), ["vmIdle", "vmCoinsInserted"]);
});

test("values that are not JSON are refused, naming the box", async () => {
  const page = await Page.open(...VENDING);
  await page.details();
  await page.enter("[cola");
  await page.until(() => page.doc.querySelector("[data-part=controls] .error"), "the error");
  assert.match(one(page.doc, "[data-part=controls] .error").textContent, /“availableProducts” cannot be read as a value/);
});

test("a page written in Japanese shows its words in Japanese, whatever the link or the browser asks", async () => {
  const page = await Page.open(...VENDING, { url: "http://localhost/page.html?lang=en", args: ["-lang", "ja"] });
  assert.equal(page.doc.documentElement.lang, "ja");
  assert.equal(page.byId("back").textContent, "一つ戻る");
  assert.equal(page.doc.querySelector("[data-part=language]"), null);
});

test("a page is written in English unless told otherwise", async () => {
  const page = await Page.open(...VENDING, { url: "http://localhost/page.html?lang=ja" });
  assert.equal(page.doc.documentElement.lang, "en");
  assert.equal(page.byId("back").textContent, "Back");
});

test("the zoom shows its scale, and clicking the scale goes back to the actual size", async () => {
  const page = await Page.open(...VENDING);
  assert.equal(page.byId("zoom-reset").textContent, "100%");
  page.byId("zoom-in").click();
  assert.equal(page.byId("zoom-reset").textContent, "125%");
  page.byId("zoom-reset").click();
  assert.equal(page.byId("zoom-reset").textContent, "100%");
});

test("the source shown, the button that shows where you are is hidden", async () => {
  const page = await Page.open(...VENDING);
  all(page.doc, "[data-part=views] button").find((b) => b.textContent === "Source")!.click();
  assert.equal(page.window.getComputedStyle(page.byId("show-current")).display, "none");
});

test("a promoted diagram offers its blocks and groups the transitions by family", async () => {
  const page = await Page.open("examples/csdfpromote/OPENCLOSE.puml", drawn("examples/csdfpromote/OPENCLOSE.puml"));
  const select = page.byId("view-block") as HTMLSelectElement;
  assert.equal(select.hidden, false);
  assert.deepEqual([...select.options].map((o) => o.value), ["", "users"]);
  await page.details();
  await page.enter("{}");
  await page.until(() => page.doc.querySelector("[data-part=controls] .groups > details.group"), "the groups of transitions");
  assert.deepEqual([...page.doc.querySelectorAll("[data-part=controls] .groups > details.group > summary")].map((s) => s.firstChild!.textContent), ["users"]);
});

// A checker that suggests {} to start with and, 20 ms after it is asked,
// no values after any transition.
const SAYING_NONE = fakeChecker({ initial: [{ params: {}, values: [{}] }], next: [], delayMs: 20, record: () => {} });

test("a group of the list stays as the user left it while the checker refuses its transitions, counting those not refused among all it holds, faint when none is left", async () => {
  // Setup
  const page = await Page.open("examples/csdfpromote/OPENCLOSE.puml", drawn("examples/csdfpromote/OPENCLOSE.puml"), {
    args: ["-checks", "examples/csdfirbmc/printer_formal_defs.py", "-evaluator-module", "csdfbmc.python_glue"], beforeParse: SAYING_NONE,
  });
  await waitFor(() => page.byId("suggestion-0"), "the values to start with", { window: page.window });

  // Execute
  // Clicked without settling, so that the group is taken before the checker
  // has answered for its transitions.
  page.byId("suggestion-0").click();
  const group = () => page.doc.querySelector<HTMLDetailsElement>("[data-part=controls] .groups > details.group");
  await waitFor(() => group(), "the list of transitions", { window: page.window });
  const shown = group()!;
  await waitFor(() => /^0\//.test(one(group()!, "summary .count").textContent!), "every transition refused", { window: page.window });

  // Assert
  assert.equal(shown.isConnected, true);
  assert.match(one(shown, "summary .count").textContent, /^0\/[1-9]\d*$/);
  assert.equal(shown.classList.contains("refused"), true);
});

// What a group of the list and its transitions say, by what the checker
// has answered for them when the list is read.
for (const [name, checker, settled, count, group, button] of [
  ["not yet answered for, they are being checked", { next: [], delayMs: 200 }, false, /^…\/[1-9]\d*$/, ["checking"], { checking: true, blocked: false, busy: "true" }],
  ["refused, the group is faint and they cannot be taken", { next: [] }, true, /^0\/[1-9]\d*$/, ["refused"], { checking: false, blocked: true, busy: null }],
  ["the asking failed, they are counted as not refused", { next: [], nextCode: 2 }, true, /^([1-9]\d*)\/\1$/, [], { checking: false, blocked: false, busy: null }],
] as [string, { next: unknown; delayMs?: number; nextCode?: number }, boolean, RegExp, string[], { checking: boolean; blocked: boolean; busy: string | null }][]) {
  test("a group of the list whose transitions are " + name, async () => {
    // Setup
    const page = await Page.open("examples/csdfpromote/OPENCLOSE.puml", drawn("examples/csdfpromote/OPENCLOSE.puml"), {
      args: ["-checks", "examples/csdfirbmc/printer_formal_defs.py", "-evaluator-module", "csdfbmc.python_glue"],
      beforeParse: fakeChecker({ initial: [{ params: {}, values: [{}] }], record: () => {}, ...checker }),
    });
    await waitFor(() => page.byId("suggestion-0"), "the values to start with", { window: page.window });

    // Execute
    // Clicked without settling, so that a list not yet answered for is read
    // before the checker answers.
    page.byId("suggestion-0").click();
    const box = () => page.doc.querySelector<HTMLDetailsElement>("[data-part=controls] .groups > details.group");
    const counted = () => box() && one(box()!, "summary .count").textContent!;
    await waitFor(() => box() && (!settled || !/^…/.test(counted()!)), "the list of transitions", { window: page.window });

    // Assert
    assert.match(counted()!, count);
    assert.deepEqual(["checking", "refused"].filter((c) => box()!.classList.contains(c)), group);
    const buttons = all(box()!, "button.choice");
    assert.notEqual(buttons.length, 0);
    for (const b of buttons) {
      assert.deepEqual({ checking: b.classList.contains("checking"), blocked: b.classList.contains("blocked"), busy: b.getAttribute("aria-busy") }, button);
    }
  });
}

// A promoted diagram of 21 local edges, one item at each state its edges
// leave but the first: too many transitions for its groups to start open.
const MANY: [string, string] = ["csdf/animation/web/testdata/many.puml", drawn("csdf/animation/web/testdata/many.puml")];
const MANY_START = [{ params: {}, values: [{ i1: { at: "itemB", fields: {} }, i2: { at: "itemC", fields: {} } }] }];

// openedMany is the page of MANY after its start values, asked by
// checker, with its outer group opened by the user, and the inner groups
// it shows, none of them open yet.
async function openedMany(checker: { next: unknown; delayMs?: number; record: (edge: number) => void }) {
  const page = await Page.open(...MANY, {
    args: ["-checks", "examples/csdfirbmc/printer_formal_defs.py", "-evaluator-module", "csdfbmc.python_glue"],
    beforeParse: fakeChecker({ initial: MANY_START, ...checker }),
  });
  await waitFor(() => page.byId("suggestion-0"), "the values to start with", { window: page.window });
  page.byId("suggestion-0").click();
  const outer = () => page.doc.querySelector<HTMLDetailsElement>("[data-part=controls] .groups > details.group");
  await waitFor(() => outer(), "the list of transitions", { window: page.window });
  outer()!.open = true;
  const inner = () => all(outer()!, ":scope > .group-body > details.group") as HTMLDetailsElement[];
  await waitFor(() => inner().length > 0, "the inner groups", { window: page.window });
  return { page, inner: inner() };
}

test("a closed group the user opens while the checker answers says in its summary what its buttons say", async () => {
  // Setup
  const { page, inner } = await openedMany({ next: [], delayMs: 20, record: () => {} });
  assert.equal(inner.length, 21);
  assert.equal(inner.some((g) => g.open), false);
  const group = inner[inner.length - 1];
  const count = () => one(group, ":scope > summary .count").textContent!;
  assert.match(count(), /^…\/1$/);

  // Execute
  group.open = true;
  await waitFor(() => group.querySelector("button.choice"), "the transitions of the group", { window: page.window });

  // Assert
  const agree = () => count().startsWith("…") === one(group, "button.choice").classList.contains("checking");
  for (;;) {
    assert.ok(agree(), count() + " " + one(group, "button.choice").className);
    if (count() === "0/1") break;
    await new Promise((resolve) => setTimeout(resolve, 0));
  }
});

test("a closed group the user opens has its transitions asked of before the others not answered for yet", async () => {
  // Setup
  const asked: number[] = [];
  const { page, inner } = await openedMany({ next: [], delayMs: 20, record: (edge) => asked.push(edge) });
  const group = inner[inner.length - 1];
  const index = () => Number(one(group, "[data-transition]").dataset.transition);
  const before = asked.length;
  assert.ok(before + 1 < inner.length - 1, "too many asked of before the group opens to tell the order: " + before);

  // Execute
  group.open = true;
  await waitFor(() => group.querySelector("[data-transition]"), "the transitions of the group", { window: page.window });
  await waitFor(() => asked.includes(index()), "the group's transition asked of", { window: page.window });

  // Assert
  // The checker may be past choosing what it asks next when the group is
  // opened: then that one comes first.
  assert.ok(asked.indexOf(index()) <= before + 1, "asked " + asked.join(",") + " of " + index() + ", " + before + " asked before");
});

const TWIN: [string, string, { args: string[] }] = ["csdf/bmc/explore/testdata/vending_machine_formal.puml", drawn("csdf/bmc/explore/testdata/vending_machine_formal.puml"), {
  args: ["-evaluator-module", "csdfbmc.python_glue", "-prose", "en=examples/csdfparallel/vending_machine.puml", "-shapes", "csdf/animation/web/testdata/vending_machine_formal.shapes.json"],
}];

test("the clauses of the prose version are shown, the formal ones folded under them", async () => {
  const page = await Page.open(...TWIN);
  await page.details();
  const clauses = one(page.doc, "[data-part=controls] dl.clauses");
  assert.match(clauses.textContent!, /are products initially in the vending machine/);
  const formal = one(page.doc, "[data-part=controls] details.formal");
  assert.equal(one(formal, "summary").textContent, "Formal clause");
  assert.match(formal.textContent!, /INITIAL/);
});

test("a prose clause is shown one conjunct to a line, each after the first led by the word for and", async () => {
  // Setup
  const page = await Page.open(...TWIN);
  await page.details();

  // Execute
  await page.enter('["cola"]');
  await page.ready(2);

  // Assert
  const lines = all(page.choice("insert"), ".marked > .conjunct");
  assert.deepEqual(lines.map((l) => l.textContent), ["coinsafter is the set of coinevent", "andavailableProductsafter is availableProductsbefore"]);
  assert.equal(lines[0].querySelector(".and"), null);
  assert.equal(one(lines[1], ".and").textContent, "and");
});

test("an ∃ of a prose clause is shown by its head, its body's conjuncts indented under it", async () => {
  // Setup
  const page = await Page.open("csdf/animation/web/testdata/exists.puml", drawn("csdf/animation/web/testdata/exists.puml"), { args: ["-prose-evaluator-module", "en=csdfbmc.nl_glue en", "-prose", "en=csdf/animation/web/testdata/exists_prose.puml"] });

  // Execute
  await page.click(one(page.doc, "[data-part=controls] button.go-on"));
  await page.until(() => page.choices().length > 0, "the transitions to choose");
  await page.details();

  // Assert
  const guard = one(page.choice("pick"), ".marked > .conjunct");
  assert.equal(one(guard, ".head").textContent, "for some x of Item,");
  assert.deepEqual(all(guard, ".body > .conjunct").map((l) => l.textContent), ["x is on the shelf", "andx is not taken"]);
});

// The engine's clauses of an edge, each shown a conjunct to a line as the
// glue of the diagram writes them back when the page is built (the Go
// glue's markers here), an ∃ of two conjuncts on one, and no word of the
// page's own for "and" leading a line, as every display tool shows them:
// the guard first, then the rest of the post.
for (const [name, index, lines] of [
  ["guard", 0, ['csdfbuiltin.Exists("Int", ?k, csdfbuiltin.Eq(?k, nbefore) && csdfbuiltin.Ne(?k, csdfbuiltin.Int(0)))', "csdfbuiltin.Ne(nbefore, csdfbuiltin.Int(2))"]],
  ["rest of the post", 1, ['csdfbuiltin.Exists("Int", ?v, csdfbuiltin.Eq(nafter, ?v) && csdfbuiltin.Ne(?v, csdfbuiltin.Int(0)))', "csdfbuiltin.Ne(nafter, csdfbuiltin.Int(2))"]],
] as [string, number, string[]][]) {
  test("the " + name + " of the engine is shown a conjunct to a line as the engine gives them, an ∃ of two conjuncts on one", async () => {
    // Setup
    const page = await Page.open("csdf/animation/web/testdata/exists_formal.puml", drawn("csdf/animation/web/testdata/exists_formal.puml"));
    await page.details();

    // Execute
    await page.enter("1");
    await page.ready(1);

    // Assert
    const clause = all(page.choice("pick"), ".marked")[index];
    assert.deepEqual(all(clause, ":scope > .conjunct").map((l) => l.textContent), lines);
  });
}

test("the engine's clauses folded under the prose version's are shown a conjunct to a line as the engine gives them", async () => {
  // Setup
  const page = await Page.open("csdf/animation/web/testdata/exists_formal.puml", drawn("csdf/animation/web/testdata/exists_formal.puml"), { args: ["-prose-evaluator-module", "en=csdfbmc.nl_glue en", "-prose", "en=csdf/animation/web/testdata/exists_formal_prose.puml"] });
  await page.details();

  // Execute
  await page.enter("1");
  await page.ready(1);

  // Assert
  const guard = one(one(page.choice("pick").closest(".choice-item")!, "details.formal"), "dd");
  assert.deepEqual(all(guard, ".conjunct").map((l) => l.textContent), ['csdfbuiltin.Exists("Int", ?k, csdfbuiltin.Eq(?k, $n) && csdfbuiltin.Ne(?k, csdfbuiltin.Int(0)))', "csdfbuiltin.Ne($n, csdfbuiltin.Int(2))"]);
});

test("a value of a type whose values are known is picked from a list", async () => {
  const page = await Page.open(...TWIN);
  await page.insertCoin();
  await page.enter('["cola"]', "[50]");
  await page.offering("showPurchasable");
  await page.click(page.choice("showPurchasable"));
  await page.asking("availableProducts", "coins");
  await page.enter('["cola"]', "[50]");
  await page.offering("choose");
  await page.click(page.choice("choose"));
  await page.asking("availableProducts", "dispensing");
  assert.deepEqual(page.labels(), ["availableProducts", "dispensing"]);
  const pick = one<HTMLSelectElement>(page.byId("value-1"), "select.leaf");
  assert.deepEqual([...pick.options].map((o) => o.textContent), ["—", "cola", "tea", "water", "Other…"]);
});

const CHOICE: [string, string] = ["csdf/animation/web/testdata/choice.puml", drawn("csdf/animation/web/testdata/choice.puml")];

test("in the choose tab, a state without values is gone into by a click, with no checker", async () => {
  const page = await Page.open(...CHOICE);
  await page.click(one(page.doc, "[data-part=controls] button.go-on"));
  await page.at("ready");
  assert.deepEqual(page.marked("csdf-current"), ["ready"]);
  await page.until(() => page.choices().length > 0, "the transitions out of ready");
  await page.click(page.choice("coin"));
  await page.at("paid");
  assert.deepEqual(page.marked("csdf-current"), ["paid"]);
  assert.deepEqual(page.historyHeads().slice(-1), ["#1eventcoin→ statePaidYou are here"]);
});

// The one test of the page on a drawing PlantUML renders, which the page
// still reads: TestMapSVGMapsEveryEdgeOfThePlantUMLDrawings fails once
// plantuml/choice.svg and choice.puml drift apart.
test("a drawing PlantUML renders marks the current state as the page moves", async () => {
  const page = await Page.open("csdf/animation/web/testdata/choice.puml", "plantuml/choice.svg");
  await page.click(one(page.doc, "[data-part=controls] button.go-on"));
  await page.at("ready");
  assert.deepEqual(page.marked("csdf-current"), ["ready"]);
  await page.until(() => page.choices().length > 0, "the transitions out of ready");
  assert.equal(page.markedLinks("csdf-choosable"), 1);
  await page.click(page.choice("coin"));
  await page.at("paid");
  assert.deepEqual(page.marked("csdf-current"), ["paid"]);
});

test("a transport in the page, running the worker script the page carries, answers the engine", async () => {
  // Setup
  const page = await Page.open(...VENDING);
  const w = page.window;
  const text = (id: string) => w.document.getElementById(id)!.textContent!;
  const config = pageConfig(pageOf(...VENDING));

  // Execute
  const transport = await w.CSDFREPL.workerTransport(w.CSDFREPL.startInThread, { source: text("csdfrepl-worker"), engine: text("csdfrepl-engine") });
  const created = (await transport.send({ command: "session_new", path: config.path, content: config.diagram, lifted: config.lifted })) as EngineResponse<unknown>;

  // Assert
  assert.equal(created.ok, true, created.ok ? "" : created.error);
});

// countRenders counts the times the page draws its whole drawing again,
// each of which puts the pieces of the instances in a new overlay.
function countRenders(page: Page) {
  const counted = { n: 0 };
  const observer = new page.window.MutationObserver((records) => {
    for (const r of records) for (const n of r.removedNodes) if ((n as Element).id === "csdf-overlay") counted.n++;
  });
  observer.observe(one(page.doc, "[data-part=diagram] svg"), { childList: true });
  return counted;
}

// A promoted diagram whose two LOG transitions, of a cycle with either
// receipt, move the receipts by the same local edge, drawn by one link.
const RECEIPTS: [string, string] = ["examples/csdfpromote/RECEIPTS.puml", drawn("examples/csdfpromote/RECEIPTS.puml")];
const RECEIPTS_START = [{ params: {}, values: [{ d1: { at: "cycCounting", fields: { total: 0 } } },
  { r1: { at: "rcvReceived", fields: { qty: 1 } }, r2: { at: "rcvReceived", fields: { qty: 2 } } }] }];
const PYTHON = ["-checks", "examples/csdfirbmc/printer_formal_defs.py", "-evaluator-module", "csdfbmc.python_glue"];
const admitting = (refused: (edge: number) => boolean) => (edge: number) => (refused(edge) ? [] : [{ params: {}, values: [{}] }]);

// The refusals the drawing is checked after: of every transition, of some
// of them, and of one of two transitions sharing a link (edge 0 of
// RECEIPTS: the other, edge 1, still takes the link).
for (const [name, [file, svg], args, start, next] of [
  ["every transition", MANY, PYTHON, MANY_START, []],
  ["some transitions", MANY, PYTHON, MANY_START, admitting((edge) => edge % 2 === 0)],
  ["one of two transitions sharing a link", RECEIPTS, PYTHON, RECEIPTS_START, admitting((edge) => edge === 0)],
] as [string, [string, string], string[], unknown, unknown][]) {
  test("refusing " + name + " unmarks the links on the drawing a full drawing would, without drawing it all again", async () => {
    // Setup
    const page = await Page.open(file, svg, { args, beforeParse: fakeChecker({ initial: start, next, record: () => {} }) });
    await waitFor(() => page.byId("suggestion-0"), "the values to start with", { window: page.window });
    const marked = () => [...page.doc.querySelectorAll("[data-part=diagram] .csdf-choosable")].map((n) => n.id).sort();
    const counts = () => [...page.doc.querySelectorAll("[data-part=controls] summary .count")].map((c) => c.textContent);
    page.byId("suggestion-0").click();
    await waitFor(() => counts().length > 0, "the list of transitions", { window: page.window });
    const renders = countRenders(page);

    // Execute
    await waitFor(() => !counts().some((c) => c.includes("…")), "every transition answered for", { window: page.window });
    const got = marked();

    // Assert
    assert.equal(renders.n, 0);
    page.window.csdfrepl.render();
    const fullDrawing = marked();
    assert.deepEqual(got, fullDrawing);
  });
}
