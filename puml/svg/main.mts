// main.mts writes the laid-out drawing on standard input as SVG on standard
// output, by render.ts. csdflayoutsvg carries both and runs this by the
// JavaScript runtime -js-cmd names, so it uses only node: modules, which
// Node, Deno and Bun all read.
import process from "node:process";
import { Buffer } from "node:buffer";
import { render } from "./render.ts";

const chunks: Buffer[] = [];
for await (const chunk of process.stdin) chunks.push(chunk);
process.stdout.write(render(JSON.parse(Buffer.concat(chunks).toString("utf8"))));
