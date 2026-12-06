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
  index: unknown;
  table?: unknown;
  source: unknown;
}
