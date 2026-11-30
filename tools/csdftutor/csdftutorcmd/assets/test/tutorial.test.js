// The page csdftutor writes, opened as a reader opens it.
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const path = require("node:path");
const { tutorialOf, open, closeAll, waitFor, ROOT } = require("../../../../replweb/assets/test/harness.js");
const { runStart } = require("../tutorial.js");

test.afterEach(closeAll);

const SCENARIO = "tools/csdftutor/csdftutorcmd/testdata/scenario.json";
const RENDER = path.join(ROOT, "tools/csdftutor/csdftutorcmd/testdata/render.sh");

const part = (doc, name) => doc.querySelector("[data-part=" + name + "]");

// opened is the tutorial at url, once it has shown the step k (from 0).
async function opened(k = 0, url = "http://localhost/tutorial.html") {
  const w = open(tutorialOf(SCENARIO, RENDER), { url });
  const doc = w.document;
  await shown(w, k);
  return { w, doc };
}

// shown waits until the tutorial has shown the step k.
function shown(w, k) {
  return waitFor(() => part(w.document, "tutorial-stage").dataset.shown === String(k), "the step " + k, { window: w });
}

// animator is the animator shown, and the root of its parts.
function animator(w) {
  const root = [...w.document.querySelectorAll("[data-part=tutorial-stage] > .animator")].find((r) => !r.hidden);
  const [name] = [...w.csdftutor.animators].find(([, a]) => a.root === root);
  return { name, root, repl: w.csdftutor.animators.get(name).repl };
}

test("a row of steps starts at the first step of its chapter showing the same diagram", () => {
  const steps = [
    { chapter: 0, step: { diagram: "a" } }, { chapter: 0, step: { diagram: "a" } }, { chapter: 0, step: { diagram: "b" } },
    { chapter: 1, step: { diagram: "b" } }, { chapter: 1, step: { diagram: "b" } },
  ];
  assert.deepEqual(steps.map((_, k) => runStart(steps, k)), [0, 0, 2, 3, 3]);
});

test("the first step shows its text in the language of the reader, and its animator as it says", async () => {
  const { w, doc } = await opened();
  assert.equal(part(doc, "tutorial-text").querySelector("h1").textContent, "A vending machine");
  const { name, root, repl } = animator(w);
  assert.equal(name, "vm");
  assert.equal(repl.view().state.state_id, "vmIdle");
  assert.equal(root.querySelector("[data-part=save]").hidden, true);
  assert.deepEqual([...root.querySelectorAll("[data-part=diagram] g.entity.csdf-emphasis")].map((n) => n.getAttribute("data-qualified-name")), ["vmIdle"]);
  assert.equal(part(doc, "tutorial-progress").textContent, "1 / 4");
  assert.equal(part(doc, "tutorial-prev").disabled, true);
});

test("a reader asking no language is shown a tutorial written only in Japanese in Japanese, the words around its texts included", async () => {
  const w = open(tutorialOf("tools/csdftutor/csdftutorcmd/testdata/scenario_ja.json", RENDER), { url: "http://localhost/tutorial.html" });
  await shown(w, 0);
  assert.equal(w.document.documentElement.lang, "ja");
  assert.equal(part(w.document, "tutorial-next").textContent, "次へ");
});

test("a text not written in the language of the reader is shown in the source language", async () => {
  const { w, doc } = await opened();
  part(doc, "tutorial-next").click();
  await shown(w, 1);
  assert.equal(part(doc, "tutorial-text").querySelector("h1").textContent, "お金を入れる");
});

test("next walks the actions of the row up to the step, and shows nothing of the step before but what it says", async () => {
  const { w, doc } = await opened();
  part(doc, "tutorial-next").click();
  await shown(w, 1);
  const { root, repl } = animator(w);
  assert.equal(repl.view().state.state_id, "vmCoinsInserted");
  assert.equal(root.querySelector("[data-part=source]").hidden, false);
  assert.equal(root.querySelector("[data-part=save]").hidden, false);
  assert.equal(root.querySelectorAll(".csdf-emphasis").length, 0);
  assert.equal(w.location.hash, "#1-2");
});

test("back shows the step before as it was, whatever the reader did since", async () => {
  const { w, doc } = await opened(1, "http://localhost/tutorial.html#1-2");
  const { repl } = animator(w);
  await repl.choose({ event: "showPurchasable" });
  part(doc, "tutorial-prev").click();
  await shown(w, 0);
  assert.equal(animator(w).repl.view().state.state_id, "vmIdle");
  assert.equal(animator(w).repl.view().mode, "command");
});

test("a step of another diagram shows the animator of that diagram alone", async () => {
  const { w } = await opened(2, "http://localhost/tutorial.html#2-1");
  const { name, repl } = animator(w);
  assert.equal(name, "choice");
  assert.equal(repl.view().state.state_id, "paid");
  assert.equal([...w.document.querySelectorAll("[data-part=tutorial-stage] > .animator")].filter((r) => !r.hidden).length, 1);
});

test("a step the animator cannot be put into says why", async () => {
  const { doc } = await opened(3, "http://localhost/tutorial.html#2-2");
  assert.match(part(doc, "tutorial-text").querySelector("[role=alert]").textContent, /could not be shown: no transition of the event "drop" leads out of paid/);
});

test("choosing a step in the contents shows it", async () => {
  const { w, doc } = await opened();
  const contents = part(doc, "tutorial-contents");
  assert.deepEqual([...contents.querySelectorAll("optgroup")].map((g) => g.label), ["Chapter 1: 自動販売機", "Chapter 2: 内部選択"]);
  contents.value = "2";
  contents.dispatchEvent(new w.Event("change"));
  await shown(w, 2);
  assert.equal(animator(w).name, "choice");
});

test("choosing Japanese shows the texts and the animator in Japanese", async () => {
  const { w, doc } = await opened();
  const select = part(doc, "language");
  select.value = "ja";
  select.dispatchEvent(new w.Event("change"));
  assert.equal(part(doc, "tutorial-text").querySelector("h1").textContent, "自動販売機");
  assert.equal(part(doc, "tutorial-next").textContent, "次へ");
  assert.equal(animator(w).root.querySelector("[data-part=back]").textContent, "一つ戻る");
});
