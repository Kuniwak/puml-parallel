// The page csdftutor writes, opened as a reader opens it.
import { test } from "node:test";
import assert from "node:assert/strict";
import path from "node:path";
import { tutorialOf, open, closeAll, waitFor, one, all, ROOT, type PageWindow } from "../../../assets/test/harness.mts";

import "../tutorial.ts";
const { runStart } = globalThis.CSDFREPL;

// TutorialWindow is the window of a tutorial open in jsdom.
type TutorialWindow = PageWindow & { csdftutor: NonNullable<typeof csdftutor> };

test.afterEach(closeAll);

const SCENARIO = "csdf/animation/web/tutorial/testdata/scenario.json";
const RENDER = path.join(ROOT, "csdf/animation/web/tutorial/testdata/render.sh");

const part = (doc: Document, name: string) => doc.querySelector<HTMLElement>("[data-part=" + name + "]")!;

// opened is the tutorial at url, once it has shown the step k (from 0).
async function opened(k = 0, url = "http://localhost/tutorial.html") {
  const w = open(tutorialOf(SCENARIO, RENDER), { url }) as TutorialWindow;
  const doc = w.document;
  await shown(w, k);
  return { w, doc };
}

// shown waits until the tutorial has shown the step k.
function shown(w: PageWindow, k: number) {
  return waitFor(() => part(w.document, "tutorial-stage").dataset.shown === String(k), "the step " + k, { window: w });
}

// animator is the animator shown, and the root of its parts.
function animator(w: TutorialWindow) {
  const root = all(w.document, "[data-part=tutorial-stage] > .animator").find((r) => !r.hidden)!;
  const [name] = [...w.csdftutor.animators].find(([, a]) => a.root === root)!;
  return { name, root, repl: w.csdftutor.animators.get(name)!.repl };
}

test("a row of steps starts at the first step of its chapter showing the same diagram", () => {
  // Setup
  const steps = [
    { chapter: 0, step: { diagram: "a" } }, { chapter: 0, step: { diagram: "a" } }, { chapter: 0, step: { diagram: "b" } },
    { chapter: 1, step: { diagram: "b" } }, { chapter: 1, step: { diagram: "b" } },
  ];

  // Execute, Assert
  assert.deepEqual(steps.map((_, k) => runStart(steps, k)), [0, 0, 2, 3, 3]);
});

test("the first step shows its text in the language of the reader, and its animator as it says", async () => {
  // Execute
  const { w, doc } = await opened();

  // Assert
  assert.equal(one(part(doc, "tutorial-text"), "h1").textContent, "A vending machine");
  const { name, root, repl } = animator(w);
  assert.equal(name, "vm");
  assert.equal(repl.view()!.state!.state_id, "vmIdle");
  assert.equal(one(root, "[data-part=save]").hidden, true);
  assert.deepEqual(all(root, "[data-part=diagram] g.entity.csdf-emphasis").map((n) => n.getAttribute("data-qualified-name")), ["vmIdle"]);
  assert.equal(part(doc, "tutorial-progress").textContent, "1 / 4");
  assert.equal((part(doc, "tutorial-prev") as HTMLButtonElement).disabled, true);
});

test("a text not written in the language of the tutorial, nor in English, is shown in the source language", async () => {
  // Setup
  const { w, doc } = await opened();

  // Execute
  part(doc, "tutorial-next").click();
  await shown(w, 1);

  // Assert
  assert.equal(one(part(doc, "tutorial-text"), "h1").textContent, "お金を入れる");
});

test("next walks the actions of the row up to the step, and shows nothing of the step before but what it says", async () => {
  // Setup
  const { w, doc } = await opened();

  // Execute
  part(doc, "tutorial-next").click();
  await shown(w, 1);

  // Assert
  const { root, repl } = animator(w);
  assert.equal(repl.view()!.state!.state_id, "vmCoinsInserted");
  assert.equal(one(root, "[data-part=source]").hidden, false);
  assert.equal(one(root, "[data-part=save]").hidden, false);
  assert.equal(root.querySelectorAll(".csdf-emphasis").length, 0);
  assert.equal(w.location.hash, "#1-2");
});

test("back shows the step before as it was, whatever the reader did since", async () => {
  // Setup
  const { w, doc } = await opened(1, "http://localhost/tutorial.html#1-2");
  const { repl } = animator(w);
  await repl.choose({ event: "showPurchasable" });

  // Execute
  part(doc, "tutorial-prev").click();
  await shown(w, 0);

  // Assert
  assert.equal(animator(w).repl.view()!.state!.state_id, "vmIdle");
  assert.equal(animator(w).repl.view()!.mode, "command");
});

test("a step of another diagram shows the animator of that diagram alone", async () => {
  // Execute
  const { w } = await opened(2, "http://localhost/tutorial.html#2-1");

  // Assert
  const { name, repl } = animator(w);
  assert.equal(name, "choice");
  assert.equal(repl.view()!.state!.state_id, "paid");
  assert.equal(all(w.document, "[data-part=tutorial-stage] > .animator").filter((r) => !r.hidden).length, 1);
});

test("a step the animator cannot be put into says why", async () => {
  // Execute
  const { doc } = await opened(3, "http://localhost/tutorial.html#2-2");

  // Assert
  assert.match(one(part(doc, "tutorial-text"), "[role=alert]").textContent!, /could not be shown: no transition of the event "drop" leads out of paid/);
});

test("the contents group the steps under the titles of their chapters", async () => {
  // Execute
  const { doc } = await opened();

  // Assert
  const contents = part(doc, "tutorial-contents") as HTMLSelectElement;
  assert.deepEqual(all(contents, "optgroup").map((g) => (g as HTMLOptGroupElement).label), ["Chapter 1: 自動販売機", "Chapter 2: 内部選択"]);
});

test("choosing a step in the contents shows it", async () => {
  // Setup
  const { w, doc } = await opened();
  const contents = part(doc, "tutorial-contents") as HTMLSelectElement;

  // Execute
  contents.value = "2";
  contents.dispatchEvent(new w.Event("change"));
  await shown(w, 2);

  // Assert
  assert.equal(animator(w).name, "choice");
});

test("a tutorial written in Japanese shows its texts and its animators in Japanese, with no language to choose", async () => {
  // Execute
  const w = open(tutorialOf(SCENARIO, RENDER, ["-lang", "ja"]), { url: "http://localhost/tutorial.html?lang=en" }) as TutorialWindow;
  const doc = w.document;
  await shown(w, 0);

  // Assert
  assert.equal(doc.documentElement.lang, "ja");
  assert.equal(one(part(doc, "tutorial-text"), "h1").textContent, "自動販売機");
  assert.equal(part(doc, "tutorial-next").textContent, "次へ");
  assert.equal(one(animator(w).root, "[data-part=back]").textContent, "一つ戻る");
  assert.equal(part(doc, "language"), null);
});
