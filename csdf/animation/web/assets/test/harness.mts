// What the tests of the page's JavaScript share: writing a page of a
// diagram as csdfreplweb writes it, with the engine built from the work
// tree, and opening it in jsdom, where the engine runs as in a browser.
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import { JSDOM, VirtualConsole, type DOMWindow } from "jsdom";
import { ROOT, BUILD_DIR } from "./setup.mts";

export { ROOT };

// PageWindow is the window of a page open in jsdom: what its scripts set
// in it, and the errors they threw (open).
export type PageWindow = DOMWindow & {
  errors: string[];
  CSDFREPL: CsdfRepl;
  csdfrepl: Repl;
  loadPyodide?: unknown;
};

const TESTDATA = path.join(ROOT, "csdf", "animation", "web", "testdata");

// TOOL_ENV is the environment csdfreplweb and csdftutor run in: the test's,
// with BUILD_DIR first on the PATH, so that a diagram recording go is
// lifted through the csdfglue-go built from the work tree, not one
// installed. Neither takes -evaluator, a browser starting no command.
const TOOL_ENV = { ...process.env, PATH: BUILD_DIR + path.delimiter + (process.env.PATH ?? "") };

// pageOf is the page csdfreplweb writes of the diagram file (relative to
// the root of the work tree), drawn as the SVG svg of testdata, with the
// options args.
const pages = new Map<string, string>();

export function pageOf(file: string, svg: string, args: string[] = []): string {
  const key = JSON.stringify([file, svg, args]);
  if (!pages.has(key)) pages.set(key, writePage(file, svg, args));
  return pages.get(key)!;
}

// $CSDFREPLWEB, when set, is the csdfreplweb to write the pages with in
// place of the one the global setup builds, such as one of an earlier
// version to pin it with the same tests.
function writePage(file: string, svg: string, args: string[]): string {
  const bin = process.env.CSDFREPLWEB || path.join(BUILD_DIR, "csdfreplweb");
  if (!fs.existsSync(bin)) throw new Error("no " + bin + ": run the tests with npm test, whose global setup builds it");
  return execFileSync(bin, [
    "-engine", path.join(BUILD_DIR, "engine.wasm.gz"),
    "-puml-exec", "cat " + JSON.stringify(path.join(TESTDATA, svg)),
    ...args, path.join(ROOT, file),
  ], { cwd: ROOT, env: TOOL_ENV, encoding: "utf8", maxBuffer: 64 << 20 });
}

// pageConfig is what the page html says of its diagram, the JSON of its
// element csdfrepl-config, which the page reads to start its session.
export function pageConfig(html: string): PageConfig {
  const config = new JSDOM(html).window.document.getElementById("csdfrepl-config");
  if (!config) throw new Error("the page holds no csdfrepl-config");
  return JSON.parse(config.textContent!) as PageConfig;
}

// tutorialOf is the page csdftutor writes of the scenario file
// (relative to the root of the work tree), drawn by the command render,
// given the options args.
export function tutorialOf(file: string, render: string, args: string[] = []): string {
  const key = JSON.stringify(["tutorial", file, render, args]);
  if (!pages.has(key)) {
    pages.set(key, execFileSync(path.join(BUILD_DIR, "csdftutor"), [
      "-engine", path.join(BUILD_DIR, "engine.wasm.gz"), "-puml-exec", render, ...args, path.join(ROOT, file),
    ], { cwd: ROOT, env: TOOL_ENV, encoding: "utf8", maxBuffer: 64 << 20 }));
  }
  return pages.get(key)!;
}

// drawn is the drawing of testdata that testdata/generate.sh writes of the
// diagram file (relative to the root of the work tree), as pumllayout and
// pumllayoutsvg draw it. It fails for a diagram not listed in
// testdata/pumllayoutsvg/DIAGRAMS or not drawn yet: run go generate.
export function drawn(file: string): string {
  const listed = fs.readFileSync(path.join(TESTDATA, "pumllayoutsvg", "DIAGRAMS"), "utf8").split("\n");
  if (!listed.includes(file)) throw new Error(file + " is not listed in csdf/animation/web/testdata/pumllayoutsvg/DIAGRAMS");
  const svg = path.join("pumllayoutsvg", file.replace(/\.puml$/, ".svg"));
  if (!fs.existsSync(path.join(TESTDATA, svg))) throw new Error("no drawing of " + file + ": run go generate ./csdf/animation/web");
  return svg;
}

// lineOf is the number of the one line of the file (relative to the root
// of the work tree) that starts with prefix, after its indentation, and
// goes on with a space, a colon or nothing, so that a test names a line of
// a diagram by what it says: "vmIdle --> vmIdle" is not "vmIdle --> vmIdleX".
export function lineOf(file: string, prefix: string): number {
  const lines = fs.readFileSync(path.join(ROOT, file), "utf8").split("\n");
  const starts = (l: string) => l.startsWith(prefix) && /^([ :]|$)/.test(l.slice(prefix.length));
  const found = lines.flatMap((l, i) => (starts(l.trimStart()) ? [i + 1] : []));
  if (found.length !== 1) throw new Error(found.length + " lines of " + file + " start with " + JSON.stringify(prefix));
  return found[0];
}

// stubLayout gives jsdom, which lays nothing out, what the page measures.
function stubLayout(w: DOMWindow): void {
  const ws = w as unknown as Record<string, unknown>;
  const gs = globalThis as unknown as Record<string, unknown>;
  for (const k of ["Blob", "Response", "DecompressionStream", "TextEncoder", "TextDecoder"]) ws[k] = gs[k];
  (w.crypto as unknown as Record<string, unknown>).getRandomValues = (a: ArrayBufferView<ArrayBuffer>) => globalThis.crypto.getRandomValues(a);
  const svg = w.SVGElement.prototype as unknown as Record<string, unknown>;
  svg.getBBox = function () { return { x: 0, y: 0, width: 40, height: 20 }; };
  svg.getComputedTextLength = function () { return 10; };
  w.Element.prototype.scrollIntoView = function () {};
}

// opened are the windows open, which closeAll closes.
const opened: DOMWindow[] = [];

// closeAll closes every window open, stopping what it waits for.
export function closeAll(): void {
  for (const w of opened.splice(0)) w.close();
}

// open opens html in jsdom at url, where localStorage starts empty and the
// browser prefers English.
// What the page's scripts throw is kept as the window's errors, so that a
// test waiting for the page says why it never came.
export function open(html: string, { url = "http://localhost/page.html", beforeParse }: { url?: string; beforeParse?: (w: PageWindow) => void } = {}): PageWindow {
  const errors: string[] = [];
  const virtualConsole = new VirtualConsole();
  virtualConsole.on("jsdomError", (e: Error) => errors.push(e.message + (e.cause && (e.cause as Error).stack ? "\n" + (e.cause as Error).stack : "")));
  virtualConsole.on("error", (...args: unknown[]) => errors.push(args.join(" ")));
  const dom = new JSDOM(html, {
    runScripts: "dangerously", pretendToBeVisual: true, url, virtualConsole,
    beforeParse(w) {
      stubLayout(w);
      // No Pyodide loads here: a page that suggests values is told so.
      const page = w as PageWindow;
      page.loadPyodide = () => Promise.reject(new Error("no Pyodide in the tests"));
      Object.defineProperty(w.navigator, "languages", { value: ["en-US"] });
      if (beforeParse) beforeParse(page);
    },
  });
  const window = dom.window as PageWindow;
  window.errors = errors;
  opened.push(window);
  return window;
}

// fakeChecker is what a page's beforeParse takes to load, in place of
// Pyodide, a csdfirbmc whose next answers the candidates initial when asked
// for the start values and next otherwise, the latter after delayMs and
// exiting with nextCode (a code other than 0 is a failed asking): the
// worker calls it synchronously, and runs in the page in jsdom, which has
// no Web Worker, so the delay holds up the page as a slow checker holds
// up the worker. It calls record with the edge (--edge) of every next it
// is asked for, in the order asked. next may be a function of the edge.
export function fakeChecker({ initial, next, delayMs = 0, nextCode = 0, record }: {
  initial: unknown;
  next: unknown;
  delayMs?: number;
  nextCode?: number;
  record: (edge: number) => void;
}): (w: PageWindow) => void {
  const run = (args: string[]) => {
    const start = args.includes("--initial");
    if (!start) record(Number(args[args.indexOf("--edge") + 1]));
    const until = Date.now() + (start ? 0 : delayMs);
    while (Date.now() < until);
    const edge = Number(args[args.indexOf("--edge") + 1]);
    const candidates = start ? initial : typeof next === "function" ? next(edge) : next;
    const code = start ? 0 : nextCode;
    return { toJs: () => [code, code === 0 ? JSON.stringify({ candidates }) : "", code === 0 ? "" : "the checker failed"], destroy() {} };
  };
  return (w) => {
    w.loadPyodide = async () => ({
      FS: { mkdirTree() {}, writeFile() {}, chdir() {}, unlink() {} },
      pyimport(name: string) {
        if (name === "sys") return { path: { insert() {} } };
        if (name === "csdfbmc.inprocess") return { Sessions: () => ({}), run };
        return { explorer_of: null };
      },
      toPy: (x: unknown) => x,
    });
  };
}

// one is the element under root that selector matches first, failing
// when there is none.
export function one<E extends Element = HTMLElement>(root: ParentNode, selector: string): E {
  const found = root.querySelector<E>(selector);
  if (!found) throw new Error("nothing matches " + selector);
  return found;
}

// all are the elements under root that selector matches, in order.
export function all(root: ParentNode, selector: string): HTMLElement[] {
  return [...root.querySelectorAll<HTMLElement>(selector)];
}

// waitFor resolves once ok() holds, checking after every turn of the event
// loop, and fails after timeout ms saying what it waited for.
// Given window, it fails as soon as a script of the window throws.
export async function waitFor(ok: () => unknown, what: string, { timeout = 10000, window }: { timeout?: number; window?: PageWindow } = {}): Promise<void> {
  const until = Date.now() + timeout;
  for (;;) {
    if (ok()) return;
    if (window && window.errors.length > 0) throw new Error("the page failed while waiting for " + what + ":\n" + window.errors.join("\n"));
    if (Date.now() > until) throw new Error("timed out waiting for " + what);
    await new Promise((resolve) => setTimeout(resolve, 5));
  }
}
