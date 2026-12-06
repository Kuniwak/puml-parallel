// The tests of render.ts: it writes, to the byte, the golden SVG of each
// drawing of testdata (go test ./puml/svg -update writes them by render.ts).
import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { checkPath, checkPaths, render, type Doc, type Group, type Part, type Seg, type Shape } from "./render.ts";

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

const box = { x: 0, y: 0, w: 1, h: 1 };

// drawn is the drawing of one shape of the kind and the part in a group of
// the class cls, rendered.
const drawn = (cls: string, kind: string, part: Part | undefined) =>
  render({ ...empty, groups: [{ class: cls, id: "g", box, shapes: [{ kind: kind as Shape["kind"], part }] }] });

const paints: [string, Part, "rect" | "line", string][] = [
  ["entity", "body", "rect", ` fill="#F1F1F1" stroke="#181818" stroke-width="0.5"`],
  ["entity", "rule", "line", ` fill="none" stroke="#181818" stroke-width="0.5"`],
  ["entity", "rule", "rect", ` fill="none" stroke="#181818" stroke-width="0.5"`],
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

const refusedShapes: [string, string, string, Part | undefined, RegExp][] = [
  ["of a part its class has not, rather than draw it black", "entity", "rect", "connector", /has no paint/],
  ["of no part, rather than draw it black", "entity", "rect", undefined, /has no paint/],
  ["of a class of no parts, rather than draw it black", "ghost", "rect", "body", /has no paint/],
  ["of no kind it draws, rather than leave it out", "start_entity", "circle", "dot", /a shape of the kind "circle" is no kind render draws/],
];

for (const [name, cls, kind, part, want] of refusedShapes) {
  test(`render refuses a shape ${name}`, () => {
    assert.throws(() => drawn(cls, kind, part), want);
  });
}

const at = { x: 0, y: 0 };

test("checkPath accepts a path as Seg says", () => {
  assert.doesNotThrow(() => checkPath([{ op: "M", pts: [at] }, { op: "L", pts: [at] }, { op: "C", pts: [at, at, at] }]));
});

// The paths checkPath refuses, as layout.CheckPath does, rather than render
// write a path of no points to draw through or of points it cannot have.
const refusedPaths: [string, Seg[], string][] = [
  ["of no segment", [], "d: a path of no segment"],
  ["starting with no M", [{ op: "L", pts: [at] }], `d[0]: a path starts with the segment "L", not "M"`],
  ["of a segment of an op of no path", [{ op: "M", pts: [at] }, { op: "Z" as Seg["op"], pts: [] }], `d[1]: the segment "Z" is none of "M", "L" and "C"`],
  ["of a segment short of points", [{ op: "M", pts: [at] }, { op: "C", pts: [at] }], `d[1]: the segment "C" has 1 point(s), not 3`],
  ["of a segment of points too many", [{ op: "M", pts: [at, at] }], `d[0]: the segment "M" has 2 point(s), not 1`],
  // JSON may leave out what Go reads as zero: no op as "", no points as none.
  ["starting with a segment of no op", [{ pts: [at] } as unknown as Seg], `d[0]: a path starts with the segment "", not "M"`],
  ["of a segment of no points", [{ op: "M" } as unknown as Seg], `d[0]: the segment "M" has 0 point(s), not 1`],
];

for (const [name, d, want] of refusedPaths) {
  test(`checkPath refuses a path ${name}`, () => {
    assert.throws(() => checkPath(d), { message: want });
  });
}

const line = (...d: Seg[]): Shape => ({ kind: "path", part: "line", d });

test("checkPaths accepts paths as Seg says, and shapes of other kinds", () => {
  assert.doesNotThrow(() => checkPaths([{ class: "link", id: "a", box, shapes: [{ kind: "rect" }, line({ op: "M", pts: [at] })] }]));
});

// The groups checkPaths refuses, naming the first path not as Seg says as
// layout.CheckPaths does.
const refusedGroups: [string, Group[], string][] = [
  [
    "the first path not as Seg says",
    [
      { class: "link", id: "a", box, shapes: [line({ op: "M", pts: [at] })] },
      { class: "link", id: "b", box, shapes: [{ kind: "text" }, line(), line({ op: "L", pts: [] })] },
    ],
    "groups[1] (b) shapes[1] d: a path of no segment",
  ],
  // JSON may leave out the ID, which layout.ReadDoc reads as "".
  ["a group of no ID", [{ class: "link", box, shapes: [line()] } as unknown as Group], "groups[0] () shapes[0] d: a path of no segment"],
];

for (const [name, groups, want] of refusedGroups) {
  test(`checkPaths refuses ${name}, naming where it is`, () => {
    assert.throws(() => checkPaths(groups), { message: want });
  });
}

test("render refuses a path not as Seg says, naming where it is as layout.ReadDoc does", () => {
  const d = [{ op: "M" as const, pts: [at] }, { op: "C" as const, pts: [at] }];
  const line = { kind: "path" as const, part: "line" as const, d };
  const doc = { ...empty, groups: [{ class: "link", id: "lnk0001", box, shapes: [{ kind: "text" as const }, line] }] };

  assert.throws(() => render(doc), { message: `groups[0] (lnk0001) shapes[1] d[1]: the segment "C" has 1 point(s), not 3` });
});
