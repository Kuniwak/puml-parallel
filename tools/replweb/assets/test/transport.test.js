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

test("a worker runs the Go glue with its own wasm_exec.js, and the engine asks the host it sets with the page's checker", async () => {
  // Setup: the glue's Go runs an empty WebAssembly module and sets the host.
  const zlib = require("node:zlib");
  const empty = zlib.gzipSync(Buffer.from([0, 0x61, 0x73, 0x6d, 1, 0, 0, 0])).toString("base64");
  const ran = [];
  globalThis.Go = class EngineGo {};
  globalThis.fakeHost = { writeFile() {}, remove() {}, run: (args) => { ran.push(args); return '{"code":0,"stdout":"","stderr":""}'; } };
  const glue = "globalThis.Go = class { constructor() { this.importObject = {}; } run() { globalThis.csdfbmcGo = globalThis.fakeHost; } };";
  const answers = new Map();
  const scope = { postMessage: (data) => answers.get(data.id)(data), loadURL: async () => {}, loadScript: async (text) => (0, eval)(text) };
  serveWorker(scope);

  // Execute
  const answer = await new Promise((resolve) => {
    answers.set(0, resolve);
    scope.onmessage({ data: { id: 0, kind: "go", body: { wasm: empty, glue, checker: { checks: "module", go: true } } } });
  });
  const result = globalThis.csdfreplChecker.run(["next", "d.json", "--initial"]);

  // Assert
  assert.equal(answer.ok, true, answer.error);
  assert.deepEqual(ran, [["next", "d.json", "--initial"]]);
  assert.equal(JSON.parse(result).code, 0);
  assert.deepEqual(JSON.parse(globalThis.csdfreplChecker.checker), { checks: "module", go: true });
  assert.equal(globalThis.Go.name, "EngineGo", "the engine's Go is the worker's Go again");
  for (const name of ["Go", "fakeHost", "csdfbmcGo", "csdfreplChecker"]) delete globalThis[name];
});

test("a transport loads the checker of the page's Go glue through the worker", async () => {
  // Setup
  const sent = [];
  const start = () => {
    const port = { postMessage: (m) => { sent.push(m); setTimeout(() => port.onmessage({ data: { id: m.id, ok: true } }), 0); } };
    return port;
  };
  const transport = await workerTransport(start, { source: "", engine: "" });
  const go = { wasm: "w", glue: "g", checker: { checks: "module", go: true } };

  // Execute
  await transport.loadChecker({ go });

  // Assert
  assert.deepEqual(sent.map((m) => [m.kind, m.body]), [["engine", ""], ["go", go]]);
});

test("connect loads the checker of a page suggesting with the Go glue", async () => {
  // Setup
  const told = [];
  const loaded = [];
  const tell = { hint: (id) => told.push(id), suggesting: () => told.push("suggesting"), notice: (id) => told.push(id) };
  const transport = { loadChecker: async (config) => loaded.push(config) };
  const config = { go: { checker: { checks: "module", go: true } } };

  // Execute
  const got = await globalThis.CSDFREPL.connect(config, tell, async () => transport);

  // Assert
  assert.equal(got, transport);
  assert.deepEqual(loaded, [config]);
  assert.deepEqual(told, ["app.loadingChecker", "suggesting"]);
});
