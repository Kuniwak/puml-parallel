// How a page reaches the engine the page carries, compiled to WebAssembly,
// and the checker that suggests values, when the page has one: both run in
// a worker (worker.js), which the page talks to by messages.
(function (ns) {
  "use strict";

  // ---- Starting the worker ----

  // startWorker starts a Web Worker running source, the script of the
  // worker, serving the page (serveWorker): it answers the worker.
  function startWorker(source) {
    const script = source + "\nCSDFREPL.serveWorker(CSDFREPL.workerScope(self));\n";
    return new Worker(URL.createObjectURL(new Blob([script], { type: "text/javascript" })));
  }

  // startInThread runs source, the script of the worker, in the page
  // itself, where there is no Web Worker, as in jsdom: it answers what
  // stands in for the worker, whose messages go by turns of the event
  // loop as a worker's do; a slow checker holds up the page here.
  function startInThread(source) {
    (0, eval)(source);
    const worker = { postMessage: (data) => setTimeout(() => scope.onmessage({ data }), 0) };
    const scope = {
      postMessage: (data) => setTimeout(() => worker.onmessage({ data }), 0),
      loadURL: (url) => new Promise((resolve, reject) => {
        const script = document.createElement("script");
        script.src = url;
        script.onload = resolve;
        script.onerror = () => reject(new Error("cannot load " + url));
        document.head.appendChild(script);
      }),
      loadScript: async (text) => (0, eval)(text),
    };
    ns.serveWorker(scope);
    return worker;
  }

  // ---- Transports ----

  // workerTransport starts the worker start(kit.source) answers and the
  // engine in it, the WebAssembly gzipped in base64 kit.engine: it
  // answers the transport, whose send(request) answers the engine's
  // response and loadChecker(config) loads the checker config names, its
  // python or its go, in the worker.
  async function workerTransport(start, kit) {
    const worker = start(kit.source);
    const waiting = new Map();
    let next = 0;
    worker.onmessage = ({ data }) => {
      const { resolve, reject } = waiting.get(data.id);
      waiting.delete(data.id);
      if (data.ok) resolve(data.value); else reject(new Error(data.error));
    };
    const call = (kind, body) => new Promise((resolve, reject) => {
      const id = next++;
      waiting.set(id, { resolve, reject });
      worker.postMessage({ id, kind, body });
    });
    await call("engine", kit.engine);
    return {
      send: async (request) => JSON.parse(await call("send", JSON.stringify(request))),
      loadChecker: (config) => (config.go ? call("go", config.go) : call("python", config.python)),
    };
  }

  // wasmTransport is the transport of the worker the page carries, in a
  // Web Worker where the browser has them, else in the page.
  function wasmTransport() {
    const text = (id) => document.getElementById(id).textContent;
    const start = typeof Worker === "function" ? startWorker : startInThread;
    return workerTransport(start, { source: text("csdfrepl-worker"), engine: text("csdfrepl-engine") });
  }

  const transports = { wasm: wasmTransport };

  // connect starts the engine engine() answers and, when config asks the
  // page to suggest values, its checker, telling the animator what it is
  // doing through tell; it answers the transport.
  async function connect(config, tell, engine) {
    const transport = await engine();
    if (config.python || config.go) {
      tell.hint("app.loadingChecker");
      try {
        const started = performance.now();
        await transport.loadChecker(config);
        tell.suggesting(performance.now() - started);
      } catch (e) {
        tell.notice("suggest.unavailable", { message: String(e && e.message ? e.message : e) });
      }
    }
    return transport;
  }

  ns.transports = transports;
  ns.workerTransport = workerTransport;
  ns.connect = connect;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || {});
