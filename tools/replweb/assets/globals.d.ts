// The globals the scripts of a page share. Each script is a script, not a
// module, and puts what it defines in globalThis.CSDFREPL, which the
// scripts after it read; CsdfRepl is what they put there, each script
// adding what it defines.

// Messages are the words of the page (messages.ts): by language, by
// message ID.
type Messages = { en: Record<string, string> } & Record<string, Record<string, string>>;

// Args are what a message fills its {name} slots with.
type Args = Record<string, unknown>;

// WorkerRequest is a message the page sends the worker, WorkerAnswer the
// worker's answer to it.
interface WorkerRequest {
  id: number;
  kind: string;
  body: unknown;
}
type WorkerAnswer = { id: number; ok: true; value: unknown } | { id: number; ok: false; error: string };

// Port is the page's end of the worker: a Web Worker, or what stands in
// for one.
interface Port {
  postMessage(data: WorkerRequest): void;
  onmessage: ((event: { data: WorkerAnswer }) => void) | null;
}

// WorkerScope is the worker's end: its postMessage answers the page, it is
// given onmessage, and loadURL(url) runs the script at url.
interface WorkerScope {
  postMessage(data: WorkerAnswer): void;
  onmessage: ((event: { data: WorkerRequest }) => void) | null;
  loadURL(url: string): Promise<unknown>;
}

// Kit is what starts the worker: its script and the engine, the
// WebAssembly gzipped in base64.
interface Kit {
  source: string;
  engine: string;
}

// CheckerConfig is the checker a page suggests values with, if any: its
// python or its go.
interface CheckerConfig {
  python?: PythonConfig;
  go?: GoConfig;
}

// Transport is how the page reaches the engine and the checker.
interface Transport {
  send(request: EngineRequest): Promise<unknown>;
  loadChecker(config: CheckerConfig): Promise<unknown>;
}

// Tell is what connect tells the animator of what it is doing.
interface Tell {
  hint(id: string): void;
  suggesting(milliseconds: number): void;
  notice(id: string, args?: Args): void;
}

interface CsdfRepl {
  // words.ts
  translate(language: string, id: string, args?: Args): string;

  // transport.ts
  transports: Record<string, () => Promise<Transport>>;
  workerTransport(start: (source: string) => Port, kit: Kit): Promise<Transport>;
  startInThread(source: string): Port;
  connect(config: CheckerConfig, tell: Tell, engine: () => Promise<Transport>): Promise<Transport>;

  // worker.ts
  serveWorker(scope: WorkerScope): void;
  workerScope(self: WorkerSelf): WorkerScope;

  // app.js
  createRepl(options: { root: HTMLElement; config: PageConfig; language: string }): Repl;
}

// Repl is an animator (app.js): start takes what answers the transport it
// talks to the engine through.
interface Repl {
  start(connect: (tell: Tell) => Promise<Transport>): unknown;
}

declare var CSDFREPL: CsdfRepl;
// module is CommonJS's, where Node's tests load a script; a page has none.
declare var module: { exports: unknown } | undefined;
declare var CSDFREPL_MESSAGES: Messages;
// csdfrepl is the animator of the page csdfreplweb writes (page.ts).
declare var csdfrepl: Repl | undefined;

// Loose is a part of the animator still written in JavaScript, whose types
// are not told yet.
type Loose = (...args: any[]) => any;

// AppState is what the animator shows apart from the session (app.js).
interface AppState {
  scale: number;
  filterText: string;
  edgeFilter: { map: string; edge: number } | null;
  openGroups: Map<string, boolean>;
  expanded: Set<string>;
  colours: Map<string, unknown>;
  hovered: Transition | null;
  tab: string;
  ui: { hide: Set<string>; disable: Set<string> };
  diagramView: string;
  emphasis: Targets;
  valueForm: { key: string; form: HTMLElement; focus: unknown } | null;
  pythonLoadMs?: number;
  svgIds?: Map<string, Element>;
  drawing?: { svg: SVGSVGElement; viewBox: string; width: number; height: number };
  centredAt?: string;
  block?: string[] | null;
  refillBlockChooser?: () => void;
}

// ChipEvent is what eventChip shows of an event: its name, and its channel
// and fields when it has them.
interface ChipEvent {
  event: string;
  channel?: string;
  fields?: EventField[];
}

interface EventField {
  dir: string;
  name: string;
}

// Props are the attributes of an element el makes: class, text, a
// listener for each on<event>, and the rest as they are.
type Props = Record<string, string | number | boolean | null | undefined | ((event: never) => void)>;

// Child is a child el puts in an element: a node, or nothing.
type Child = Node | null | undefined | false | "";

// Ctx is what the parts of an animator reach one another through
// (app.js): what app.js gives them, and what each part adds.
interface Ctx {
  // app.js
  config: PageConfig;
  app: AppState;
  sess: SessionState;
  session: Session;
  part(name: string): HTMLElement;
  t(id: string, args?: Args): string;
  language(): string;
  errorText(resp: EngineFailed): string;
  render(): void;
  save: Loose;
  savedName: Loose;
  highlights: any;
  families: any;
  localLinks: Record<string, { map: string; edge: number }>;
  refresh: Session["refresh"];
  askFirst: Session["askFirst"];
  admitsOf: Session["admitsOf"];
  admitsNone: Session["admitsNone"];
  choose: Session["choose"];
  enterValues: Session["enterValues"];
  cancelChoice: Session["cancelChoice"];
  finish: Session["finish"];
  jump: Session["jump"];
  goBack: Session["goBack"];
  goToStart: Session["goToStart"];
  canGoToStart: Session["canGoToStart"];
  canGoBack: Session["canGoBack"];
  chainOf: Session["chainOf"];
  originOf: Session["originOf"];
  pathReport: Session["pathReport"];
  takesNoValues(v: View | null): boolean;
  chooseByHand(tr: Transition): Promise<void>;

  // dom.ts
  el(tag: string, props?: Props | null, children?: Child[]): HTMLElement;
  show(value: unknown): string;
  tNodes(id: string, args: Record<string, Node | string | number>): HTMLElement;
  helpButton(text: string): HTMLElement;
  stateChip(label: string): HTMLElement;
  eventChip(tr: ChipEvent): HTMLElement;
  fieldPart(f: EventField): HTMLElement;
  fieldChip(f: EventField): HTMLElement;
  clausesList(rows: [string, string | Node][]): HTMLElement;
  isMap(value: unknown): value is Record<string, unknown>;

  // history.ts
  shownBeside(i: number): boolean;
  renderHistory(): void;
  pendingEntry(choice: SessionState["choice"], n: number, pending: Pending): HTMLElement;

  // clauses.ts
  clause(text: string, noneId: string): string;
  shownProse(): Prose | null;
  proseOfEdge(src: string, index: number): ProseClauses | null;
  proseOfEnd(src: string, index: number): ProseClauses | null;
  proseOfPending(pending: Pending): ProseClauses | null;
  clauseRows(keys: ClauseKey[], formal: FormalClauses, written: ProseClauses | null, names: Names | null): [string, string | Node][];
  namesOf(vars: string[], event?: string | null): Names;
  origin(dollar: string, name: string, primed: string | undefined, names: Names): string;
  marked(text: string, names: Names): HTMLElement;
  markedLines(lines: Conjunct[], names: Names, and: string): HTMLElement;
  markedName(name: string, from: string): HTMLElement;
  markedNames(vars: string[], names: Names): HTMLElement;
  formalClauses(keys: ClauseKey[], formal: FormalClauses, written: ProseClauses | null): HTMLElement | null;
  stateVars(state: { values?: { name: string }[] }): string[];

  // views.ts
  setView(name: string): void;
  renderViews(): void;
  focusLines(targets: Targets): void;

  // still JavaScript
  centreOnStep: Loose;
  changesOf: Loose;
  changesTable: Loose;
  edited: Loose;
  focusOn: Loose;
  instancesEditor: Loose;
  isInstance: Loose;
  localStateLabel: Loose;
  markHovered: Loose;
  paramsView: Loose;
  pieceColour: Loose;
  possible: Loose;
  redrawChoice: Loose;
  refused: Loose;
  renderControls: Loose;
  renderDiagram: Loose;
  renderLegend: Loose;
  setupDiagram: Loose;
  showBlocks: Loose;
  showCurrent: Loose;
  valuesList: Loose;
  varEditor: Loose;
  variableView: Loose;
  withJSON: Loose;
}

// DomParts are the parts dom.ts adds to Ctx; HistoryParts history.ts's.
type DomParts = Pick<Ctx, "el" | "show" | "tNodes" | "helpButton" | "stateChip" | "eventChip" | "fieldPart" | "fieldChip" | "clausesList" | "isMap">;
type HistoryParts = Pick<Ctx, "shownBeside" | "renderHistory" | "pendingEntry">;
type ViewsParts = Pick<Ctx, "setView" | "renderViews" | "focusLines">;
type ClausesParts = Pick<Ctx, "clause" | "shownProse" | "proseOfEdge" | "proseOfEnd" | "proseOfPending" | "clauseRows" | "namesOf" | "origin" | "marked" | "markedLines" | "markedName" | "markedNames" | "formalClauses" | "stateVars">;

// ClauseKey names a clause of an edge.
type ClauseKey = "guard" | "post";

// FormalClauses are the engine's clauses of an edge, the post with its
// frame.
interface FormalClauses {
  guard?: string;
  post?: string;
  post_frame?: Frame;
}

// Names are the names a clause may mention: the state variables and the
// fields of the event.
interface Names {
  vars: Set<string>;
  fields: Set<string>;
}

interface CsdfRepl {
  createDom(ctx: Ctx): DomParts;
  createHistory(ctx: Ctx): HistoryParts;
  createClauses(ctx: Ctx): ClausesParts;
  createViews(ctx: Ctx): ViewsParts;
  VIEWS: string[];
}

// WorkerSelf is the global of a Web Worker, as workerScope uses it.
interface WorkerSelf {
  postMessage(data: unknown): void;
  onmessage: ((event: MessageEvent) => void) | null;
  importScripts(url: string): void;
}
