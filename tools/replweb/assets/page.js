// The page csdfreplweb writes: one animator in its body, under a header
// holding the title.
(function (ns) {
  "use strict";

  const { translate, transports, loadPython, createRepl } = ns;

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

  // startPage starts the page of one animator: its header and the
  // animator, the rest of the page, in the language it was written in.
  function startPage() {
    const config = JSON.parse(document.getElementById("csdfrepl-config").textContent);
    const language = config.language || "en";
    const repl = createRepl({ root: document.querySelector('[data-part="animator"]'), config, language });
    const title = translate(language, "app.title", { name: config.title });
    document.querySelector('[data-part="title"]').textContent = title;
    document.title = title;
    window.csdfrepl = repl;
    repl.start((tell) => connectPage(config, tell));
  }

  startPage();
})(globalThis.CSDFREPL = globalThis.CSDFREPL || {});
