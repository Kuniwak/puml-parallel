// The tutorial: the text of a step beside an animator of the diagram the
// step shows, put into what the step says on entering it.

// TutorialAction is an action of a step: a call of the animator's API.
interface TutorialAction {
  op: string;
  values?: unknown[];
  event?: string;
  src?: string;
  dst?: string;
}

// TutorialStep is a step as csdftutor writes it (shownStep): its text in
// HTML, the diagram it shows, and what it puts the animator into.
interface TutorialStep {
  html: string;
  diagram: string;
  view?: string;
  ui?: { hide?: string[]; disable?: string[] };
  actions?: TutorialAction[];
  emphasis?: TargetRefs;
  focus?: TargetRefs;
}

// TutorialScenario is the scenario as csdftutor writes it (shownScenario).
interface TutorialScenario {
  title: string;
  language: string;
  chapters: { title: string; steps: TutorialStep[] }[];
}

// PlacedStep is a step of the tutorial, by its chapter and its index in it.
interface PlacedStep {
  chapter: number;
  index: number;
  step: TutorialStep;
}

interface CsdfRepl {
  runStart(steps: { chapter: number; step: { diagram: string } }[], k: number): number;
}

// csdftutor is the tutorial of the page csdftutor writes, as tests drive it.
declare var csdftutor: {
  enter(k: number): Promise<void>;
  steps: PlacedStep[];
  animators: Map<string, { root: HTMLElement; repl: Repl }>;
  current(): number;
} | undefined;

(function (ns: CsdfRepl) {
  "use strict";

  const { translate, transports, connect, createRepl } = ns;

  // runStart is the first step of the row of steps that k is in, of one
  // chapter and showing one diagram: entering k walks the actions of each
  // step from it up to k.
  function runStart(steps: { chapter: number; step: { diagram: string } }[], k: number): number {
    let j = k;
    while (j > 0 && steps[j - 1].chapter === steps[k].chapter && steps[j - 1].step.diagram === steps[k].step.diagram) j--;
    return j;
  }

  // act calls the animator repl as the action a of a step says.
  function act(repl: Repl, a: TutorialAction): Promise<void> {
    switch (a.op) {
      case "enter": return repl.enter(a.values || []);
      case "choose": return repl.choose({ event: a.event!, src: a.src, dst: a.dst });
      case "back": return repl.back();
      case "toStart": return repl.toStart();
      case "reset": return repl.reset();
      default: throw new Error("no op " + JSON.stringify(a.op));
    }
  }

  // stepOfHash is the step the fragment hash, #chapter-step from 1, names
  // among steps, or -1.
  function stepOfHash(steps: PlacedStep[], hash: string): number {
    const m = /^#(\d+)-(\d+)$/.exec(hash);
    if (!m) return -1;
    return steps.findIndex((s) => s.chapter === Number(m[1]) - 1 && s.index === Number(m[2]) - 1);
  }

  function startTutorial(): void {
    const scenario: TutorialScenario = JSON.parse(document.getElementById("csdftutor-scenario")!.textContent!);
    const steps: PlacedStep[] = [];
    scenario.chapters.forEach((ch, c) => ch.steps.forEach((step, i) => steps.push({ chapter: c, index: i, step })));
    const part = (name: string) => document.querySelector<HTMLElement>('[data-part="' + name + '"]')!;
    // The tutorial is written in one language, its texts chosen in it.
    const language = scenario.language;
    const t = (id: string, args?: Args) => translate(language, id, args);

    // The animators share one engine and, when they suggest values, one
    // Python, each with its own checker, in one worker.
    let transport: Promise<Transport> | null = null;
    const engine = () => transport || (transport = transports.wasm());
    // animators are the animators made so far, by the name of their
    // diagram: {root, repl}.
    const animators = new Map<string, { root: HTMLElement; repl: Repl }>();
    function animatorOf(name: string): { root: HTMLElement; repl: Repl } {
      if (animators.has(name)) return animators.get(name)!;
      const template = [...document.querySelectorAll<HTMLTemplateElement>("template[data-animator]")].find((x) => x.dataset.animator === name)!;
      const config: PageConfig = JSON.parse([...document.querySelectorAll<HTMLScriptElement>("script[data-config]")].find((x) => x.dataset.config === name)!.textContent!);
      const root = template.content.firstElementChild!.cloneNode(true) as HTMLElement;
      part("tutorial-stage").appendChild(root);
      const repl = createRepl({ root, config, language });
      repl.start((tell) => connect(config, tell, engine));
      const made = { root, repl };
      animators.set(name, made);
      return made;
    }

    let current = -1;
    let entering = 0;

    // enter shows the step k: its text, and the animator of its diagram,
    // started again and walked by the actions of its row, then shown as
    // the step says. A later enter overtakes it.
    async function enter(k: number): Promise<void> {
      const token = ++entering;
      current = k;
      const { step } = steps[k];
      render();
      if (window.location.hash !== hashOf(k)) window.history.replaceState(null, "", hashOf(k));
      for (const [name, a] of animators) a.root.hidden = name !== step.diagram;
      const { root, repl } = animatorOf(step.diagram);
      root.hidden = false;
      const stage = part("tutorial-stage");
      delete stage.dataset.shown;
      try {
        await repl.ready;
        if (token !== entering) return;
        await repl.reset();
        for (let j = runStart(steps, k); j <= k; j++) {
          for (const a of steps[j].step.actions || []) {
            if (token !== entering) return;
            await act(repl, a);
          }
        }
        if (token !== entering) return;
        repl.setUI(step.ui || {});
        repl.setView(step.view || "diagram");
        repl.emphasize(step.emphasis || {});
        if (step.focus) repl.focus(step.focus);
      } catch (e) {
        if (token !== entering) return;
        const message = (e as { message?: unknown } | null)?.message;
        part("tutorial-text").appendChild(el("div", { class: "error", role: "alert", text: t("tutorial.stepFailed", { message: e && message ? message : String(e) }) }));
      }
      stage.dataset.shown = String(k);
    }

    function hashOf(k: number): string {
      return "#" + (steps[k].chapter + 1) + "-" + (steps[k].index + 1);
    }

    function el<K extends keyof HTMLElementTagNameMap>(tag: K, props?: Record<string, string>): HTMLElementTagNameMap[K] {
      const node = document.createElement(tag);
      for (const [k, v] of Object.entries(props || {})) {
        if (k === "class") node.className = v;
        else if (k === "text") node.textContent = v;
        else node.setAttribute(k, v);
      }
      return node;
    }

    // render shows the header, the text of the current step and the way
    // on.
    function render(): void {
      const title = scenario.title;
      part("tutorial-title").textContent = title;
      document.title = title;
      for (const node of document.querySelectorAll<HTMLElement>("header [data-msg], .tutorial-nav [data-msg]")) node.textContent = t(node.dataset.msg!);
      const contents = part("tutorial-contents");
      contents.replaceChildren(...scenario.chapters.map((ch, c) => {
        const group = el("optgroup", { label: t("tutorial.chapter", { n: c + 1, title: ch.title }) });
        ch.steps.forEach((s, i) => {
          const k = steps.findIndex((x) => x.chapter === c && x.index === i);
          const option = el("option", { value: String(k), text: t("tutorial.step", { chapter: c + 1, step: i + 1 }) });
          if (k === current) option.selected = true;
          group.appendChild(option);
        });
        return group;
      }));
      if (current < 0) return;
      const { chapter, step } = steps[current];
      const text = part("tutorial-text");
      text.replaceChildren(el("p", { class: "tutorial-chapter", text: t("tutorial.chapter", { n: chapter + 1, title: scenario.chapters[chapter].title }) }));
      const body = el("div", { class: "tutorial-body" });
      // The HTML is goldmark's of the step's Markdown, which leaves out any
      // HTML written in it.
      body.innerHTML = step.html;
      text.appendChild(body);
      (part("tutorial-prev") as HTMLButtonElement).disabled = current === 0;
      (part("tutorial-next") as HTMLButtonElement).disabled = current === steps.length - 1;
      part("tutorial-progress").textContent = t("tutorial.progress", { n: current + 1, total: steps.length });
    }

    part("tutorial-prev").addEventListener("click", () => { if (current > 0) enter(current - 1); });
    part("tutorial-next").addEventListener("click", () => { if (current < steps.length - 1) enter(current + 1); });
    part("tutorial-contents").addEventListener("change", (e) => enter(Number((e.target as HTMLSelectElement).value)));
    window.addEventListener("hashchange", () => {
      const k = stepOfHash(steps, window.location.hash);
      if (k >= 0 && k !== current) enter(k);
    });
    globalThis.csdftutor = { enter, steps, animators, current: () => current };
    if (steps.length > 0) enter(Math.max(0, stepOfHash(steps, window.location.hash)));
  }

  ns.runStart = runStart;
  if (typeof module === "object" && module.exports) module.exports = { runStart, stepOfHash };
  else startTutorial();
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
