// The requests the page sends the engine and what it answers, as the Go
// package csdf/animation/proto writes them in JSON.

// EngineRequest is a request; its command names what it asks.
interface EngineRequest {
  command: string;
  session?: string;
  path?: string;
  content?: string;
  lifted?: unknown;
  spelled?: unknown;
  index?: number;
  values?: string;
  includes?: Record<string, string>;
  checker?: unknown;
}

// EngineResponse is the engine's answer to a request: what it read (data)
// when it did as asked, else why not.
type EngineResponse<T> = EngineDone<T> | EngineFailed;

interface EngineDone<T> {
  ok: true;
  session?: string;
  output?: string;
  data: T;
  warnings?: string[];
}

interface EngineFailed {
  ok: false;
  error?: string;
  code?: string;
  args?: Record<string, string>;
}

// EngineState is a state of the diagram with the values of its variables.
interface EngineState {
  state_id: string;
  state_name: string;
  values: { name: string; value: unknown }[];
}

// Frame says what a post leaves of the variables: the rest of it, the
// variables it keeps, and the rows every display tool shows them in.
interface Frame {
  rest_lines?: string[];
  unchanged?: string[];
  rows: FrameRow[];
}

// FrameRow is a row a post's frame is shown in: its rest, a conjunct to a
// line, or the variables it keeps, one to a line.
interface FrameRow {
  kind: "rest" | "kept";
  lines?: string[];
}

// View is where the session is: choosing a command, giving values, or
// ended.
interface View {
  mode: "values" | "command" | "ended";
  state?: EngineState;
  transitions?: Transition[];
  ends?: { index: number }[];
  pending?: Pending;
  families?: FamilyView[];
}

interface FamilyView {
  map: string;
  block?: string;
  instances: Record<string, string[]>;
  labels?: Record<string, string>;
}

interface Transition {
  index: number;
  event: string;
  channel: string;
  fields?: { dir: string; name: string }[];
  dst: string;
  dst_name: string;
  guard: string;
  guard_lines?: string[];
  post: string;
  post_frame: Frame;
  drawn: Position[];
  moves?: Move[];
}

// Position is where an edge was drawn (core.PositionDoc): the file, as the
// diagram was read from it, and the line there.
interface Position {
  file: string;
  line: number;
}

interface Move {
  map: string;
  block?: string;
  local_edge: number;
  src: string;
  dst: string;
  parallel: number;
  kind: string;
}

interface Pending {
  previous?: EngineState;
  group: { state_id: string; state_name: string; vars: string[]; types?: Record<string, string> };
  guard: string;
  guard_lines?: string[];
  post: string;
  post_frame: Frame;
  edge: number;
  suggestions?: Suggestion[];
  suggest_error?: string;
  determined?: { name: string; value: unknown }[];
  families?: string[];
  shapes?: InstanceShape[];
}

interface InstanceShape {
  map: string;
  key_type?: string;
  states: { state: string; name: string; fields?: { name: string; type?: string }[] }[];
}

// Suggestion is values the checker suggests: by parameter, and as the JSON
// array text the engine reads.
interface Suggestion {
  params: Record<string, unknown>;
  values: unknown[];
}

interface HistoryEntry {
  state: EngineState;
  trace: string[];
}
