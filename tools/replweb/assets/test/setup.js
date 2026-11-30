// The global setup of the tests of the pages' JavaScript: it builds, once
// a run, csdfreplweb, csdftutorial and the engine from the work tree into
// BUILD_DIR, from which the tests write the pages they open.
"use strict";

const { execFileSync } = require("node:child_process");
const fs = require("node:fs");
const path = require("node:path");

const ROOT = path.resolve(__dirname, "../../../..");
const BUILD_DIR = path.join(ROOT, "node_modules", ".cache", "csdf-web-test");

function globalSetup() {
  fs.mkdirSync(BUILD_DIR, { recursive: true });
  const go = (args, env) => execFileSync("go", args, { cwd: ROOT, stdio: ["ignore", "ignore", "inherit"], env: { ...process.env, ...env } });
  go(["build", "-o", path.join(BUILD_DIR, "csdfreplweb"), "./tools/csdfreplweb"]);
  go(["build", "-o", path.join(BUILD_DIR, "csdftutorial"), "./tools/csdftutorial"]);
  go(["run", "./tools/replweb/internal/buildengine", "-o", BUILD_DIR]);
}

module.exports = { globalSetup, ROOT, BUILD_DIR };
