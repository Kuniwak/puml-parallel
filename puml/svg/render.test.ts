// The tests of render.ts: it writes, to the byte, the SVG the Go package
// writes of each drawing of testdata (golden_test.go writes them).
import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { render, type Doc } from "./render.ts";

const TESTDATA = path.join(import.meta.dirname, "testdata");

const layouts = fs.readdirSync(TESTDATA).filter((f) => f.endsWith(".layout.json"));

test("there are drawings to compare", () => {
  assert.ok(layouts.length >= 5, `want the drawings of testdata, got ${layouts.length}`);
});

for (const file of layouts) {
  test(`render writes what the Go renderer writes of ${file}`, () => {
    const doc: Doc = JSON.parse(fs.readFileSync(path.join(TESTDATA, file), "utf8"));
    const want = fs.readFileSync(path.join(TESTDATA, file.replace(/\.layout\.json$/, ".svg")), "utf8");
    assert.equal(render(doc), want);
  });
}

test("render refuses a drawing of another kind or version", () => {
  const doc = { kind: "csdf-layout", version: 1, width: 1, height: 1, font: { family: "f", mono: "m", size: 13 }, groups: null };
  assert.doesNotThrow(() => render(doc));
  assert.throws(() => render({ ...doc, kind: "csdf-syntax-tree" }), /kind/);
  assert.throws(() => render({ ...doc, version: 2 }), /version 2/);
});
