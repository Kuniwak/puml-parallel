// How a page reaches the engine the page carries, compiled to WebAssembly,
// and the checker that suggests values, when the page has one: both run in
// a worker (worker.ts), which the page talks to by messages.
(function (ns: CsdfRepl) {
  "use strict";

  // ---- Starting the worker ----

  // startWorker starts a Web Worker running source, the script of the
  // worker, serving the page (serveWorker): it answers the port of the
  // worker, which passes on what each end sends.
  function startWorker(source: string): Port {
    const script = source + "\nCSDFREPL.serveWorker(CSDFREPL.workerScope(self));\n";
    const worker = new Worker(URL.createObjectURL(new Blob([script], { type: "text/javascript" })));
    const port: Port = { postMessage: (data) => worker.postMessage(data), onmessage: null };
    worker.onmessage = (event: MessageEvent<WorkerAnswer>) => port.onmessage?.(event);
    return port;
  }

  // startInThread runs source, the script of the worker, in the page
  // itself, where there is no Web Worker, as in jsdom: it answers what
  // stands in for the worker, whose messages go by turns of the event
  // loop as a worker's do; a slow checker holds up the page here.
  function startInThread(source: string): Port {
    (0, eval)(source);
    const worker: Port = { postMessage: (data) => setTimeout(() => scope.onmessage?.({ data }), 0), onmessage: null };
    const scope: WorkerScope = {
      postMessage: (data) => setTimeout(() => worker.onmessage?.({ data }), 0),
      onmessage: null,
      loadURL: (url) => new Promise((resolve, reject) => {
        const script = document.createElement("script");
        script.src = url;
        script.onload = resolve;
        script.onerror = () => reject(new Error("cannot load " + url));
        document.head.appendChild(script);
      }),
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
  async function workerTransport(start: (source: string) => Port, kit: Kit): Promise<Transport> {
    const worker = start(kit.source);
    const waiting = new Map<number, { resolve: (value: unknown) => void; reject: (error: Error) => void }>();
    let next = 0;
    worker.onmessage = ({ data }) => {
      const { resolve, reject } = waiting.get(data.id)!;
      waiting.delete(data.id);
      if (data.ok) resolve(data.value); else reject(new Error(data.error));
    };
    const call = <K extends keyof WorkerBodies>(kind: K, body: WorkerBodies[K]) => new Promise<unknown>((resolve, reject) => {
      const id = next++;
      waiting.set(id, { resolve, reject });
      worker.postMessage({ id, kind, body });
    });
    await call("engine", kit.engine);
    return {
      send: async (request) => JSON.parse(String(await call("send", JSON.stringify(request)))),
      // connect loads the checker of a page only when it has one.
      loadChecker: (config) => (config.go ? call("go", config.go) : call("python", config.python!)),
    };
  }

  // wasmTransport is the transport of the worker the page carries, in a
  // Web Worker where the browser has them, else in the page.
  function wasmTransport(): Promise<Transport> {
    const text = (id: string): string => {
      const element = document.getElementById(id);
      if (!element) throw new Error("the page has no #" + id);
      return element.textContent ?? "";
    };
    const start = typeof Worker === "function" ? startWorker : startInThread;
    return workerTransport(start, { source: text("csdfrepl-worker"), engine: text("csdfrepl-engine") });
  }

  const transports = { wasm: wasmTransport };

  // connect starts the engine engine() answers and, when config asks the
  // page to suggest values, its checker, telling the animator what it is
  // doing through tell; it answers the transport.
  async function connect(config: CheckerConfig, tell: Tell, engine: () => Promise<Transport>): Promise<Transport> {
    const transport = await engine();
    if (config.python || config.go) {
      tell.hint("app.loadingChecker");
      try {
        const started = performance.now();
        await transport.loadChecker(config);
        tell.suggesting(performance.now() - started);
      } catch (e) {
        tell.notice("suggest.unavailable", { message: String((e as { message?: unknown } | null)?.message || e) });
      }
    }
    return transport;
  }

  ns.transports = transports;
  ns.workerTransport = workerTransport;
  ns.startInThread = startInThread;
  ns.connect = connect;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
