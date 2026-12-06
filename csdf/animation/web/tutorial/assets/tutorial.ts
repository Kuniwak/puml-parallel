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

  // runStart is the first step of the row of steps that k is in, of one
  // chapter and showing one diagram: entering k walks the actions of each
  // step from it up to k.
  function runStart(steps: { chapter: number; step: { diagram: string } }[], k: number): number {
    let j = k;
    while (j > 0 && steps[j - 1].chapter === steps[k].chapter && steps[j - 1].step.diagram === steps[k].step.diagram) j--;
    return j;
  }

  ns.runStart = runStart;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
