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

// Shape is a shape drawn; a field left out is zero, false or "".
export interface Shape {
  kind: "rect" | "ellipse" | "line" | "path" | "polygon" | "text";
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
  fill?: string;
  stroke?: string;
  strokeWidth?: number;
  dash?: string;
}

export interface Group {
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
  font: Font;
  groups: Group[] | null;
}

export const DOC_KIND = "puml-layout";
export const DOC_VERSION = 1;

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
  const w = num(doc.width);
  const h = num(doc.height);
  let out = `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}" font-family="${esc(doc.font.family)}" font-size="${num(doc.font.size)}">\n`;
  for (const g of doc.groups ?? []) {
    out += `<g class="${esc(g.class)}" id="${esc(g.id)}"`;
    if (g.name) out += ` data-qualified-name="${esc(g.name)}"`;
    if (g.from || g.to) out += ` data-entity-1="${esc(g.from)}" data-entity-2="${esc(g.to)}"`;
    if ((g.line ?? 0) > 0) out += ` data-source-line="${(g.line as number) - 1}"`;
    out += ">\n";
    for (const s of g.shapes ?? []) out += shape(s, doc.font) + "\n";
    out += "</g>\n";
  }
  return out + "</svg>\n";
}

function shape(s: Shape, font: Font): string {
  switch (s.kind) {
    case "rect": {
      const r = (s.r ?? 0) > 0 ? ` rx="${num(s.r)}" ry="${num(s.r)}"` : "";
      return `<rect x="${num(s.x)}" y="${num(s.y)}" width="${num(s.w)}" height="${num(s.h)}"${r}${paint(s)}/>`;
    }
    case "ellipse":
      return `<ellipse cx="${num(s.cx)}" cy="${num(s.cy)}" rx="${num(s.rx)}" ry="${num(s.ry)}"${paint(s)}/>`;
    case "line":
      return `<line x1="${num(s.x1)}" y1="${num(s.y1)}" x2="${num(s.x2)}" y2="${num(s.y2)}"${paint(s)}/>`;
    case "path": {
      const d = (s.d ?? []).map((seg) => seg.op + seg.pts.map((p) => `${num(p.x)} ${num(p.y)}`).join(" ")).join("");
      return `<path d="${d}"${paint(s)}/>`;
    }
    case "polygon":
      return `<polygon points="${(s.points ?? []).map((p) => `${num(p.x)},${num(p.y)}`).join(" ")}"${paint(s)}/>`;
    case "text":
      return text(s, font);
  }
  return "";
}

// paint is how s is filled and stroked: a path or a line is filled with
// nothing unless it says otherwise.
function paint(s: Shape): string {
  let out = "";
  if (s.fill) out += ` fill="${esc(s.fill)}"`;
  else if (s.kind === "path" || s.kind === "line") out += ` fill="none"`;
  if (s.stroke) out += ` stroke="${esc(s.stroke)}" stroke-width="${num(s.strokeWidth)}"`;
  if (s.dash) out += ` stroke-dasharray="${esc(s.dash)}"`;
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
