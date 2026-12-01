// How a page reaches the engine and the checker: through a worker, here
// one standing in for it, and the worker itself, in a scope of the test's.
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");

require("../transport.js");
require("../worker.js");
const { workerTransport, serveWorker } = globalThis.CSDFREPL;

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

// served is a scope serveWorker serves in, whose answers it keeps, and
// ask, which sends it a message and answers its answer.
function served() {
  const answers = new Map();
  const scope = { postMessage: (data) => answers.get(data.id)(data), loadURL: async () => {}, loadScript: async () => {} };
  serveWorker(scope);
  let next = 0;
  const ask = (kind, body) => new Promise((resolve) => {
    const id = next++;
    answers.set(id, resolve);
    scope.onmessage({ data: { id, kind, body } });
  });
  return ask;
}

test("a transport through a worker starts the engine in it and sends each request there", async () => {
  // Setup: a worker whose engine answers the command it is sent.
  const sources = [];
  const kinds = [];
  const start = (source) => {
    sources.push(source);
    const port = {
      postMessage({ id, kind, body }) {
        kinds.push(kind);
        const value = kind === "send" ? JSON.stringify({ ok: true, command: JSON.parse(body).command }) : undefined;
        setTimeout(() => port.onmessage({ data: { id, ok: true, value } }), 0);
      },
    };
    return port;
  };

  // Execute
  const transport = await workerTransport(start, { source: "the worker", engine: "the engine" });
  const response = await transport.send({ command: "session_new" });

  // Assert
  assert.deepEqual(sources, ["the worker"]);
  assert.deepEqual(kinds, ["engine", "send"]);
  assert.deepEqual(response, { ok: true, command: "session_new" });
});

test("a transport through a worker fails with what the worker says when it cannot answer", async () => {
  // Setup
  const start = () => {
    const port = { postMessage: ({ id }) => setTimeout(() => port.onmessage({ data: { id, ok: false, error: "no engine" } }), 0) };
    return port;
  };

  // Execute, Assert
  await assert.rejects(workerTransport(start, { source: "", engine: "" }), /no engine/);
});

test("animators of one page loading their Python load Pyodide once in the worker and keep the files of each", async () => {
  // Setup
  const files = {};
  let loads = 0;
  globalThis.loadPyodide = async () => { loads++; return fakePyodide(files); };
  const ask = served();

  // Execute
  const answers = await Promise.all([ask("python", pythonOf("a.py")), ask("python", pythonOf("b.py"))]);

  // Assert
  assert.deepEqual(answers.map((a) => a.ok), [true, true]);
  assert.equal(loads, 1);
  assert.deepEqual(Object.keys(files).sort(), ["/work/a.py", "/work/b.py"]);
  assert.equal(JSON.parse(globalThis.csdfreplChecker.checker).checks, "a.py");
  delete globalThis.loadPyodide;
  delete globalThis.csdfreplChecker;
});

test("a worker answers a kind of message it does not know with an error", async () => {
  // Execute
  const answer = await served()("nothing", {});

  // Assert
  assert.equal(answer.ok, false);
  assert.match(answer.error, /nothing/);
});
