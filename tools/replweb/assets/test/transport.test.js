// The Python a page suggests values with, loaded with a Pyodide of the
// test's: no browser loads one here.
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");

// fakePyodide is a Pyodide that keeps the files written to it in files.
function fakePyodide(files) {
  return {
    FS: { mkdirTree() {}, writeFile(path, text) { files[path] = text; }, chdir() {}, unlink() {} },
    pyimport(name) {
      if (name === "sys") return { path: { insert() {} } };
      if (name === "csdfbmc.inprocess") return { Sessions: () => ({}), run() {} };
      return { explorer_of: null };
    },
    toPy: (x) => x,
  };
}

const pythonOf = (file) => ({ url: "https://pyodide/", checker: { checks: file }, work: "/work", lib: "/lib", files: { ["/work/" + file]: "TYPES = {}" } });

test("animators of one page loading their Python load Pyodide once and keep the files of each", async () => {
  const files = {};
  let loads = 0;
  globalThis.window = { loadPyodide: async () => { loads++; return fakePyodide(files); } };
  require("../transport.js");
  const { loadPython } = globalThis.CSDFREPL;
  await Promise.all([loadPython(pythonOf("a.py")), loadPython(pythonOf("b.py"))]);
  assert.equal(loads, 1);
  assert.deepEqual(Object.keys(files).sort(), ["/work/a.py", "/work/b.py"]);
  assert.ok(globalThis.window.csdfreplChecker);
});
