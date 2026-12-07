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

// WorkerBodies are the bodies of the kinds of messages the worker serves,
// by kind: the engine's WebAssembly gzipped in base64, a request to the
// engine in JSON, and the checker of a page, its python or its go.
interface WorkerBodies {
  engine: string;
  send: string;
  python: PythonConfig;
  go: GoConfig;
}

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

  // app.ts
  createRepl(options: { root: HTMLElement; config: PageConfig; language: string }): Repl;
}

// Repl is an animator (app.ts), and what the page around it does with it:
// start takes what answers the transport it talks to the engine through.
interface Repl {
  app: AppState;
  session: Session;
  render(): void;
  start(connect: (tell: Tell) => Promise<Transport>): Promise<void>;
  ready: Promise<void>;
  on(event: string, listener: (value: unknown) => void): void;
  view(): View | null;
  enter(values: unknown[]): Promise<void>;
  choose(which: { event: string; src?: string; dst?: string }): Promise<void>;
  back(): Promise<void>;
  toStart(): Promise<void>;
  reset(): Promise<void>;
  setUI(ui?: { hide?: string[]; disable?: string[] }): void;
  emphasize(refs: TargetRefs): void;
  focus(refs: TargetRefs): void;
  setView(name: string): void;
}

declare var CSDFREPL: CsdfRepl;
declare var CSDFREPL_MESSAGES: Messages;
// csdfrepl is the animator of the page csdfreplweb writes (page.ts).
declare var csdfrepl: Repl | undefined;

// AppState is what the animator shows apart from the session (app.ts).
interface AppState {
  scale: number;
  filterText: string;
  edgeFilter: { map: string; edge: number } | null;
  openGroups: Map<string, boolean>;
  expanded: Set<string>;
  colours: Map<string, Colour>;
  hovered: Transition | null;
  tab: string;
  ui: { hide: Set<string>; disable: Set<string> };
  diagramView: string;
  emphasis: Targets;
  valueForm?: { key: string; form: HTMLElement; focus: () => void } | null;
  pythonLoadMs?: number;
  svgIds?: Map<string, SVGGraphicsElement>;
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
// (app.ts): what app.ts gives them, and what each part adds.
interface Ctx {
  // app.ts
  config: PageConfig;
  app: AppState;
  sess: SessionState;
  session: Session;
  part(name: string): HTMLElement;
  t(id: string, args?: Args): string;
  language(): string;
  errorText(resp: EngineFailed): string;
  render(): void;
  save(): void;
  savedName(): string;
  highlights: Highlights;
  families: Record<string, FamilyHighlights>;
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
  el<K extends keyof HTMLElementTagNameMap>(tag: K, props?: Props | null, children?: Child[]): HTMLElementTagNameMap[K];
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
  clauseRows(keys: ClauseKey[], formal: FormalClauses, written: ProseClauses | null, marking: Marking): [string, string | Node][];
  namesOf(vars: string[], event?: string | null): Names;
  markingOf(names: Names): Marking;
  origin(dollar: string, name: string, primed: string | undefined, names: Names): string;
  markedLines(lines: Conjunct[], marking: Marking, lead: Lead): HTMLElement;
  markedName(name: string, from: string): HTMLElement;
  markedNames(vars: string[]): HTMLElement;
  formalClauses(keys: ClauseKey[], formal: FormalClauses, written: ProseClauses | null): HTMLElement | null;
  stateVars(state: { values?: { name: string }[] }): string[];

  // views.ts
  setView(name: string): void;
  renderViews(): void;
  focusLines(targets: Targets): void;

  // values.ts
  valueView(value: unknown, before: unknown, compare: boolean): HTMLElement;
  variableView(name: string, value: unknown, before: unknown, compare: boolean): HTMLElement;
  isFamily(name: string): boolean;
  isInstance(value: unknown): value is Instance;
  isInstances(name: string, value: unknown): value is Record<string, Instance>;
  instancesView(map: string, value: Record<string, Instance>, before: Record<string, unknown> | undefined, compare: boolean): HTMLElement;
  instanceItem(map: string, id: string, inst: Instance, before: unknown, compare: boolean): HTMLElement;
  localStateLabel(map: string, id: string): string;
  valuesList(values: NamedValue[] | null | undefined, before: NamedValue[] | null): HTMLElement;
  paramsView(params: Record<string, unknown>, tr?: { fields?: EventField[] } | null): HTMLElement;
  changesOf(vars: string[], previous: NamedValue[], values: unknown[]): Change[];
  instanceChanges(map: string, before: unknown, after: unknown): Change[];
  changesTable(rows: Change[]): HTMLElement;

  // editors.ts
  typeShape(type: string): { node: ShapeNode; key: string | null } | null;
  editorOf(node: ShapeNode): Editor;
  edited(node: HTMLElement): void;
  leafEditor(node: ShapeNode): Editor;
  numberEditor(): Editor;
  jsonEditor(examples: unknown[]): Editor;
  rowTable(spec: RowTableSpec): Editor;
  fixedKey(key: string): KeyEditor;
  writtenKey(keyNode: ShapeNode | null, key: unknown): KeyEditor;
  placeKey(): KeyEditor;
  recordEditor(node: ShapeNode, valueOf?: (key: unknown) => Editor): Editor;
  mapEditor(keyNode: ShapeNode | null, valueOf: (key: unknown) => Editor): Editor;
  listEditor(items: ShapeNode): Editor;
  instancesEditor(shape: InstanceShape): Editor;
  keyNodeOf(type: string | undefined): ShapeNode | null;
  typeEditor(type: string | undefined): Editor;
  instanceEditor(shape: InstanceShape): Editor;
  textKeyEditor(): Editor;
  varEditor(type: string | undefined): Editor | null;
  markDeep(node: ShapeNode, declared: boolean): ShapeNode;
  withJSON(editor: Editor): Editor;

  // drawing.ts
  elementsOf(targets: Targets): SVGGraphicsElement[];
  focusOn(targets: Targets): void;
  renderLegend(): void;
  svgElement(id: string | null | undefined): SVGGraphicsElement | null;
  linkOf(line: number | undefined): SVGGraphicsElement | null;
  localLinkOf(move: { map: string; local_edge: number }): SVGGraphicsElement | null;
  linksOf(tr: { line?: number; moves?: Move[] }): SVGGraphicsElement[];
  refused(tr: Transition): void;
  markHovered(): void;
  pieceColour(map: string, id: string): Colour;
  drawPiece(overlay: SVGGElement, x: number, y: number, label: string, colour: Colour, cls: string, tip: string): { node: SVGGElement; width: number };
  renderPieces(v: View, whole: SVGGraphicsElement | null): void;
  renderDiagram(): void;
  onDiagramClick(e: MouseEvent): void;
  setupDiagram(): void;
  focusOf(v: View): Element[];
  movedTo(last: Entry | null): Placed[];
  localInitOf(map: string): SVGGraphicsElement | null;
  emptyInits(v: View): Placed[];
  possible(v: View, tr: Transition): boolean;
  occupiedStates(v: View): Placed[];
  centreOn(nodes: Element[]): void;
  centreOnStep(): void;
  showCurrent(): void;
  viewBoxOf(): number[];
  shownArea(): number[];
  viewWidth(): number;
  applyDrawing(): void;
  slackOf(): [number, number];
  showBlocks(maps: string[] | null | undefined): void;
  setupBlockChooser(): void;

  // controls.ts
  setTab(tab: string): void;
  determinedValue(pending: Pending, name: string): unknown;
  errorBox(): Node;
  renderControls(): void;
  tabBar(): HTMLElement;
  choiceButton(tr: Transition): HTMLElement;
  redrawChoice(tr: Transition): void;
  hover(tr: Transition | null): void;
  takesMove(tr: Transition, filter: { map: string; edge: number }): boolean;
  matchesText(tr: Transition, words: string[]): boolean;
  moveName(m: Move): HTMLElement;
  groupTransitions(transitions: Transition[]): TransitionGroups;
  renderGroupedTransitions(root: HTMLElement, transitions: Transition[]): void;
  groupBox(key: string, summary: string | Node, transitions: Transition[], fill: (body: HTMLElement) => void, forceOpen: boolean, outer: number, onOpen?: () => void): HTMLDetailsElement;
  renderTransitionGroups(list: HTMLElement, transitions: Transition[]): void;
  renderValueForm(root: HTMLElement, pending: Pending): void;
  stepBar(active: number): HTMLElement;
  renderValueChoices(root: HTMLElement, pending: Pending): void;
  valueProblem(labels: string[], texts: string[]): string | null;
  varLabel(pending: Pending, name: string): string;
  renderValueDetails(root: HTMLElement, pending: Pending): void;
  renderSuggestions(root: HTMLElement, vars: string[], previous: NamedValue[], suggestions: Suggestion[]): void;
}

// TransitionGroups are transitions grouped by the family of each of their
// moves, then by its local edge, and those of no move.
interface TransitionGroups {
  byMap: Map<string, Map<number, { move: Move; transitions: Transition[] }>>;
  own: Transition[];
}

type ControlsParts = Pick<Ctx, "setTab" | "determinedValue" | "errorBox" | "renderControls" | "tabBar" | "choiceButton" | "redrawChoice" | "hover" | "takesMove" | "matchesText" | "moveName" | "groupTransitions" | "renderGroupedTransitions" | "groupBox" | "renderTransitionGroups" | "renderValueForm" | "stepBar" | "renderValueChoices" | "valueProblem" | "varLabel" | "renderValueDetails" | "renderSuggestions">;

// DomParts are the parts dom.ts adds to Ctx; HistoryParts history.ts's.
type DomParts = Pick<Ctx, "el" | "show" | "tNodes" | "helpButton" | "stateChip" | "eventChip" | "fieldPart" | "fieldChip" | "clausesList" | "isMap">;
type HistoryParts = Pick<Ctx, "shownBeside" | "renderHistory" | "pendingEntry">;
type ValuesParts = Pick<Ctx, "valueView" | "variableView" | "isFamily" | "isInstance" | "isInstances" | "instancesView" | "instanceItem" | "localStateLabel" | "valuesList" | "paramsView" | "changesOf" | "instanceChanges" | "changesTable">;

// NamedValue is the value of a variable, by its name.
interface NamedValue {
  name: string;
  value: unknown;
}

// Instance is an instance of a family as the engine writes it: its local
// state and its fields.
interface Instance {
  at: string;
  fields: Record<string, unknown>;
}

// Change is a row of what a step changes: the variable, or an entry or
// instance of it, and its value before and after, null when there was or
// is none.
interface Change {
  name: string;
  before: HTMLElement | null;
  after: HTMLElement | null;
}

type EditorsParts = Pick<Ctx, "typeShape" | "editorOf" | "edited" | "leafEditor" | "numberEditor" | "jsonEditor" | "rowTable" | "fixedKey" | "writtenKey" | "placeKey" | "recordEditor" | "mapEditor" | "listEditor" | "instancesEditor" | "keyNodeOf" | "typeEditor" | "instanceEditor" | "textKeyEditor" | "varEditor" | "markDeep" | "withJSON">;

// Got is what an editor holds: a value when every box holds one, else a
// problem.
type Got = { value: unknown } | { problem: true };

// Editor is an editor of a value: get() is what it holds, set(value) shows
// value in its boxes; it fires "input" on node when edited.
interface Editor {
  node: HTMLElement;
  get(): Got;
  set(value: unknown): void;
  focus(): void;
  // filled is the value of the rows filled in, of a rowTable.
  filled?(): unknown;
  // toggle is the button that shows the value as JSON, of withJSON.
  toggle?: HTMLElement;
}

// KeyEditor is the key of a row of a rowTable.
interface KeyEditor {
  node: HTMLElement;
  get(): Got;
  focus?(): void;
  place?(i: number): void;
}

// RowTableSpec tells rowTable the rows of a value: keyOf(key, fixed) is the
// key of a row, valueOf(key) the editor of its value, spread(value) the
// rows of a value and gather(pairs) the value of the rows' keys and values.
interface RowTableSpec {
  keyOf(key: unknown, fixed: boolean): KeyEditor;
  valueOf(key: unknown): Editor;
  spread(value: unknown): { key: unknown; fixed: boolean; value: unknown }[];
  gather(pairs: [unknown, unknown][]): unknown;
  growing: boolean;
}

type DrawingParts = Pick<Ctx, "elementsOf" | "focusOn" | "renderLegend" | "svgElement" | "linkOf" | "localLinkOf" | "linksOf" | "refused" | "markHovered" | "pieceColour" | "drawPiece" | "renderPieces" | "renderDiagram" | "onDiagramClick" | "setupDiagram" | "focusOf" | "movedTo" | "localInitOf" | "emptyInits" | "possible" | "occupiedStates" | "centreOn" | "centreOnStep" | "showCurrent" | "viewBoxOf" | "shownArea" | "viewWidth" | "applyDrawing" | "slackOf" | "showBlocks" | "setupBlockChooser">;

// Colour is the colour of a piece and of its text.
interface Colour {
  fill: string;
  text: string;
}

// Placed is the box of a local state of the family map in the drawing,
// and the pieces on it.
interface Placed {
  map: string;
  node: SVGGraphicsElement;
  pieces?: SVGGElement[];
}

type ViewsParts = Pick<Ctx, "setView" | "renderViews" | "focusLines">;
type ClausesParts = Pick<Ctx, "clause" | "shownProse" | "proseOfEdge" | "proseOfEnd" | "proseOfPending" | "clauseRows" | "namesOf" | "markingOf" | "origin" | "markedLines" | "markedName" | "markedNames" | "formalClauses" | "stateVars">;

// ClauseKey names a clause of an edge.
type ClauseKey = "guard" | "post";

// FormalClauses are the engine's clauses of an edge, the post with its
// frame.
interface FormalClauses {
  guard?: string;
  guard_lines?: string[];
  post?: string;
  post_frame?: Frame;
}

// Marking is how a clause's text and a list of variables are shown: the
// names in them marked (markingOf), or as they are (UNMARKED).
interface Marking {
  text(into: HTMLElement, text: string): HTMLElement;
  vars(vars: string[]): string | Node;
}

// Lead is what leads a conjunct of a clause after the first.
type Lead = () => Node[];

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
  createValues(ctx: Ctx): ValuesParts;
  createEditors(ctx: Ctx): EditorsParts;
  createDrawing(ctx: Ctx): DrawingParts;
  createControls(ctx: Ctx): ControlsParts;
  chooseTab(): string;
  VIEWS: string[];
}

// WorkerSelf is the global of a Web Worker, as workerScope uses it.
interface WorkerSelf {
  postMessage(data: unknown): void;
  onmessage: ((event: MessageEvent) => void) | null;
  importScripts(url: string): void;
}
