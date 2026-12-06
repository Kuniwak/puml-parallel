// The config of an animator, as the Go package replweb writes it in JSON
// (ConfigOf): the diagram it explores and how the page shows it.

interface PythonConfig {
  url: string;
  checker: unknown;
  work: string;
  lib: string;
  files: Record<string, string>;
}

interface GoConfig {
  wasm: string;
  glue: string;
  checker: unknown;
}

interface PageConfig {
  title: string;
  language: string;
  path: string;
  // diagram is the diagram's bytes in base64.
  diagram: string;
  includes?: Record<string, string>;
  lifted?: unknown;
  highlights: unknown;
  highlighted: boolean;
  transport: string;
  python?: PythonConfig;
  go?: GoConfig;
  shapes?: unknown;
  prose?: unknown;
  index: DiagramIndex;
  table?: unknown;
  source: unknown;
}

// DiagramIndex is the index of the diagram (replweb.Index): its states,
// its edges read from a line, the local states of its families and their
// local edges, by map.
interface DiagramIndex {
  states: string[];
  edges: IndexedEdge[];
  local_states?: Record<string, string[]>;
  local?: Record<string, IndexedLocalEdge[]>;
}

interface IndexedEdge {
  src: string;
  dst: string;
  event: string;
  channel: string;
  line: number;
}

interface IndexedLocalEdge {
  edge: number;
  src: string;
  dst: string;
  channel: string;
  parallel?: number;
}
