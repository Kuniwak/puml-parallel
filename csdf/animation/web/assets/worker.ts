// The worker of a page: it runs the engine, compiled to WebAssembly, and
// the checker that suggests values, when the page has one, apart from the
// page, so that a slow checker holds up the worker and not the page. The
// engine calls the checker synchronously, which it can since both run
// here.

// GoClass is the class Go of a wasm_exec.js, which runs a Go program
// compiled to WebAssembly.
interface GoClass {
  new (): { importObject: WebAssembly.Imports; run(instance: WebAssembly.Instance): Promise<void> };
}

// Engine is what the engine sets as csdfreplEngine: handle answers a
// request JSON as the engine does.
interface Engine {
  handle(request: string): string;
}

// CheckerHost is the host of a checker: it writes and removes its files,
// and runs csdfirbmc next with args, answering {code, stdout, stderr} in
// JSON.
interface CheckerHost {
  writeFile(path: string, text: string): void;
  remove(path: string): void;
  run(args: string[]): string;
}

// Checker is a checker, as package web writes it (bmc.Checker); go_module
// names a Go glue's.
interface Checker {
  go_module?: string;
}

// PyObject is an object of Python in Pyodide, which the worker only
// hands back to Python.
type PyObject = { readonly pyObject: never };

// PyResult is what csdfbmc.inprocess.run answers: the exit code, stdout
// and stderr of a run, as a tuple of Python's.
interface PyResult {
  toJs(): [number, string, string];
  destroy(): void;
}

// PyInprocess is the module csdfbmc.inprocess, which runs the glue's
// commands in Pyodide.
interface PyInprocess {
  Sessions(explorerOf: PyObject): PyObject;
  run(args: PyObject, sessions: PyObject): PyResult;
}

interface Pyodide {
  FS: {
    mkdirTree(path: string): void;
    writeFile(path: string, text: string): void;
    unlink(path: string): void;
    chdir(path: string): void;
  };
  pyimport(name: "sys"): { path: { insert(index: number, path: string): void } };
  pyimport(name: "csdfbmc.inprocess"): PyInprocess;
  pyimport(name: "csdfbmc.next"): { explorer_of: PyObject };
  toPy(value: unknown): PyObject;
}

declare var Go: GoClass;
declare var loadPyodide: ((options: { indexURL: string }) => Promise<Pyodide>) | undefined;
declare var csdfreplChecker: {
  checker: string;
  writeFile(path: string, text: string, checker?: string): void;
  remove(path: string, checker?: string): void;
  run(args: string[], checker?: string): string;
};

(function (ns: CsdfRepl) {
  "use strict";

  // gunzipBase64 is the bytes gzipped in base64 in text.
  async function gunzipBase64(text: string): Promise<ArrayBuffer> {
    const bytes = Uint8Array.from(atob(text.trim()), (c) => c.charCodeAt(0));
    const stream = new Blob([bytes]).stream().pipeThrough(new DecompressionStream("gzip"));
    return new Response(stream).arrayBuffer();
  }

  // runGo runs the WebAssembly wasm with the wasm_exec.js class Go, and
  // answers global[name], which it sets in global, the global it runs in.
  async function runGo<T>(Go: GoClass, wasm: ArrayBuffer, global: Record<string, unknown>, name: string): Promise<T> {
    const go = new Go();
    const { instance } = await WebAssembly.instantiate(wasm, go.importObject);
    go.run(instance);
    return global[name] as T;
  }

  // ownGlobal is a global of its own over globalThis: it reads what it was
  // given, else globalThis's, and keeps what is set in it, so that a
  // wasm_exec.js run in it (runInOwnGlobal) sets its Go and its shims
  // (fs, process, ...) there and leaves the engine's as they are.
  function ownGlobal(): Record<string | symbol, unknown> {
    const own: Record<string | symbol, unknown> = {};
    return new Proxy(own, {
      get: (_, key) => (key in own ? own[key] : Reflect.get(globalThis, key)),
      set: (_, key, value) => { own[key] = value; return true; },
      has: (_, key) => key in own || key in globalThis,
    });
  }

  // runInOwnGlobal runs the script text with globalThis, self and window
  // read as global.
  function runInOwnGlobal(text: string, global: Record<string | symbol, unknown>): void {
    new Function("globalThis", "self", "window", text)(global, global, global);
  }

  // serveWorker answers, in scope, the messages a page's transport
  // (workerTransport) sends: {id, kind, body}, answered {id, ok, value} or
  // {id, ok: false, error}. scope is the worker's global (workerScope) or
  // one standing in for it: its postMessage answers, it is given
  // onmessage, and loadURL(url) runs the script at url. The
  // kinds are:
  //   engine: starts the engine, the WebAssembly gzipped in base64 body.
  //   send: answers the request JSON body as the engine does.
  //   python: keeps body.files in the Pyodide of body.url, started the
  //     first time, the host of the checkers of Python.
  //   go: runs the Go glue compiled to WebAssembly (body.wasm, gzipped in
  //     base64) with its own wasm_exec.js (body.glue) in a global of its
  //     own (ownGlobal), once a glue, the host it sets (gocheck.Serve) that
  //     of the checker body.checker, by its go_module.
  // Either sets globalThis.csdfreplChecker, through which the engine asks
  // csdfirbmc next: its checker is the one first loaded, the page's own, and
  // its methods ask the host of the checker they are given last, as JSON
  // (checkerhost.GlobalFor), and of the page's own when given none
  // (checkerhost.Global), throwing when that checker is not loaded. The wasm_exec.js of the
  // engine is run before serveWorker, its Go the engine's.
  function serveWorker(scope: WorkerScope): void {
    const EngineGo = globalThis.Go;
    let engine: Engine | null = null;
    const pyodides = new Map<string, Promise<{ writeFile(path: string, text: string): void }>>();
    // glues are the hosts of the Go glues started, by their WebAssembly.
    const glues = new Map<string, Promise<CheckerHost>>();
    // hosts are the hosts of the checkers, by hostKey.
    const hosts = new Map<string, CheckerHost>();
    const hostKey = (checker: Checker) => (checker.go_module ? "go " + checker.go_module : "python");
    let first: string | null = null;
    // hostOf is the host of the checker given as JSON, or of the page's
    // own (first) when none is given, as a session naming no checker asks.
    function hostOf(checker?: string): CheckerHost {
      const host = hosts.get(checker ? hostKey(JSON.parse(checker)) : first!);
      if (!host) throw new Error("the checker " + checker + " is not loaded in the page");
      return host;
    }

    // keep keeps host as the host of checker, setting csdfreplChecker the
    // first time.
    function keep(checker: Checker, host: CheckerHost): void {
      hosts.set(hostKey(checker), host);
      if (first !== null) return;
      first = hostKey(checker);
      globalThis.csdfreplChecker = {
        checker: JSON.stringify(checker),
        writeFile: (path, text, c) => hostOf(c).writeFile(path, text),
        remove: (path, c) => hostOf(c).remove(path),
        run: (args, c) => hostOf(c).run(args),
      };
    }

    async function startPyodide(python: PythonConfig) {
      if (!globalThis.loadPyodide) await scope.loadURL(python.url + "pyodide.js");
      const py = await globalThis.loadPyodide!({ indexURL: python.url });
      const writeFile = (path: string, text: string) => {
        const dir = path.slice(0, path.lastIndexOf("/"));
        if (dir) py.FS.mkdirTree(dir);
        py.FS.writeFile(path, text);
      };
      for (const [path, text] of Object.entries(python.files)) writeFile(path, text);
      py.FS.mkdirTree(python.work);
      py.FS.chdir(python.work);
      const sys = py.pyimport("sys");
      sys.path.insert(0, python.lib);
      sys.path.insert(0, python.work);
      const inprocess = py.pyimport("csdfbmc.inprocess");
      const sessions = inprocess.Sessions(py.pyimport("csdfbmc.next").explorer_of);
      const run = (args: PyObject) => inprocess.run(args, sessions);
      keep(python.checker as Checker, {
        writeFile,
        remove: (path) => py.FS.unlink(path),
        run: (args) => {
          const result = run(py.toPy(args));
          const [code, stdout, stderr] = result.toJs();
          result.destroy();
          return JSON.stringify({ code, stdout, stderr });
        },
      });
      return { writeFile };
    }

    async function startGlue(go: GoConfig): Promise<CheckerHost> {
      const global = ownGlobal();
      runInOwnGlobal(go.glue, global);
      return runGo<CheckerHost>(global.Go as GoClass, await gunzipBase64(go.wasm), global, "csdfbmcGo");
    }

    const kinds: { [K in keyof WorkerBodies]: (body: WorkerBodies[K]) => unknown } = {
      engine: async (wasm: string) => {
        engine = await runGo<Engine>(EngineGo, await gunzipBase64(wasm), globalThis as unknown as Record<string, unknown>, "csdfreplEngine");
      },
      send: (request: string) => engine!.handle(request),
      python: async (python: PythonConfig) => {
        if (!pyodides.has(python.url)) pyodides.set(python.url, startPyodide(python));
        const { writeFile } = await pyodides.get(python.url)!;
        for (const [path, text] of Object.entries(python.files)) writeFile(path, text);
      },
      go: async (go: GoConfig) => {
        if (!glues.has(go.wasm)) glues.set(go.wasm, startGlue(go));
        keep(go.checker as Checker, await glues.get(go.wasm)!);
      },
    };

    scope.onmessage = async ({ data }) => {
      const { id, kind, body } = data;
      try {
        // The body is the page's, sent with its kind (WorkerBodies).
        const serve = (kinds as Record<string, ((body: unknown) => unknown) | undefined>)[kind];
        if (!serve) throw new Error("the worker knows no message " + kind);
        scope.postMessage({ id, ok: true, value: await serve(body) });
      } catch (e) {
        scope.postMessage({ id, ok: false, error: String((e as { message?: unknown } | null)?.message || e) });
      }
    };
  }

  // workerScope is the scope serveWorker serves in a Web Worker whose
  // global is self.
  function workerScope(self: WorkerSelf): WorkerScope {
    return {
      postMessage: (data) => self.postMessage(data),
      set onmessage(f: WorkerScope["onmessage"]) { self.onmessage = f as ((event: MessageEvent) => void) | null; },
      loadURL: async (url) => self.importScripts(url),
    };
  }

  ns.serveWorker = serveWorker;
  ns.workerScope = workerScope;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
