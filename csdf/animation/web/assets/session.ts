// The session of an animator, apart from what shows it: what the engine
// says of the session, the path the tester took through it, and the steps
// that move along it, each a request to the engine through a transport.

// Admits is what the checker says of a transition: whether any values
// satisfy it ("some" or "none"), or "unknown" when the asking failed.
type Admits = "some" | "none" | "unknown";

// PathStep is a step of a path as csdfrepl -replay walks it, values the
// JSON array text the step took.
interface PathStep {
  event: string;
  src: string;
  dst: string;
  drawn: Position[];
  values: string;
}

// Path is the path to an entry: the initial values, as JSON array text,
// and the steps after them.
interface Path {
  initial: string;
  steps: PathStep[];
}

// Entry says how the engine's history entry came about, and the path that
// leads to it.
type Entry =
  | { kind: "initial"; parent: null; path: Path }
  | {
      kind: "step";
      event: string;
      channel: string;
      fields: { dir: string; name: string }[];
      params: Record<string, unknown> | null;
      drawn: Position[];
      moves: Move[];
      parent: number;
      path: Path;
    }
  | { kind: "jump"; from: number; parent: number | null; path: Path };

interface SessionState {
  transport: Transport | null;
  config: PageConfig | null;
  session: string;
  view: View | null;
  history: HistoryEntry[];
  entries: Entry[];
  current: number;
  choice: { transition: Transition; src: string } | null;
  error: string | null;
  suggesting: boolean;
  admits: Map<string, Admits>;
  first: string[];
  familyLabels: Map<string, Record<string, string>>;
}

// SessionHooks are what the steps of a session tell of what they do.
interface SessionHooks {
  describe(resp: EngineFailed): string;
  changed(): void;
  refreshing(): void;
  moving(): void;
  admitted(tr: Transition, admits: Admits): void;
}

interface Session {
  state: SessionState;
  open(transport: Transport, config: PageConfig): Promise<EngineResponse<unknown>>;
  reset(): Promise<void>;
  refresh(): Promise<void>;
  askFirst(transitions: Transition[]): void;
  admitsOf(tr: Transition): Admits | "checking" | "unasked";
  admitsNone(tr: Transition): boolean;
  choose(transition: Transition): Promise<void>;
  enterValues(texts: string[], params?: Record<string, unknown> | null): Promise<void>;
  cancelChoice(): Promise<void>;
  finish(end: { index: number }): Promise<void>;
  jump(index: number): Promise<void>;
  goBack(): Promise<void>;
  goToStart(): Promise<void>;
  canGoToStart(): boolean;
  canGoBack(): boolean;
  chainOf(i: number): number[];
  originOf(i: number): number;
  pathReport(): string;
  fail(text: string): void;
}

// InTurn makes of step a step taken in turn (createTurns).
type InTurn = <A extends unknown[]>(step: (...args: A) => Promise<void>) => (...args: A) => Promise<void>;

interface CsdfRepl {
  createTurns(): InTurn;
  createSession(hooks: SessionHooks): Session;
  nextToAsk(v: View, admits: Map<string, Admits>, first: string[]): Transition | undefined;
  admitsKey(s: EngineState | undefined, index: number): string;
  lineIn(drawn: Position[] | undefined, file: string): number;
}

(function (ns: CsdfRepl) {
  "use strict";

  // admitsKey is the key of the transition of index out of the state s,
  // by which the session keeps what the checker says of it.
  function admitsKey(s: EngineState | undefined, index: number): string {
    return JSON.stringify(s) + "#" + index;
  }

  // nextToAsk is the transition out of the state the view v is at that the
  // checker is to be asked of next, given the answers admits and the keys
  // first of the transitions the user is shown, latest first: the first of
  // those not answered for yet, else the first not answered for in their
  // order; none when every one is answered for.
  function nextToAsk(v: View, admits: Map<string, Admits>, first: string[]): Transition | undefined {
    const unanswered = (v.transitions || []).filter((tr) => !admits.has(admitsKey(v.state, tr.index)));
    const shown = first.map((k) => unanswered.find((tr) => admitsKey(v.state, tr.index) === k)).find((tr) => tr);
    return shown || unanswered[0];
  }

  // createTurns makes inTurn, which makes of step a step taken in turn:
  // once every step inTurn made that was asked before it is done, whether
  // it failed or not. A step taken in turn fails as step does.
  function createTurns(): InTurn {
    // last is the step last asked, which the next waits for.
    let last: Promise<void> = Promise.resolve();
    return (step) => (...args) => {
      const taken = last.then(() => step(...args));
      last = taken.catch(() => {});
      return taken;
    };
  }

  // createSession makes the session state of an animator, whose steps
  // tell hooks what they do:
  //   describe(resp) is the text of the error a response answers;
  //   changed() follows every change but those refreshing announces;
  //   refreshing() comes before the engine is read again, after a step;
  //   moving() comes before a step that leaves the current state;
  //   admitted(tr, admits) follows every answer of the checker for a
  //   transition tr, admits what admitsOf(tr) then says.
  function createSession(hooks: SessionHooks): Session {
    const state: SessionState = {
      transport: null,
      // config describes the diagram the session explores.
      config: null,
      session: "",
      view: null,
      history: [],
      // entries[i] says how the engine's history entry i came about, and
      // the path that leads to it: {kind, event, line, parent, path}.
      entries: [],
      current: -1,
      // choice is the transition chosen whose values are awaited.
      choice: null,
      error: null,
      // suggesting says the page's Python is ready to suggest values.
      suggesting: false,
      // admits says, by the state and the index of a transition out of it
      // (admitsKey), whether the checker admits any values after it:
      // "none" or "some", or "unknown" when the asking failed; a transition
      // not answered for yet is not there.
      admits: new Map(),
      // first are the transitions the user is shown, by their admitsKey,
      // which the checker is asked of before the rest (askFirst).
      first: [],
      // familyLabels are the labels of the local states of each family, by
      // map, as the views give them.
      familyLabels: new Map(),
    };

    // send sends request to the engine, in the session, answering what
    // the engine says, whose data the caller says the shape of.
    async function send<T>(request: EngineRequest): Promise<EngineResponse<T>> {
      request.session = state.session;
      return (await state.transport!.send(request)) as EngineResponse<T>;
    }

    // failed keeps the error resp answers and tells of it.
    function failed(resp: EngineFailed): void {
      state.error = hooks.describe(resp);
      hooks.changed();
    }

    async function refresh() {
      hooks.refreshing();
      const read = await send<View>({ command: "read" });
      if (!read.ok) { failed(read); return; }
      state.view = read.data;
      state.first = [];
      for (const fv of read.data.families || []) state.familyLabels.set(fv.map, fv.labels || {});
      const history = await send<{ history?: HistoryEntry[] }>({ command: "history" });
      state.history = history.ok ? history.data.history || [] : [];
      hooks.changed();
      checkAdmits();
    }

    // checkAdmits asks the checker, one transition at a time and after the
    // choices are shown, whether any values satisfy each transition out of
    // the current state, and tells of those it says none do.
    async function checkAdmits() {
      const v = state.view;
      if (!asksAdmits(v)) return;
      for (;;) {
        await new Promise<void>((resolve) => setTimeout(resolve, 0));
        if (state.view !== v) return;
        const tr = nextToAsk(v, state.admits, state.first);
        if (!tr) return;
        const key = admitsKey(v.state, tr.index);
        const resp = await send<{ suggestions?: Suggestion[] } | undefined>({ command: "suggest", index: tr.index });
        if (state.view !== v) return;
        const suggestions = resp.ok && resp.data && Array.isArray(resp.data.suggestions) ? resp.data.suggestions : null;
        const admits: Admits = !suggestions ? "unknown" : suggestions.length > 0 ? "some" : "none";
        state.admits.set(key, admits);
        hooks.admitted(tr, admits);
      }
    }

    // askFirst has the checker asked of transitions, which the user is
    // shown, before those it has not asked of yet, the latest shown first.
    function askFirst(transitions: Transition[]): void {
      const keys = transitions.map((tr) => admitsKey(state.view!.state, tr.index));
      state.first = [...keys, ...state.first.filter((k) => !keys.includes(k))];
    }

    // asksAdmits says whether the checker is asked of the transitions out
    // of the state the view v is at whether any values satisfy them.
    function asksAdmits(v: View | null): v is View {
      return state.suggesting && !!v && v.mode === "command";
    }

    // admitsOf is what the checker says of tr from the current state:
    // "some" or "none" values satisfy it, "unknown" when the asking failed,
    // "checking" while it is still to answer, and "unasked" when it is not
    // asked.
    function admitsOf(tr: Transition): Admits | "checking" | "unasked" {
      const v = state.view;
      if (!asksAdmits(v)) return "unasked";
      return state.admits.get(admitsKey(v.state, tr.index)) || "checking";
    }

    // admitsNone says whether the checker said no values satisfy tr from
    // the current state.
    function admitsNone(tr: Transition): boolean {
      return admitsOf(tr) === "none";
    }

    async function choose(transition: Transition): Promise<void> {
      state.error = null;
      const resp = await send<unknown>({ command: "select", index: transition.index });
      if (!resp.ok) { failed(resp); return; }
      state.choice = { transition, src: state.view!.state!.state_id };
      hooks.moving();
      await refresh();
    }

    // enterValues enters the values texts, which the event's fields took
    // the values params of, when known.
    async function enterValues(texts: string[], params?: Record<string, unknown> | null): Promise<void> {
      const values = "[" + texts.join(", ") + "]";
      const resp = await send<unknown>({ command: "statevar", values });
      if (!resp.ok) { failed(resp); return; }
      state.error = null;
      const c = state.choice;
      if (!c) {
        state.entries.push({ kind: "initial", parent: null, path: { initial: values, steps: [] } });
      } else {
        const parent = state.entries[state.current];
        const step: PathStep = { event: c.transition.event, src: c.src, dst: c.transition.dst, drawn: c.transition.drawn, values };
        state.entries.push({
          kind: "step", event: c.transition.event, channel: c.transition.channel, fields: c.transition.fields || [], params: params || null, drawn: c.transition.drawn, moves: c.transition.moves || [], parent: state.current,
          path: { initial: parent.path.initial, steps: parent.path.steps.concat([step]) },
        });
      }
      state.current = state.entries.length - 1;
      state.choice = null;
      await refresh();
    }

    async function cancelChoice(): Promise<void> {
      state.error = null;
      const resp = await send<unknown>({ command: "back" });
      if (!resp.ok) { failed(resp); return; }
      state.choice = null;
      await refresh();
    }

    async function finish(end: { index: number }): Promise<void> {
      state.error = null;
      const resp = await send<unknown>({ command: "end", index: end.index });
      if (!resp.ok) { failed(resp); return; }
      await refresh();
    }

    async function jump(index: number): Promise<void> {
      state.error = null;
      if (state.view && state.view.mode === "values") {
        const back = await send<unknown>({ command: "back" });
        if (!back.ok) { failed(back); return; }
        state.choice = null;
      }
      hooks.moving();
      const resp = await send<unknown>({ command: "jump", index });
      if (!resp.ok) { failed(resp); return; }
      const from = state.entries[index];
      state.entries.push({ kind: "jump", from: index, parent: from.parent, path: from.path });
      state.current = state.entries.length - 1;
      await refresh();
    }

    async function goBack(): Promise<void> {
      const mode = state.view && state.view.mode;
      if (mode === "values" || mode === "ended") { await cancelChoice(); return; }
      const entry = state.entries[state.current];
      if (entry && entry.parent !== null && entry.parent !== undefined) await jump(entry.parent);
    }

    // goToStart goes back to the first entry of the path to the current
    // one, as clicking it in the history pane does.
    async function goToStart(): Promise<void> {
      if (canGoToStart()) await jump(chainOf(state.current)[0]);
    }

    function canGoToStart(): boolean {
      const v = state.view;
      if (!v || state.current < 0) return false;
      return v.mode === "values" || v.mode === "ended" || chainOf(state.current).length > 1;
    }

    function canGoBack(): boolean {
      const v = state.view;
      if (!v) return false;
      if (v.mode === "values" || v.mode === "ended") return state.history.length > 0;
      const entry = state.entries[state.current];
      return !!entry && entry.parent !== null && entry.parent !== undefined;
    }

    // chainOf is the path to the engine's history entry i, as the indices
    // of the entries along it: a jump is a clone of the entry it jumps to,
    // so it stands in that entry's place.
    function chainOf(i: number): number[] {
      const entry = state.entries[i];
      if (!entry || entry.kind === "initial") return [i];
      if (entry.kind === "jump") return chainOf(entry.from).slice(0, -1).concat([i]);
      return chainOf(entry.parent!).concat([i]);
    }

    // originOf is the entry, not a jump, that the entry i is a clone of.
    function originOf(i: number): number {
      const entry = state.entries[i];
      return entry && entry.kind === "jump" ? originOf(entry.from) : i;
    }

    // pathReport is the path to the current entry as the file csdfrepl
    // -replay walks.
    function pathReport(): string {
      const entry = state.entries[state.current];
      const trace = state.history[state.current] ? state.history[state.current].trace : [];
      const steps = entry.path.steps.map((s) =>
        '{"event":' + JSON.stringify(s.event) + ',"src":' + JSON.stringify(s.src) + ',"dst":' + JSON.stringify(s.dst) +
        ',"drawn":' + JSON.stringify(s.drawn) + ',"values":' + s.values + "}");
      return '{"paths":[{"trace":' + JSON.stringify(trace) + ',"replay":{"initial":' + entry.path.initial +
        ',"steps":[' + steps.join(",") + "]}}]}\n";
    }

    // fail keeps text as the error, as a step failing does.
    function fail(text: string): void {
      state.error = text;
      hooks.changed();
    }

    // open starts the session of the diagram config describes on
    // transport, answering the engine's response.
    async function open(transport: Transport, config: PageConfig): Promise<EngineResponse<unknown>> {
      state.transport = transport;
      state.config = config;
      const created = (await transport.send({
        command: "session_new", path: config.path, content: config.diagram, includes: config.includes || undefined,
        lifted: config.lifted || undefined, spelled: config.spelled || undefined,
        checker: (config.python || config.go || { checker: undefined }).checker,
      })) as EngineResponse<unknown>;
      if (created.ok) state.session = created.session ?? "";
      return created;
    }

    // reset starts the session again on the transport it was opened on,
    // forgetting the path, and reads the engine.
    async function reset(): Promise<void> {
      const transport = state.transport!;
      const config = state.config!;
      const old = state.session;
      Object.assign(state, { view: null, history: [], entries: [], current: -1, choice: null, error: null });
      hooks.moving();
      await transport.send({ command: "session_rm", session: old });
      const created = await open(transport, config);
      if (!created.ok) { failed(created); return; }
      await refresh();
    }

    // The steps are taken in turn, so that each reads the session as the
    // steps asked before it leave it: going back clicked while the values
    // entered are taken goes back from the step they take. refresh, which
    // only reads the engine, is not a step: the steps call it, and the page
    // calls it once to start, before it offers any step.
    const inTurn = createTurns();
    return {
      state, open, reset: inTurn(reset), refresh, askFirst, admitsOf, admitsNone,
      choose: inTurn(choose), enterValues: inTurn(enterValues), cancelChoice: inTurn(cancelChoice), finish: inTurn(finish),
      jump: inTurn(jump), goBack: inTurn(goBack), goToStart: inTurn(goToStart),
      canGoToStart, canGoBack, chainOf, originOf, pathReport, fail,
    };
  }

  // lineIn is the line of the first of drawn in file, as a reader of one
  // file reads where an edge was drawn (core.LineIn): 0, which is no line,
  // when drawn has none there.
  function lineIn(drawn: Position[] | undefined, file: string): number {
    const p = (drawn || []).find((x) => x.file === file);
    return p ? p.line : 0;
  }

  ns.createTurns = createTurns;
  ns.createSession = createSession;
  ns.nextToAsk = nextToAsk;
  ns.admitsKey = admitsKey;
  ns.lineIn = lineIn;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
