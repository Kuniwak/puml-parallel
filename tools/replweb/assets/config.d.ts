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
  highlights: Highlights;
  highlighted: boolean;
  transport: string;
  python?: PythonConfig;
  go?: GoConfig;
  shapes?: Shapes;
  prose?: Record<string, Prose>;
  index: DiagramIndex;
  table?: Table;
  source: Source;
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

// Prose is the prose version of the diagram (-prose), in one language
// (replweb.Prose): its clauses by the state each edge leaves, in order.
interface Prose {
  init_post: Spelled;
  edges?: Record<string, ProseClauses[]>;
  ends?: Record<string, Spelled[]>;
  and: string;
}

interface ProseClauses {
  guard?: Spelled;
  post?: Spelled;
}

// Spelled is a clause as written: its text, and its lines, its conjuncts
// (animation.Spelled).
interface Spelled {
  text: string;
  lines: Conjunct[];
}

interface Conjunct {
  text: string;
  exists?: string;
  body?: Conjunct[];
}

// Source is the source of the diagram (replweb.Source): its own file, then
// those of its local diagrams.
interface Source {
  files: SourceFile[];
}

// SourceFile is a file of the source: the lines that write each state, and
// those of the local edges, by their index, of the local diagram of map.
interface SourceFile {
  path: string;
  text: string;
  map?: string;
  states: Record<string, number[]>;
  edges?: number[];
}

// Table is the transition table of the diagram (replweb.Table), or why
// there is none.
interface Table {
  columns: string[];
  rows: TableRow[];
  error?: string;
}

interface TableRow {
  state: string;
  name: string;
  cells: TableOutcome[][];
}

interface TableOutcome {
  text: string;
  refuse?: boolean;
  goto?: string;
}

// Shapes are what csdfirbmc shapes (-shapes, csdfbmc/shapes.py) says the
// values of each type look like, and the types the checks declare.
interface Shapes {
  types?: Record<string, ShapeNode>;
  vars?: Record<string, string>;
  declared?: string[];
}

// ShapeNode is the shape of a value: a record of fields, a collection of
// items, or a scalar, with its values when they are finitely many, the
// constants it is compared with (examples), and whether it is a number.
interface ShapeNode {
  kind?: string;
  fields?: Record<string, ShapeNode>;
  items?: ShapeNode;
  values?: unknown[];
  examples?: unknown[];
  numeric?: boolean;
  declared?: boolean;
}

// Highlights are the IDs of the elements of the drawing that draw each
// state, each edge by its line, the start edge, and the parts of each
// family's local diagram (replweb.Highlights).
interface Highlights {
  states: Record<string, string>;
  links: Record<string, string>;
  start?: string;
  families?: Record<string, FamilyHighlights>;
}

interface FamilyHighlights {
  states: Record<string, string>;
  edges: Record<string, string>;
  start?: string;
  block?: string;
}
