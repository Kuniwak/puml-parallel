// The engine of the page, built from the work tree by the global setup,
// run in Node as a transport: the engine every page carries, without a
// page around it.
"use strict";

const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");
const zlib = require("node:zlib");
const { BUILD_DIR } = require("./setup.js");

let started = null;

// engine answers a transport to the engine, started once a process.
function engine() {
  if (!started) started = start();
  return started;
}

async function start() {
  vm.runInThisContext(fs.readFileSync(path.join(BUILD_DIR, "wasm_exec.js"), "utf8"));
  const wasm = zlib.gunzipSync(fs.readFileSync(path.join(BUILD_DIR, "engine.wasm.gz")));
  const go = new globalThis.Go();
  const { instance } = await WebAssembly.instantiate(wasm, go.importObject);
  go.run(instance);
  const handle = globalThis.csdfreplEngine.handle;
  return { send: async (request) => JSON.parse(handle(JSON.stringify(request))) };
}

// diagramConfig is what a page says of the diagram file, relative to the
// root of the work tree, to start a session of it.
function diagramConfig(file) {
  const { ROOT } = require("./setup.js");
  // The page carries the diagram as bytes, which JSON writes in base64.
  return { path: path.basename(file), diagram: fs.readFileSync(path.join(ROOT, file)).toString("base64") };
}

module.exports = { engine, diagramConfig };
