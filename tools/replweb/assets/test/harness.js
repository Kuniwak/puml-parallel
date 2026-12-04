// What the tests of the page's JavaScript share: writing a page of a
// diagram as csdfreplweb writes it, with the engine built from the work
// tree, and opening it in jsdom, where the engine runs as in a browser.
"use strict";

const { execFileSync } = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");
const { JSDOM, VirtualConsole } = require("jsdom");
const { ROOT, BUILD_DIR } = require("./setup.js");

const TESTDATA = path.join(ROOT, "tools", "replweb", "testdata");

// pageOf is the page csdfreplweb writes of the diagram file (relative to
// the root of the work tree), drawn as the SVG svg of testdata, with the
// options args.
const pages = new Map();

function pageOf(file, svg, args = []) {
  const key = JSON.stringify([file, svg, args]);
  if (!pages.has(key)) pages.set(key, writePage(file, svg, args));
  return pages.get(key);
}

// $CSDFREPLWEB, when set, is the csdfreplweb to write the pages with in
// place of the one the global setup builds, such as one of an earlier
// version to pin it with the same tests.
function writePage(file, svg, args) {
  const bin = process.env.CSDFREPLWEB || path.join(BUILD_DIR, "csdfreplweb");
  if (!fs.existsSync(bin)) throw new Error("no " + bin + ": run the tests with npm test, whose global setup builds it");
  return execFileSync(bin, [
    "-engine", path.join(BUILD_DIR, "engine.wasm.gz"),
    "-puml-exec", "cat " + JSON.stringify(path.join(TESTDATA, svg)),
    ...args, path.join(ROOT, file),
  ], { cwd: ROOT, encoding: "utf8", maxBuffer: 64 << 20 });
}

// tutorialOf is the page csdftutor writes of the scenario file
// (relative to the root of the work tree), drawn by the command render,
// given the options args.
function tutorialOf(file, render, args = []) {
  const key = JSON.stringify(["tutorial", file, render, args]);
  if (!pages.has(key)) {
    pages.set(key, execFileSync(path.join(BUILD_DIR, "csdftutor"), [
      "-engine", path.join(BUILD_DIR, "engine.wasm.gz"), "-puml-exec", render, ...args, path.join(ROOT, file),
    ], { cwd: ROOT, encoding: "utf8", maxBuffer: 64 << 20 }));
  }
  return pages.get(key);
}

// stubLayout gives jsdom, which lays nothing out, what the page measures.
function stubLayout(w) {
  for (const k of ["Blob", "Response", "DecompressionStream", "TextEncoder", "TextDecoder"]) w[k] = globalThis[k];
  w.crypto.getRandomValues = (a) => globalThis.crypto.getRandomValues(a);
  w.SVGElement.prototype.getBBox = function () { return { x: 0, y: 0, width: 40, height: 20 }; };
  w.SVGElement.prototype.getComputedTextLength = function () { return 10; };
  w.Element.prototype.scrollIntoView = function () {};
}

// opened are the windows open, which closeAll closes.
const opened = [];

// closeAll closes every window open, stopping what it waits for.
function closeAll() {
  for (const w of opened.splice(0)) w.close();
}

// open opens html in jsdom at url, where localStorage starts empty and the
// browser prefers English.
// What the page's scripts throw is kept as the window's errors, so that a
// test waiting for the page says why it never came.
function open(html, { url = "http://localhost/page.html", beforeParse } = {}) {
  const errors = [];
  const virtualConsole = new VirtualConsole();
  virtualConsole.on("jsdomError", (e) => errors.push(e.message + (e.cause && e.cause.stack ? "\n" + e.cause.stack : "")));
  virtualConsole.on("error", (...args) => errors.push(args.join(" ")));
  const dom = new JSDOM(html, {
    runScripts: "dangerously", pretendToBeVisual: true, url, virtualConsole,
    beforeParse(w) {
      stubLayout(w);
      // No Pyodide loads here: a page that suggests values is told so.
      w.loadPyodide = () => Promise.reject(new Error("no Pyodide in the tests"));
      Object.defineProperty(w.navigator, "languages", { value: ["en-US"] });
      if (beforeParse) beforeParse(w);
    },
  });
  dom.window.errors = errors;
  opened.push(dom.window);
  return dom.window;
}

// fakeChecker is what a page's beforeParse takes to load, in place of
// Pyodide, a csdfirbmc whose next answers the candidates initial when asked
// for the start values and next otherwise, the latter after delayMs and
// exiting with nextCode (a code other than 0 is a failed asking): the
// worker calls it synchronously, and runs in the page in jsdom, which has
// no Web Worker, so the delay holds up the page as a slow checker holds
// up the worker. It calls record with the edge (--edge) of every next it
// is asked for, in the order asked. next may be a function of the edge.
function fakeChecker({ initial, next, delayMs = 0, nextCode = 0, record }) {
  const run = (args) => {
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
      pyimport(name) {
        if (name === "sys") return { path: { insert() {} } };
        if (name === "csdfbmc.inprocess") return { Sessions: () => ({}), run };
        return { explorer_of: null };
      },
      toPy: (x) => x,
    });
  };
}

// waitFor resolves once ok() holds, checking after every turn of the event
// loop, and fails after timeout ms saying what it waited for.
// Given window, it fails as soon as a script of the window throws.
async function waitFor(ok, what, { timeout = 10000, window } = {}) {
  const until = Date.now() + timeout;
  for (;;) {
    if (ok()) return;
    if (window && window.errors.length > 0) throw new Error("the page failed while waiting for " + what + ":\n" + window.errors.join("\n"));
    if (Date.now() > until) throw new Error("timed out waiting for " + what);
    await new Promise((resolve) => setTimeout(resolve, 5));
  }
}

module.exports = { pageOf, tutorialOf, open, closeAll, waitFor, fakeChecker, ROOT };
