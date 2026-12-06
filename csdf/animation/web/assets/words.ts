// The words of the page: its messages (messages.ts) in the language it is
// written in.
(function (ns: CsdfRepl) {
  "use strict";

  const MESSAGES = globalThis.CSDFREPL_MESSAGES;

  // translate is the message id in language, its {name} slots filled by
  // args.
  function translate(language: string, id: string, args?: Args): string {
    const text = (MESSAGES[language] && MESSAGES[language][id]) || MESSAGES.en[id] || id;
    return text.replace(/\{(\w+)\}/g, (whole, name: string) =>
      args && Object.prototype.hasOwnProperty.call(args, name) ? String(args[name]) : whole);
  }

  ns.translate = translate;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
