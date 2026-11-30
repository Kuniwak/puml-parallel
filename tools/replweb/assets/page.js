// The page csdfreplweb writes: one animator in its body, under a header
// holding the title and the language chosen.
(function (ns) {
  "use strict";

  const MESSAGES = globalThis.CSDFREPL_MESSAGES;
  const { chooseLanguage, translate, transports, loadPython, createRepl } = ns;

  // connectPage starts the engine the page carries and, when the page
  // suggests values, the Python it asks, telling the animator what it is
  // doing through tell; it answers the transport.
  async function connectPage(config, tell) {
    const engine = transports[config.transport || "wasm"]();
    if (config.python) {
      tell.hint("app.loadingChecker");
      try {
        const started = performance.now();
        await loadPython(config.python);
        tell.suggesting(performance.now() - started);
      } catch (e) {
        tell.notice("suggest.unavailable", { message: String(e && e.message ? e.message : e) });
      }
    }
    return engine;
  }

  // startPage starts the page of one animator: its header, in the language
  // chosen, and the animator, the rest of the page.
  function startPage() {
    const config = JSON.parse(document.getElementById("csdfrepl-config").textContent);
    let language = chooseLanguage();
    const repl = createRepl({ root: document.querySelector('[data-part="animator"]'), config, language });
    const renderHeader = () => {
      document.documentElement.lang = language;
      const title = translate(language, "app.title", { name: config.title });
      document.querySelector('[data-part="title"]').textContent = title;
      document.title = title;
      for (const node of document.querySelectorAll("header [data-msg]")) node.textContent = translate(language, node.dataset.msg);
    };
    const select = document.querySelector('[data-part="language"]');
    for (const code of Object.keys(MESSAGES)) {
      const option = document.createElement("option");
      option.value = code;
      option.textContent = MESSAGES[code]["language.name"];
      if (code === language) option.selected = true;
      select.appendChild(option);
    }
    select.addEventListener("change", () => {
      language = select.value;
      try { window.localStorage.setItem("csdfrepl.language", language); } catch (e) { /* storage may be blocked */ }
      renderHeader();
      repl.setLanguage(language);
    });
    renderHeader();
    window.csdfrepl = repl;
    repl.start((tell) => connectPage(config, tell));
  }

  startPage();
})(globalThis.CSDFREPL = globalThis.CSDFREPL || {});
