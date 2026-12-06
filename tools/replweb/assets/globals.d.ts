// The globals the scripts of a page share. Each script is a script, not a
// module, and puts what it defines in globalThis.CSDFREPL, which the
// scripts after it read; CsdfRepl is what they put there, each script
// adding what it defines.

// Messages are the words of the page (messages.ts): by language, by
// message ID.
type Messages = { en: Record<string, string> } & Record<string, Record<string, string>>;

// Args are what a message fills its {name} slots with.
type Args = Record<string, unknown>;

// WorkerRequest is a message the page sends the worker, WorkerAnswer the
// worker's answer to it.
interface WorkerRequest {
  id: number;
  kind: string;
  body: unknown;
}
type WorkerAnswer = { id: number; ok: true; value: unknown } | { id: number; ok: false; error: string };

// Port is the page's end of the worker: a Web Worker, or what stands in
// for one.
interface Port {
  postMessage(data: WorkerRequest): void;
  onmessage: ((event: { data: WorkerAnswer }) => void) | null;
}

// WorkerScope is the worker's end: its postMessage answers the page, it is
// given onmessage, and loadURL(url) runs the script at url.
interface WorkerScope {
  postMessage(data: WorkerAnswer): void;
  onmessage: ((event: { data: WorkerRequest }) => void) | null;
  loadURL(url: string): Promise<unknown>;
}

// Kit is what starts the worker: its script and the engine, the
// WebAssembly gzipped in base64.
interface Kit {
  source: string;
  engine: string;
}

// CheckerConfig is the checker a page suggests values with, if any: its
// python or its go.
interface CheckerConfig {
  python?: PythonConfig;
  go?: GoConfig;
}

// Transport is how the page reaches the engine and the checker.
interface Transport {
  send(request: EngineRequest): Promise<unknown>;
  loadChecker(config: CheckerConfig): Promise<unknown>;
}

// Tell is what connect tells the animator of what it is doing.
interface Tell {
  hint(id: string): void;
  suggesting(milliseconds: number): void;
  notice(id: string, args?: Args): void;
}

interface CsdfRepl {
  // words.ts
  translate(language: string, id: string, args?: Args): string;

  // transport.ts
  transports: Record<string, () => Promise<Transport>>;
  workerTransport(start: (source: string) => Port, kit: Kit): Promise<Transport>;
  startInThread(source: string): Port;
  connect(config: CheckerConfig, tell: Tell, engine: () => Promise<Transport>): Promise<Transport>;

  // worker.js
  serveWorker(scope: WorkerScope): void;

  // app.js
  createRepl(options: { root: HTMLElement; config: PageConfig; language: string }): Repl;
}

// Repl is an animator (app.js): start takes what answers the transport it
// talks to the engine through.
interface Repl {
  start(connect: (tell: Tell) => Promise<Transport>): unknown;
}

declare var CSDFREPL: CsdfRepl;
// module is CommonJS's, where Node's tests load a script; a page has none.
declare var module: { exports: unknown } | undefined;
declare var CSDFREPL_MESSAGES: Messages;
// csdfrepl is the animator of the page csdfreplweb writes (page.ts).
declare var csdfrepl: Repl | undefined;
