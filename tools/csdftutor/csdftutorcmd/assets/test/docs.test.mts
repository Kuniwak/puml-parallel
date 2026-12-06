// The tutorial of this repository, docs/tutorial: every step of it, in each
// language, can be shown. The drawings are left blank, for the tests run
// without PlantUML.
import { test } from "node:test";
import assert from "node:assert/strict";
import { tutorialOf, open, closeAll, waitFor, one } from "../../../../../csdf/animation/web/assets/test/harness.mts";

test.afterEach(closeAll);

const BLANK = `printf '<svg xmlns="http://www.w3.org/2000/svg"></svg>'`;

for (const lang of ["ja", "en"]) test("every step of the tutorial of the repository in " + lang + " can be shown", async () => {
  const w = open(tutorialOf("docs/tutorial/" + lang + "/scenario.json", BLANK, ["-lang", lang, "-evaluator-module", "csdfbmc.python_glue"]));
  const doc = w.document;
  const stage = one(doc, "[data-part=tutorial-stage]");
  await waitFor(() => stage.dataset.shown === "0", "the first step", { window: w, timeout: 20000 });
  const failed: string[] = [];
  const tutorial = (w as unknown as { csdftutor: NonNullable<typeof csdftutor> }).csdftutor;
  for (let k = 0; k < tutorial.steps.length; k++) {
    if (k > 0) {
      one(doc, "[data-part=tutorial-next]").click();
      await waitFor(() => stage.dataset.shown === String(k), "the step " + k, { window: w, timeout: 20000 });
    }
    const alert = doc.querySelector("[data-part=tutorial-text] [role=alert]");
    if (alert) failed.push(w.location.hash + ": " + alert.textContent);
  }
  assert.deepEqual(failed, []);
});
