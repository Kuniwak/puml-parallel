// render.ts writes a laid-out drawing, the JSON pumllayout prints, as SVG.
// It is the one renderer: a web page runs it, and the tools run it by the
// JavaScript runtime -js-cmd names (main.mts reads the drawing and writes
// the SVG), so that a page draws a drawing as the tools do, without laying
// it out again. render.test.ts checks it on the drawings of testdata.
//
// It uses only TypeScript that erases to JavaScript (no enum, no namespace,
// no parameter property), so Node runs it as it is and stripping its types
// gives the script a page loads.

export interface Point {
  x: number;
  y: number;
}

export interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
}

export interface Seg {
  op: "M" | "L" | "C";
  pts: Point[];
}

export interface TextSpan {
  text: string;
  bold?: boolean;
  italic?: boolean;
  underline?: boolean;
  strike?: boolean;
  wave?: boolean;
  mono?: boolean;
  color?: string;
  size?: number;
}

// SHAPE_KINDS are the kinds of shape render draws.
const SHAPE_KINDS = ["rect", "ellipse", "line", "path", "polygon", "text"] as const;

// ShapeKind is a kind of shape render draws.
export type ShapeKind = (typeof SHAPE_KINDS)[number];

// Shape is a shape drawn; a field left out is zero, false or "".
export interface Shape {
  kind: ShapeKind;
  x?: number;
  y?: number;
  w?: number;
  h?: number;
  r?: number;
  cx?: number;
  cy?: number;
  rx?: number;
  ry?: number;
  x1?: number;
  y1?: number;
  x2?: number;
  y2?: number;
  d?: Seg[];
  points?: Point[];
  size?: number;
  spans?: TextSpan[];
  part?: Part;
}

// Included is what an !include of a source read, as layout.Included in Go
// names it.
export interface Included {
  from: string;
  path: string;
  name: string;
  text: string;
}

// Class is the class of a group, as package svgclass in Go names it.
export type Class = "entity" | "cluster" | "start_entity" | "end_entity" | "link" | "note" | "title";

// Part is the part of a shape a renderer paints by, with the class of its
// group, as layout.Part* in Go names it.
export type Part = "body" | "rule" | "dot" | "ring" | "line" | "head" | "fold" | "connector";

export interface Group {
  // class is a Class; it is read as a string, and a class render has no
  // paint for is refused.
  class: string;
  id: string;
  name?: string;
  from?: string;
  to?: string;
  file?: string;
  line?: number;
  box: Rect;
  label?: Rect;
  shapes: Shape[] | null;
}

export interface Font {
  family: string;
  mono: string;
  size: number;
}

export interface Doc {
  kind: string;
  version: number;
  width: number;
  height: number;
  // direction is the way the ranks go; render does not read it.
  direction: "TB" | "LR";
  font: Font;
  groups: Group[] | null;
  // source is the PlantUML the drawing is laid out from; render does not
  // read it.
  source?: Source;
}

export interface Source {
  name?: string;
  text: string;
  includes?: Included[];
}

export const DOC_KIND = "puml-layout";
export const DOC_VERSION = 2;

// num is v as a number of the SVG; the numbers of a layout are rounded to
// hundredths, so String writes no exponent.
function num(v: number | undefined): string {
  return String(v ?? 0);
}

const ESCAPES: Record<string, string> = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&apos;" };

function esc(s: string | undefined): string {
  return (s ?? "").replace(/[&<>"']/g, (c) => ESCAPES[c]);
}

// render is doc written as SVG.
export function render(doc: Doc): string {
  if (doc.kind !== DOC_KIND) throw new Error(`the drawing is of the kind ${JSON.stringify(doc.kind)}, not ${JSON.stringify(DOC_KIND)}`);
  if (doc.version !== DOC_VERSION) throw new Error(`the drawing is of version ${doc.version}, and this renderer reads version ${DOC_VERSION}`);
  checkPaths(doc.groups ?? []);
  const w = num(doc.width);
  const h = num(doc.height);
  let out = `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}" font-family="${esc(doc.font.family)}" font-size="${num(doc.font.size)}">\n`;
  for (const g of doc.groups ?? []) {
    out += `<g class="${esc(g.class)}" id="${esc(g.id)}"`;
    if (g.name) out += ` data-qualified-name="${esc(g.name)}"`;
    if (g.from || g.to) out += ` data-entity-1="${esc(g.from)}" data-entity-2="${esc(g.to)}"`;
    if ((g.line ?? 0) > 0) out += ` data-source-line="${(g.line as number) - 1}"`;
    out += ">\n";
    for (const s of g.shapes ?? []) out += shape(drawable(s), paintOf(g.class, s), doc.font) + "\n";
    out += "</g>\n";
  }
  return out + "</svg>\n";
}

function shape(s: Shape, p: Paint, font: Font): string {
  switch (s.kind) {
    case "rect": {
      const r = (s.r ?? 0) > 0 ? ` rx="${num(s.r)}" ry="${num(s.r)}"` : "";
      return `<rect x="${num(s.x)}" y="${num(s.y)}" width="${num(s.w)}" height="${num(s.h)}"${r}${paint(p)}/>`;
    }
    case "ellipse":
      return `<ellipse cx="${num(s.cx)}" cy="${num(s.cy)}" rx="${num(s.rx)}" ry="${num(s.ry)}"${paint(p)}/>`;
    case "line":
      return `<line x1="${num(s.x1)}" y1="${num(s.y1)}" x2="${num(s.x2)}" y2="${num(s.y2)}"${paint(p)}/>`;
    case "path": {
      const d = (s.d ?? []).map((seg) => seg.op + seg.pts.map((p) => `${num(p.x)} ${num(p.y)}`).join(" ")).join("");
      return `<path d="${d}"${paint(p)}/>`;
    }
    case "polygon":
      return `<polygon points="${(s.points ?? []).map((pt) => `${num(pt.x)},${num(pt.y)}`).join(" ")}"${paint(p)}/>`;
    case "text":
      return text(s, font);
  }
}

// drawable is s, refused when it is of no kind render draws, which it
// would otherwise leave out.
function drawable(s: Shape): Shape {
  if (!(SHAPE_KINDS as readonly string[]).includes(s.kind)) {
    throw new Error(`a shape of the kind ${JSON.stringify(s.kind)} is no kind render draws`);
  }
  return s;
}

// SEG_POINTS are the number of points of a segment of each op (Seg).
const SEG_POINTS = new Map<string, number>([["M", 1], ["L", 1], ["C", 3]]);

// checkPath refuses d when it has no segment, does not start by moving to a
// point, or has a segment not as Seg says, as layout.ReadDoc does.
export function checkPath(d: Seg[]): void {
  // JSON may leave out an op or the points, which layout.ReadDoc reads as
  // "" and as none.
  const op = (seg: Seg) => JSON.stringify(seg.op ?? "");
  if (d.length === 0) throw new Error("d: a path of no segment");
  if (d[0].op !== "M") throw new Error(`d[0]: a path starts with the segment ${op(d[0])}, not "M"`);
  d.forEach((seg, k) => {
    const n = SEG_POINTS.get(seg.op);
    if (n === undefined) throw new Error(`d[${k}]: the segment ${op(seg)} is none of "M", "L" and "C"`);
    const pts = seg.pts ?? [];
    if (pts.length !== n) throw new Error(`d[${k}]: the segment ${op(seg)} has ${pts.length} point(s), not ${n}`);
  });
}

// checkPaths refuses the first path of groups not as Seg says (checkPath),
// naming where it is as layout.CheckPaths does: the index and ID of its group
// and its index among the group's shapes. A group of no ID, which JSON may
// leave out, is named by "" as Go reads it.
export function checkPaths(groups: Group[]): void {
  groups.forEach((g, i) =>
    (g.shapes ?? []).forEach((s, j) => {
      if (s.kind !== "path") return;
      try {
        checkPath(s.d ?? []);
      } catch (e) {
        throw new Error(`groups[${i}] (${g.id ?? ""}) shapes[${j}] ${(e as Error).message}`);
      }
    }),
  );
}

// Paint is how a shape is filled and stroked: "" fills or strokes nothing,
// and dash is an SVG dash array.
interface Paint {
  fill?: string;
  stroke?: string;
  strokeWidth?: number;
  dash?: string;
}

const INK = "#181818";
const WHITE = "#FFFFFF";

// PAINTS are the paints of the parts of the shapes, by the class of their
// group and their part, as PlantUML paints a state diagram.
const PAINTS: Partial<Record<Class, Partial<Record<Part, Paint>>>> = {
  entity: { body: { fill: "#F1F1F1", stroke: INK, strokeWidth: 0.5 }, rule: { stroke: INK, strokeWidth: 0.5 } },
  cluster: { body: { fill: WHITE, stroke: INK, strokeWidth: 1 }, rule: { stroke: INK, strokeWidth: 0.5 } },
  start_entity: { dot: { fill: INK } },
  end_entity: { ring: { fill: WHITE, stroke: INK, strokeWidth: 1 }, dot: { fill: INK } },
  link: { line: { stroke: INK, strokeWidth: 1 }, head: { fill: INK, stroke: INK, strokeWidth: 1 } },
  note: {
    body: { fill: "#FEFFDD", stroke: INK, strokeWidth: 0.5 },
    fold: { stroke: INK, strokeWidth: 0.5 },
    connector: { stroke: INK, strokeWidth: 0.5, dash: "4 3" },
  },
};

// paintOf is the paint of s, a shape of a group of the class cls: none for
// a text, whose spans say their colours; a refusal for a shape of no part
// PAINTS knows, which SVG would otherwise fill black.
function paintOf(cls: string, s: Shape): Paint {
  if (s.kind === "text") return {};
  const p = s.part === undefined ? undefined : PAINTS[cls as Class]?.[s.part];
  if (!p) throw new Error(`a ${s.kind} of the part ${JSON.stringify(s.part ?? "")} of a group of the class ${JSON.stringify(cls)} has no paint`);
  return p;
}

// paint writes p, a shape of no fill filled with nothing, whatever its
// kind.
function paint(p: Paint): string {
  let out = ` fill="${p.fill ? esc(p.fill) : "none"}"`;
  if (p.stroke) out += ` stroke="${esc(p.stroke)}" stroke-width="${num(p.strokeWidth)}"`;
  if (p.dash) out += ` stroke-dasharray="${esc(p.dash)}"`;
  return out;
}

// text writes a line of text fitted into its width, so that it keeps to
// the box the layout measured for it in whatever font it is drawn.
function text(s: Shape, font: Font): string {
  let out = `<text x="${num(s.x)}" y="${num(s.y)}" font-size="${num(s.size)}"`;
  if ((s.w ?? 0) > 0) out += ` textLength="${num(s.w)}" lengthAdjust="spacing"`;
  out += ` xml:space="preserve">`;
  for (const sp of s.spans ?? []) {
    out += "<tspan";
    if (sp.bold) out += ` font-weight="bold"`;
    if (sp.italic) out += ` font-style="italic"`;
    if (sp.mono) out += ` font-family="${esc(font.mono)}"`;
    const deco: string[] = [];
    if (sp.wave) deco.push("wavy underline");
    else if (sp.underline) deco.push("underline");
    if (sp.strike) deco.push("line-through");
    if (deco.length > 0) out += ` text-decoration="${deco.join(" ")}"`;
    if (sp.color) out += ` fill="${esc(sp.color)}"`;
    if ((sp.size ?? 0) > 0) out += ` font-size="${num(sp.size)}"`;
    out += ">" + esc(sp.text) + "</tspan>";
  }
  return out + "</text>";
}
