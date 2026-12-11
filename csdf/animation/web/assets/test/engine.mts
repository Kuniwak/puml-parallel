// The engine of the page, built from the work tree by the global setup,
// run in Node as a transport: the engine every page carries, without a
// page around it.
import fs from "node:fs";
import path from "node:path";
import vm from "node:vm";
import zlib from "node:zlib";
import { BUILD_DIR } from "./setup.mts";
import { drawn, pageOf } from "./harness.mts";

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

// diagramConfig is what the page csdfreplweb writes says of the diagram
// file, relative to the root of the work tree, to start a session of it:
// the diagram and its clauses lifted through the glue of its language, as
// csdfreplweb lifted them, the browser holding no glue.
export function diagramConfig(file: string): PageConfig {
  const html = pageOf(file, drawn(file));
  const config = /<script type="application\/json" id="csdfrepl-config">([^<]*)<\/script>/.exec(html);
  if (!config) throw new Error("the page of " + file + " holds no csdfrepl-config");
  return JSON.parse(config[1]) as PageConfig;
}
