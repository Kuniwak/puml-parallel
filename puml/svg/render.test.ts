// The tests of render.ts: it writes, to the byte, the golden SVG of each
// drawing of testdata (go test ./puml/svg -update writes them by render.ts).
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
  test(`render writes the golden SVG of ${file}`, () => {
    const doc: Doc = JSON.parse(fs.readFileSync(path.join(TESTDATA, file), "utf8"));
    const want = fs.readFileSync(path.join(TESTDATA, file.replace(/\.layout\.json$/, ".svg")), "utf8");
    assert.equal(render(doc), want);
  });
}

test("render refuses a drawing of another kind or version", () => {
  const doc = { kind: "puml-layout", version: 2, width: 1, height: 1, font: { family: "f", mono: "m", size: 13 }, groups: null };
  assert.doesNotThrow(() => render(doc));
  assert.throws(() => render({ ...doc, kind: "csdf-syntax-tree" }), /kind/);
  assert.throws(() => render({ ...doc, version: 1 }), /version 1/);
});

test("render paints a shape by the class of its group and its part, which the drawing does not paint", () => {
  const font = { family: "f", mono: "m", size: 13 };
  const box = { x: 0, y: 0, w: 1, h: 1 };
  const drawn = (cls: string, kind: "rect" | "line", part: string) =>
    render({ kind: "puml-layout", version: 2, width: 1, height: 1, font, groups: [{ class: cls, id: "g", box, shapes: [{ kind, part }] }] });
  assert.match(drawn("entity", "rect", "body"), / fill="#F1F1F1" stroke="#181818" stroke-width="0.5"\/>/);
  assert.match(drawn("cluster", "rect", "body"), / fill="#FFFFFF" stroke="#181818" stroke-width="1"\/>/);
  assert.match(drawn("note", "line", "connector"), / fill="none" stroke="#181818" stroke-width="0.5" stroke-dasharray="4 3"\/>/);
});

test("render refuses a shape it has no paint for, rather than draw it black", () => {
  const font = { family: "f", mono: "m", size: 13 };
  const box = { x: 0, y: 0, w: 1, h: 1 };
  const drawn = (cls: string, part?: string) => () =>
    render({ kind: "puml-layout", version: 2, width: 1, height: 1, font, groups: [{ class: cls, id: "g", box, shapes: [{ kind: "rect", part }] }] });
  assert.throws(drawn("entity", "nose"), /"nose".*"entity"/);
  assert.throws(drawn("entity"), /entity/);
  assert.throws(drawn("ghost", "body"), /ghost/);
});
