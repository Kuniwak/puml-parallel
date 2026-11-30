// What the tests of the page's JavaScript share: writing a page of a
// diagram as csdfreplweb writes it, with the engine built from the work
// tree, and opening it in jsdom, where the engine runs as in a browser.
"use strict";

const { execFileSync } = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");
const { JSDOM } = require("jsdom");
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

function writePage(file, svg, args) {
  const bin = path.join(BUILD_DIR, "csdfreplweb");
  if (!fs.existsSync(bin)) throw new Error("no " + bin + ": run the tests with npm test, whose global setup builds it");
  return execFileSync(bin, [
    "-engine", path.join(BUILD_DIR, "engine.wasm.gz"),
    "-puml-exec", "cat " + JSON.stringify(path.join(TESTDATA, svg)),
    ...args, path.join(ROOT, file),
  ], { cwd: ROOT, encoding: "utf8", maxBuffer: 64 << 20 });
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
function open(html, { url = "http://localhost/page.html", beforeParse } = {}) {
  const dom = new JSDOM(html, {
    runScripts: "dangerously", pretendToBeVisual: true, url,
    beforeParse(w) {
      stubLayout(w);
      Object.defineProperty(w.navigator, "languages", { value: ["en-US"] });
      if (beforeParse) beforeParse(w);
    },
  });
  opened.push(dom.window);
  return dom.window;
}

// waitFor resolves once ok() holds, checking after every turn of the event
// loop, and fails after timeout ms saying what it waited for.
async function waitFor(ok, what, timeout = 10000) {
  const until = Date.now() + timeout;
  for (;;) {
    if (ok()) return;
    if (Date.now() > until) throw new Error("timed out waiting for " + what);
    await new Promise((resolve) => setTimeout(resolve, 5));
  }
}

module.exports = { pageOf, open, closeAll, waitFor };
