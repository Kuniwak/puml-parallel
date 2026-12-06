// The engine of the page, built from the work tree by the global setup,
// run in Node as a transport: the engine every page carries, without a
// page around it.
import fs from "node:fs";
import path from "node:path";
import vm from "node:vm";
import zlib from "node:zlib";
import { BUILD_DIR, ROOT } from "./setup.mts";

let started: Promise<Transport> | null = null;

// engine answers a transport to the engine, started once a process.
export function engine(): Promise<Transport> {
  if (!started) started = start();
  return started;
}

async function start(): Promise<Transport> {
  vm.runInThisContext(fs.readFileSync(path.join(BUILD_DIR, "wasm_exec.js"), "utf8"));
  const wasm = zlib.gunzipSync(fs.readFileSync(path.join(BUILD_DIR, "engine.wasm.gz")));
  const go = new globalThis.Go();
  const { instance } = await WebAssembly.instantiate(wasm, go.importObject);
  go.run(instance);
  const handle = (globalThis as unknown as { csdfreplEngine: { handle(request: string): string } }).csdfreplEngine.handle;
  return { send: async (request: EngineRequest) => JSON.parse(handle(JSON.stringify(request))) } as Transport;
}

// diagramConfig is what a page says of the diagram file, relative to the
// root of the work tree, to start a session of it.
export function diagramConfig(file: string): PageConfig {
  // The page carries the diagram as bytes, which JSON writes in base64.
  return { path: path.basename(file), diagram: fs.readFileSync(path.join(ROOT, file)).toString("base64") } as PageConfig;
}
