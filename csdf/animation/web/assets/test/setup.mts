// The global setup of the tests of the pages' JavaScript: it builds, once
// a run, csdfreplweb, csdftutor, csdfglue-go and the engine from the work
// tree into BUILD_DIR, from which the tests write the pages they open.
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";

export const ROOT = path.resolve(import.meta.dirname, "../../../../..");
export const BUILD_DIR = path.join(ROOT, "node_modules", ".cache", "csdf-web-test");

export function globalSetup(): void {
  fs.mkdirSync(BUILD_DIR, { recursive: true });
  const go = (args: string[], env?: Record<string, string>) => execFileSync("go", args, { cwd: ROOT, stdio: ["ignore", "ignore", "inherit"], env: { ...process.env, ...env } });
  go(["build", "-o", path.join(BUILD_DIR, "csdfreplweb"), "./tools/csdfreplweb"]);
  go(["build", "-o", path.join(BUILD_DIR, "csdftutor"), "./tools/csdftutor"]);
  go(["build", "-o", path.join(BUILD_DIR, "csdfglue-go"), "./tools/csdfglue-go"]);
  go(["run", "./internal/buildengine", "-o", BUILD_DIR]);
}
