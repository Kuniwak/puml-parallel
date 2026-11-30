// The words of the page: its messages (messages.js) in the language it is
// written in.
(function (ns) {
  "use strict";

  const MESSAGES = globalThis.CSDFREPL_MESSAGES;

  // translate is the message id in language, its {name} slots filled by
  // args.
  function translate(language, id, args) {
    const text = (MESSAGES[language] && MESSAGES[language][id]) || MESSAGES.en[id] || id;
    return text.replace(/\{(\w+)\}/g, (whole, name) =>
      args && Object.prototype.hasOwnProperty.call(args, name) ? String(args[name]) : whole);
  }

  ns.translate = translate;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || {});
