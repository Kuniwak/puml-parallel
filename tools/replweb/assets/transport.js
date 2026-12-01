// How a page reaches the engine: the engine the page carries, compiled to
// WebAssembly, and the Python that suggests values, when the page does.
(function (ns) {
  "use strict";

  // ---- Transports ----

  async function wasmTransport() {
    const encoded = document.getElementById("csdfrepl-engine").textContent.trim();
    const bytes = Uint8Array.from(atob(encoded), (c) => c.charCodeAt(0));
    const stream = new Blob([bytes]).stream().pipeThrough(new DecompressionStream("gzip"));
    const wasm = await new Response(stream).arrayBuffer();
    const go = new window.Go();
    const { instance } = await WebAssembly.instantiate(wasm, go.importObject);
    go.run(instance);
    const engine = window.csdfreplEngine;
    return { send: async (request) => JSON.parse(engine.handle(JSON.stringify(request))) };
  }

  const transports = { wasm: wasmTransport };

  // ---- Python ----

  // pyodides are the Pyodides started, by the URL each was loaded from:
  // the animators of a page share one.
  const pyodides = new Map();

  // loadPython keeps python.files in the Pyodide of python.url, which it
  // starts the first time it is asked, setting globalThis.csdfreplChecker,
  // the host the engine asks csdfbmc next through (pyhost.Global), with
  // python's checker as the page's own.
  async function loadPython(python) {
    if (!pyodides.has(python.url)) pyodides.set(python.url, startPyodide(python));
    const { writeFile } = await pyodides.get(python.url);
    for (const [path, text] of Object.entries(python.files)) writeFile(path, text);
  }

  async function startPyodide(python) {
    if (!window.loadPyodide) {
      await new Promise((resolve, reject) => {
        const script = document.createElement("script");
        script.src = python.url + "pyodide.js";
        script.onload = resolve;
        script.onerror = () => reject(new Error("cannot load " + script.src));
        document.head.appendChild(script);
      });
    }
    const py = await window.loadPyodide({ indexURL: python.url });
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
    window.csdfreplChecker = {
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

  // connect starts the engine engine() answers and, when config asks the
  // page to suggest values, the Python python(config.python) loads,
  // telling the animator what it is doing through tell; it answers the
  // transport.
  async function connect(config, tell, engine, python) {
    const transport = engine();
    if (config.python) {
      tell.hint("app.loadingChecker");
      try {
        const started = performance.now();
        await python(config.python);
        tell.suggesting(performance.now() - started);
      } catch (e) {
        tell.notice("suggest.unavailable", { message: String(e && e.message ? e.message : e) });
      }
    }
    return transport;
  }

  ns.transports = transports;
  ns.loadPython = loadPython;
  ns.connect = connect;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || {});
