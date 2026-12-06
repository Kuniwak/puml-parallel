// The tests of render.ts: it writes, to the byte, the golden SVG of each
// drawing of testdata (go test ./puml/svg -update writes them by render.ts).
import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { render, type Doc, type Part, type Shape } from "./render.ts";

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

const empty = { kind: "puml-layout", version: 2, width: 1, height: 1, direction: "TB" as const, font: { family: "f", mono: "m", size: 13 }, groups: null };

test("render draws an empty drawing of its kind and version", () => {
  assert.doesNotThrow(() => render(empty));
});

const refusedDrawings: [string, Partial<Doc>, RegExp][] = [
  ["another kind", { kind: "csdf-syntax-tree" }, /kind/],
  ["the version before", { version: 1 }, /version 1/],
  ["a version to come", { version: 3 }, /version 3/],
];

for (const [name, change, want] of refusedDrawings) {
  test(`render refuses a drawing of ${name}`, () => {
    assert.throws(() => render({ ...empty, ...change }), want);
  });
}

const font = { family: "f", mono: "m", size: 13 };
const box = { x: 0, y: 0, w: 1, h: 1 };

// drawn is the drawing of one shape of the kind and the part in a group of
// the class cls, rendered.
const drawn = (cls: string, kind: string, part: Part | undefined) =>
  render({ kind: "puml-layout", version: 2, width: 1, height: 1, direction: "TB", font, groups: [{ class: cls, id: "g", box, shapes: [{ kind: kind as Shape["kind"], part }] }] });

const paints: [string, Part, "rect" | "line", string][] = [
  ["entity", "body", "rect", ` fill="#F1F1F1" stroke="#181818" stroke-width="0.5"`],
  ["entity", "rule", "line", ` fill="none" stroke="#181818" stroke-width="0.5"`],
  ["cluster", "body", "rect", ` fill="#FFFFFF" stroke="#181818" stroke-width="1"`],
  ["cluster", "rule", "line", ` fill="none" stroke="#181818" stroke-width="0.5"`],
  ["start_entity", "dot", "rect", ` fill="#181818"`],
  ["end_entity", "ring", "rect", ` fill="#FFFFFF" stroke="#181818" stroke-width="1"`],
  ["end_entity", "dot", "rect", ` fill="#181818"`],
  ["link", "line", "line", ` fill="none" stroke="#181818" stroke-width="1"`],
  ["link", "head", "rect", ` fill="#181818" stroke="#181818" stroke-width="1"`],
  ["note", "body", "rect", ` fill="#FEFFDD" stroke="#181818" stroke-width="0.5"`],
  ["note", "fold", "line", ` fill="none" stroke="#181818" stroke-width="0.5"`],
  ["note", "connector", "line", ` fill="none" stroke="#181818" stroke-width="0.5" stroke-dasharray="4 3"`],
];

for (const [cls, part, kind, want] of paints) {
  test(`render paints the ${part} of a ${cls} as PlantUML does, which the drawing does not paint`, () => {
    const svg = drawn(cls, kind, part);

    assert.ok(svg.includes(want + "/>"), `want ${want} in ${svg}`);
  });
}

const unpainted: [string, string, Part | undefined][] = [
  ["a part its class has not", "entity", "connector"],
  ["no part", "entity", undefined],
  ["a class of no parts", "ghost", "body"],
];

for (const [name, cls, part] of unpainted) {
  test(`render refuses a shape of ${name}, rather than draw it black`, () => {
    assert.throws(() => drawn(cls, "rect", part), /has no paint/);
  });
}

test("render refuses a shape of no kind it draws, rather than leave it out", () => {
  assert.throws(() => drawn("start_entity", "circle", "dot"), /a shape of the kind "circle" is no kind render draws/);
});
