// The tutorial of this repository, docs/tutorial: every step of it, in each
// language, can be shown. The drawings are left blank, for the tests run
// without PlantUML.
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const { tutorialOf, open, closeAll, waitFor } = require("../../../../replweb/assets/test/harness.mts");

test.afterEach(closeAll);

const BLANK = `printf '<svg xmlns="http://www.w3.org/2000/svg"></svg>'`;

for (const lang of ["ja", "en"]) test("every step of the tutorial of the repository in " + lang + " can be shown", async () => {
  const w = open(tutorialOf("docs/tutorial/" + lang + "/scenario.json", BLANK, ["-lang", lang, "-evaluator-module", "csdfbmc.python_glue"]));
  const doc = w.document;
  const stage = doc.querySelector("[data-part=tutorial-stage]");
  await waitFor(() => stage.dataset.shown === "0", "the first step", { window: w, timeout: 20000 });
  const failed = [];
  for (let k = 0; k < w.csdftutor.steps.length; k++) {
    if (k > 0) {
      doc.querySelector("[data-part=tutorial-next]").click();
      await waitFor(() => stage.dataset.shown === String(k), "the step " + k, { window: w, timeout: 20000 });
    }
    const alert = doc.querySelector("[data-part=tutorial-text] [role=alert]");
    if (alert) failed.push(w.location.hash + ": " + alert.textContent);
  }
  assert.deepEqual(failed, []);
});
