// The worker of a page: it runs the engine, compiled to WebAssembly, and
// the checker that suggests values, when the page has one, apart from the
// page, so that a slow checker holds up the worker and not the page. The
// engine calls the checker synchronously, which it can since both run
// here.
(function (ns) {
  "use strict";

  // gunzipBase64 is the bytes gzipped in base64 in text.
  async function gunzipBase64(text) {
    const bytes = Uint8Array.from(atob(text.trim()), (c) => c.charCodeAt(0));
    const stream = new Blob([bytes]).stream().pipeThrough(new DecompressionStream("gzip"));
    return new Response(stream).arrayBuffer();
  }

  // runGo runs the WebAssembly wasm with the wasm_exec.js class Go, and
  // answers globalThis[name], which it sets.
  async function runGo(Go, wasm, name) {
    const go = new Go();
    const { instance } = await WebAssembly.instantiate(wasm, go.importObject);
    go.run(instance);
    return globalThis[name];
  }

  // serveWorker answers, in scope, the messages a page's transport
  // (workerTransport) sends: {id, kind, body}, answered {id, ok, value} or
  // {id, ok: false, error}. scope is the worker's global (workerScope) or
  // one standing in for it: its postMessage answers, it is given
  // onmessage, and loadURL(url) and loadScript(text) run a script. The
  // kinds are:
  //   engine: starts the engine, the WebAssembly gzipped in base64 body.
  //   send: answers the request JSON body as the engine does.
  //   python: keeps body.files in the Pyodide of body.url, started the
  //     first time, and sets globalThis.csdfreplChecker, the host the
  //     engine asks csdfbmc next through (checkerhost.Global), with body's
  //     checker as the page's own.
  //   go: runs the Go glue compiled to WebAssembly (body.wasm, gzipped in
  //     base64) with its own wasm_exec.js (body.glue), and sets
  //     globalThis.csdfreplChecker to the host it sets (gocheck.Serve), with
  //     body.checker as the page's own.
  // The wasm_exec.js of the engine is run before serveWorker, its Go the
  // engine's.
  function serveWorker(scope) {
    const EngineGo = globalThis.Go;
    let engine = null;
    const pyodides = new Map();

    async function startPyodide(python) {
      if (!globalThis.loadPyodide) await scope.loadURL(python.url + "pyodide.js");
      const py = await globalThis.loadPyodide({ indexURL: python.url });
      const writeFile = (path, text) => {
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
      const run = (args) => inprocess.run(args, sessions);
      globalThis.csdfreplChecker = {
        checker: JSON.stringify(python.checker),
        writeFile,
        remove: (path) => py.FS.unlink(path),
        run: (args) => {
          const result = run(py.toPy(args));
          const [code, stdout, stderr] = result.toJs();
          result.destroy();
          return JSON.stringify({ code, stdout, stderr });
        },
      };
      return { writeFile };
    }

    const kinds = {
      engine: async (wasm) => { engine = await runGo(EngineGo, await gunzipBase64(wasm), "csdfreplEngine"); },
      send: (request) => engine.handle(request),
      python: async (python) => {
        if (!pyodides.has(python.url)) pyodides.set(python.url, startPyodide(python));
        const { writeFile } = await pyodides.get(python.url);
        for (const [path, text] of Object.entries(python.files)) writeFile(path, text);
      },
      go: async (go) => {
        await scope.loadScript(go.glue);
        const GlueGo = globalThis.Go;
        globalThis.Go = EngineGo;
        const host = await runGo(GlueGo, await gunzipBase64(go.wasm), "csdfbmcGo");
        const { writeFile, remove, run } = host;
        globalThis.csdfreplChecker = { checker: JSON.stringify(go.checker), writeFile, remove, run };
      },
    };

    scope.onmessage = async ({ data }) => {
      const { id, kind, body } = data;
      try {
        if (!kinds[kind]) throw new Error("the worker knows no message " + kind);
        scope.postMessage({ id, ok: true, value: await kinds[kind](body) });
      } catch (e) {
        scope.postMessage({ id, ok: false, error: String(e && e.message ? e.message : e) });
      }
    };
  }

  // workerScope is the scope serveWorker serves in a Web Worker whose
  // global is self.
  function workerScope(self) {
    const loadURL = async (url) => self.importScripts(url);
    return {
      postMessage: (data) => self.postMessage(data),
      set onmessage(f) { self.onmessage = f; },
      loadURL,
      loadScript: (text) => loadURL(URL.createObjectURL(new Blob([text], { type: "text/javascript" }))),
    };
  }

  ns.serveWorker = serveWorker;
  ns.workerScope = workerScope;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || {});
