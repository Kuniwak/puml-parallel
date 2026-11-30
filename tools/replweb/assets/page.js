// The page csdfreplweb writes: one animator in its body, under a header
// holding the title.
(function (ns) {
  "use strict";

  const { translate, transports, loadPython, connect, createRepl } = ns;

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
    repl.start((tell) => connect(config, tell, () => transports[config.transport || "wasm"](), loadPython));
  }

  startPage();
})(globalThis.CSDFREPL = globalThis.CSDFREPL || {});
