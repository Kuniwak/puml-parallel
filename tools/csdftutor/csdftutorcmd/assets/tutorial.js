// The tutorial: the text of a step beside an animator of the diagram the
// step shows, put into what the step says on entering it.
(function (ns) {
  "use strict";

  const MESSAGES = globalThis.CSDFREPL_MESSAGES;
  const { chooseLanguage, translate, transports, createRepl } = ns;

  // runStart is the first step of the row of steps that k is in, of one
  // chapter and showing one diagram: entering k walks the actions of each
  // step from it up to k.
  function runStart(steps, k) {
    let j = k;
    while (j > 0 && steps[j - 1].chapter === steps[k].chapter && steps[j - 1].step.diagram === steps[k].step.diagram) j--;
    return j;
  }

  // act calls the animator repl as the action a of a step says.
  function act(repl, a) {
    switch (a.op) {
      case "enter": return repl.enter(a.values || []);
      case "choose": return repl.choose({ event: a.event, src: a.src, dst: a.dst });
      case "back": return repl.back();
      case "toStart": return repl.toStart();
      case "reset": return repl.reset();
      default: throw new Error("no op " + JSON.stringify(a.op));
    }
  }

  // stepOfHash is the step the fragment hash, #chapter-step from 1, names
  // among steps, or -1.
  function stepOfHash(steps, hash) {
    const m = /^#(\d+)-(\d+)$/.exec(hash);
    if (!m) return -1;
    return steps.findIndex((s) => s.chapter === Number(m[1]) - 1 && s.index === Number(m[2]) - 1);
  }

  function startTutorial() {
    const scenario = JSON.parse(document.getElementById("csdftutor-scenario").textContent);
    const steps = [];
    scenario.chapters.forEach((ch, c) => ch.steps.forEach((step, i) => steps.push({ chapter: c, index: i, step })));
    const part = (name) => document.querySelector('[data-part="' + name + '"]');
    // A reader who asks for no language is shown the tutorial in one its
    // texts are written in: the browser's, else the source language.
    const written = Object.keys(MESSAGES).filter((code) => steps.some((s) => s.step.html[code] !== undefined));
    let language = chooseLanguage(written, MESSAGES[scenario.source_lang] ? scenario.source_lang : "en");
    const t = (id, args) => translate(language, id, args);
    // shown is the text of texts in the language shown, else in English,
    // else in the language the tutorial is written in.
    const shown = (texts) => texts[language] !== undefined ? texts[language] : texts.en !== undefined ? texts.en : texts[scenario.source_lang] || "";

    let transport = null;
    const engine = () => transport || (transport = transports.wasm());
    // animators are the animators made so far, by the name of their
    // diagram: {root, repl}.
    const animators = new Map();
    function animatorOf(name) {
      if (animators.has(name)) return animators.get(name);
      const template = [...document.querySelectorAll("template[data-animator]")].find((x) => x.dataset.animator === name);
      const config = JSON.parse([...document.querySelectorAll("script[data-config]")].find((x) => x.dataset.config === name).textContent);
      const root = template.content.firstElementChild.cloneNode(true);
      part("tutorial-stage").appendChild(root);
      const repl = createRepl({ root, config, language });
      repl.start(() => engine());
      const made = { root, repl };
      animators.set(name, made);
      return made;
    }

    let current = -1;
    let entering = 0;

    // enter shows the step k: its text, and the animator of its diagram,
    // started again and walked by the actions of its row, then shown as
    // the step says. A later enter overtakes it.
    async function enter(k) {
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
        part("tutorial-text").appendChild(el("div", { class: "error", role: "alert", text: t("tutorial.stepFailed", { message: e && e.message ? e.message : String(e) }) }));
      }
      stage.dataset.shown = String(k);
    }

    function hashOf(k) {
      return "#" + (steps[k].chapter + 1) + "-" + (steps[k].index + 1);
    }

    function el(tag, props) {
      const node = document.createElement(tag);
      for (const [k, v] of Object.entries(props || {})) {
        if (k === "class") node.className = v;
        else if (k === "text") node.textContent = v;
        else node.setAttribute(k, v);
      }
      return node;
    }

    // render shows the header, the text of the current step and the way
    // on, in the language shown.
    function render() {
      document.documentElement.lang = language;
      const title = shown(scenario.title);
      part("tutorial-title").textContent = title;
      document.title = title;
      for (const node of document.querySelectorAll("header [data-msg], .tutorial-nav [data-msg]")) node.textContent = t(node.dataset.msg);
      const contents = part("tutorial-contents");
      contents.replaceChildren(...scenario.chapters.map((ch, c) => {
        const group = el("optgroup", { label: t("tutorial.chapter", { n: c + 1, title: shown(ch.title) }) });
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
      text.replaceChildren(el("p", { class: "tutorial-chapter", text: t("tutorial.chapter", { n: chapter + 1, title: shown(scenario.chapters[chapter].title) }) }));
      const body = el("div", { class: "tutorial-body" });
      // The HTML is goldmark's of the step's Markdown, which leaves out any
      // HTML written in it.
      body.innerHTML = shown(step.html);
      text.appendChild(body);
      part("tutorial-prev").disabled = current === 0;
      part("tutorial-next").disabled = current === steps.length - 1;
      part("tutorial-progress").textContent = t("tutorial.progress", { n: current + 1, total: steps.length });
    }

    function setupLanguages() {
      const select = part("language");
      for (const code of Object.keys(MESSAGES)) {
        const option = el("option", { value: code, text: MESSAGES[code]["language.name"] });
        if (code === language) option.selected = true;
        select.appendChild(option);
      }
      select.addEventListener("change", () => {
        language = select.value;
        try { window.localStorage.setItem("csdfrepl.language", language); } catch (e) { /* storage may be blocked */ }
        for (const a of animators.values()) a.repl.setLanguage(language);
        render();
      });
    }

    setupLanguages();
    part("tutorial-prev").addEventListener("click", () => { if (current > 0) enter(current - 1); });
    part("tutorial-next").addEventListener("click", () => { if (current < steps.length - 1) enter(current + 1); });
    part("tutorial-contents").addEventListener("change", (e) => enter(Number(e.target.value)));
    window.addEventListener("hashchange", () => {
      const k = stepOfHash(steps, window.location.hash);
      if (k >= 0 && k !== current) enter(k);
    });
    window.csdftutor = { enter, steps, animators, current: () => current };
    if (steps.length > 0) enter(Math.max(0, stepOfHash(steps, window.location.hash)));
  }

  ns.runStart = runStart;
  if (typeof module === "object" && module.exports) module.exports = { runStart, stepOfHash };
  else startTutorial();
})(globalThis.CSDFREPL = globalThis.CSDFREPL || {});
