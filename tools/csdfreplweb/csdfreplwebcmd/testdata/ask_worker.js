// Runs, in Node, the worker of a page (worker.js, at $WORKER_JS) on the
// go of the page's config read from the file argv[2], keeps the diagram
// JSON of argv[3] in the checker as the engine keeps a session's, and asks
// it csdfirbmc next with every list of arguments of the JSON file argv[4],
// printing the results, each as the host answers it, as a JSON array.
"use strict";

const fs = require("node:fs");
const [config, diagram, queries] = process.argv.slice(2).map((f) => fs.readFileSync(f, "utf8"));
require(process.env.WORKER_JS);
const scope = { loadURL: async () => {} };
scope.postMessage = ({ ok, error }) => {
  if (!ok) { console.error(error); process.exit(1); }
  const checker = globalThis.csdfreplChecker;
  checker.writeFile("/csdfrepl/diagram-1.json", diagram);
  const out = JSON.parse(queries).map((args) => JSON.parse(checker.run(["next", "/csdfrepl/diagram-1.json", ...args])));
  console.log(JSON.stringify(out));
  process.exit(0);
};
globalThis.CSDFREPL.serveWorker(scope);
scope.onmessage({ data: { id: 0, kind: "go", body: JSON.parse(config).go } });
