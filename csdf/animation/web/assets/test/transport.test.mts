// How a page reaches the engine and the checker: through a worker, here
// one standing in for it, and the worker itself, in a scope of the test's.
import { test, type TestContext } from "node:test";
import assert from "node:assert/strict";
import zlib from "node:zlib";

import "../transport.ts";
import "../worker.ts";
const { workerTransport, serveWorker } = globalThis.CSDFREPL;

// FakeHost is the host of a checker a fake glue sets, keeping the files
// written to it.
type FakeHost = CheckerHost & { files: Record<string, string> };

// g is the global, as the worker and the fakes here read and set it.
const g = globalThis as unknown as Record<string, unknown> & {
  loadPyodide?: () => Promise<unknown>;
  csdfreplChecker?: typeof csdfreplChecker;
  Go: unknown;
  fs: unknown;
  fakeHosts: Record<string, FakeHost>;
  fakeStarts: { n: number };
  csdfbmcGo?: unknown;
};

// fakePyodide is a Pyodide that keeps the files written to it in files.
function fakePyodide(files: Record<string, string>) {
  return {
    FS: { mkdirTree() {}, writeFile(path: string, text: string) { files[path] = text; }, chdir() {}, unlink() {} },
    pyimport(name: string) {
      if (name === "sys") return { path: { insert() {} } };
      if (name === "csdfbmc.inprocess") return { Sessions: () => ({}), run() {} };
      return { explorer_of: null };
    },
    toPy: (x: unknown) => x,
  };
}

const pythonOf = (file: string) => ({ url: "https://pyodide/", checker: { checks: file }, work: "/work", lib: "/lib", files: { ["/work/" + file]: "TYPES = {}" } });

// served is a scope serveWorker serves in, whose answers it keeps, and
// ask, which sends it a message and answers its answer.
function served() {
  const answers = new Map<number, (answer: WorkerAnswer) => void>();
  const scope: WorkerScope = { postMessage: (data) => answers.get(data.id)!(data), onmessage: null, loadURL: async () => {} };
  serveWorker(scope);
  let next = 0;
  const ask = (kind: string, body: unknown) => new Promise<WorkerAnswer>((resolve) => {
    const id = next++;
    answers.set(id, resolve);
    scope.onmessage!({ data: { id, kind, body } });
  });
  return ask;
}

test("a transport through a worker starts the engine in it and sends each request there", async () => {
  // Setup: a worker whose engine answers the command it is sent.
  const sources: string[] = [];
  const kinds: string[] = [];
  const start = (source: string) => {
    sources.push(source);
    const port: Port = {
      postMessage({ id, kind, body }) {
        kinds.push(kind);
        const value = kind === "send" ? JSON.stringify({ ok: true, command: JSON.parse(body as string).command }) : undefined;
        setTimeout(() => port.onmessage!({ data: { id, ok: true, value } }), 0);
      },
      onmessage: null,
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
    const port: Port = { postMessage: ({ id }) => setTimeout(() => port.onmessage!({ data: { id, ok: false, error: "no engine" } }), 0), onmessage: null };
    return port;
  };

  // Execute, Assert
  await assert.rejects(workerTransport(start, { source: "", engine: "" }), /no engine/);
});

test("animators of one page loading their Python load Pyodide once in the worker and keep the files of each", async () => {
  // Setup
  const files: Record<string, string> = {};
  let loads = 0;
  g.loadPyodide = async () => { loads++; return fakePyodide(files); };
  const ask = served();

  // Execute
  const answers = await Promise.all([ask("python", pythonOf("a.py")), ask("python", pythonOf("b.py"))]);

  // Assert
  assert.deepEqual(answers.map((a) => a.ok), [true, true]);
  assert.equal(loads, 1);
  assert.deepEqual(Object.keys(files).sort(), ["/work/a.py", "/work/b.py"]);
  assert.equal(JSON.parse(g.csdfreplChecker!.checker).checks, "a.py");
  delete g.loadPyodide;
  delete g.csdfreplChecker;
});

test("a worker answers a kind of message it does not know with an error", async () => {
  // Execute
  const answer = await served()("nothing", {});

  // Assert
  assert.equal(answer.ok, false);
  assert.match(answer.ok ? "" : answer.error, /nothing/);
});

// emptyWasm is a WebAssembly module of nothing, gzipped in base64.
const emptyWasm = zlib.gzipSync(Buffer.from([0, 0x61, 0x73, 0x6d, 1, 0, 0, 0])).toString("base64");

// fakeGlue is a wasm_exec.js whose Go sets, as gocheck.Serve does, the
// host g.fakeHosts[name] in the global it is run in, and sets the
// shims fs and Go of its own there.
const fakeGlue = (name: string) => "globalThis.fs = 'the glue\\'s fs'; globalThis.Go = class { constructor() { this.importObject = {}; } " +
  "run() { globalThis.fakeStarts.n++; globalThis.csdfbmcGo = globalThis.fakeHosts[" + JSON.stringify(name) + "]; } };";

// fakeHost is a host answering run with its name, recording the files
// written to it.
function fakeHost(name: string): FakeHost {
  const host: FakeHost = { files: {}, writeFile: (path, text) => { host.files[path] = text; }, remove() {}, run: (args) => JSON.stringify({ code: 0, stdout: name + " " + args.join(" "), stderr: "" }) };
  return host;
}

// withFakeGlobals sets the globals a fake glue reads, restored after t.
function withFakeGlobals(t: TestContext): void {
  const saved = { Go: g.Go, fs: g.fs };
  g.Go = class EngineGo {};
  g.fs = "the engine's fs";
  g.fakeHosts = { a: fakeHost("a"), b: fakeHost("b") };
  g.fakeStarts = { n: 0 };
  t.after(() => {
    Object.assign(globalThis, saved);
    for (const name of ["fakeHosts", "fakeStarts", "csdfbmcGo", "csdfreplChecker"]) delete g[name];
  });
}

test("a worker runs the Go glue in a global of its own, leaving the engine's Go and shims as they are", async (t) => {
  // Setup
  withFakeGlobals(t);
  const ask = served();

  // Execute
  const answer = await ask("go", { wasm: emptyWasm, glue: fakeGlue("a"), checker: { go_module: "a" } });
  const result = JSON.parse(g.csdfreplChecker!.run(["next", "d.json", "--initial"]));

  // Assert
  assert.equal(answer.ok, true, answer.ok ? "" : answer.error);
  assert.equal(result.stdout, "a next d.json --initial");
  assert.deepEqual(JSON.parse(g.csdfreplChecker!.checker), { go_module: "a" });
  assert.equal((g.Go as { name: string }).name, "EngineGo");
  assert.equal(g.fs, "the engine's fs");
  assert.equal(g.csdfbmcGo, undefined);
});

test("a worker keeps a host per Go glue, started once, and asks the one of the checker it is asked with", async (t) => {
  // Setup
  withFakeGlobals(t);
  const ask = served();
  const a = { wasm: emptyWasm, glue: fakeGlue("a"), checker: { go_module: "a" } };
  const b = { wasm: emptyWasm + " ", glue: fakeGlue("b"), checker: { go_module: "b" } };

  // Execute
  await ask("go", a);
  await ask("go", b);
  await ask("go", a);
  const checker = g.csdfreplChecker!;
  checker.writeFile("/d.json", "{}", JSON.stringify(b.checker));
  const answers = [undefined, a.checker, b.checker].map((c) => JSON.parse(checker.run(["next"], c && JSON.stringify(c))).stdout);

  // Assert
  assert.equal(g.fakeStarts.n, 2);
  assert.deepEqual(answers, ["a next", "a next", "b next"]);
  assert.deepEqual(g.fakeHosts.b.files, { "/d.json": "{}" });
  assert.deepEqual(g.fakeHosts.a.files, {});
});

test("a transport loads the checker of the page's Go glue through the worker", async () => {
  // Setup
  const sent: WorkerRequest[] = [];
  const start = () => {
    const port: Port = { postMessage: (m) => { sent.push(m); setTimeout(() => port.onmessage!({ data: { id: m.id, ok: true, value: undefined } }), 0); }, onmessage: null };
    return port;
  };
  const transport = await workerTransport(start, { source: "", engine: "" });
  const go: GoConfig = { wasm: "w", glue: "g", checker: { go_module: "module" } };

  // Execute
  await transport.loadChecker({ go });

  // Assert
  assert.deepEqual(sent.map((m) => [m.kind, m.body]), [["engine", ""], ["go", go]]);
});

test("connect loads the checker of a page suggesting with the Go glue", async () => {
  // Setup
  const told: string[] = [];
  const loaded: CheckerConfig[] = [];
  const tell: Tell = { hint: (id) => told.push(id), suggesting: () => told.push("suggesting"), notice: (id) => told.push(id) };
  const transport = { loadChecker: async (config: CheckerConfig) => loaded.push(config) } as unknown as Transport;
  const config = { go: { checker: { go_module: "module" } } as GoConfig };

  // Execute
  const got = await globalThis.CSDFREPL.connect(config, tell, async () => transport);

  // Assert
  assert.equal(got, transport);
  assert.deepEqual(loaded, [config]);
  assert.deepEqual(told, ["app.loadingChecker", "suggesting"]);
});

test("the scope of a Web Worker passes on to the worker's global what serveWorker does with it", async () => {
  type Act = (scope: WorkerScope, self: WorkerSelf, calls: unknown[][]) => unknown;
  const tests: Record<string, { act: Act; want: unknown[][] }> = {
    "postMessage posts": { act: (scope) => scope.postMessage("a" as unknown as WorkerAnswer), want: [["postMessage", "a"]] },
    "onmessage is the global's": {
      act: (scope, self, calls) => { scope.onmessage = (m) => calls.push(["onmessage", m]); self.onmessage!("m" as unknown as MessageEvent); },
      want: [["onmessage", "m"]],
    },
    "loadURL imports the script": { act: (scope) => scope.loadURL("https://x/pyodide.js"), want: [["importScripts", "https://x/pyodide.js"]] },
  };
  for (const [name, { act, want }] of Object.entries(tests)) {
    // Setup
    const calls: unknown[][] = [];
    const self: WorkerSelf = { postMessage: (d) => calls.push(["postMessage", d]), importScripts: (u) => calls.push(["importScripts", u]), onmessage: null };
    const scope = globalThis.CSDFREPL.workerScope(self);

    // Execute
    await act(scope, self, calls);

    // Assert
    assert.deepEqual(calls, want, name);
  }
});

test("a worker asked for a checker it has not loaded says so", async (t) => {
  // Setup
  withFakeGlobals(t);
  const ask = served();
  await ask("go", { wasm: emptyWasm, glue: fakeGlue("a"), checker: { go_module: "a" } });

  // Execute, Assert
  assert.throws(() => g.csdfreplChecker!.run(["next"], JSON.stringify({ go_module: "c" })), /checker .*"go_module":"c".* is not loaded/);
});
