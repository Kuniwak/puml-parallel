// The words of the page: the language it is shown in, and its messages
// (messages.js) in that language.
(function (ns) {
  "use strict";

  const MESSAGES = globalThis.CSDFREPL_MESSAGES;

  // chooseLanguage is the language a page opens in: the one its link asks
  // for, else the one the tester chose last, else the browser's among
  // those offered, else fallback. A page offers every language by default,
  // and falls back to English.
  function chooseLanguage(offered = Object.keys(MESSAGES), fallback = "en") {
    const asked = new URLSearchParams(window.location.search).get("lang");
    if (asked && MESSAGES[asked]) return asked;
    try {
      const saved = window.localStorage.getItem("csdfrepl.language");
      if (saved && MESSAGES[saved]) return saved;
    } catch (e) { /* storage may be blocked */ }
    const wanted = navigator.languages || [navigator.language || "en"];
    for (const tag of wanted) {
      const base = String(tag).toLowerCase().split("-")[0];
      if (MESSAGES[base] && offered.includes(base)) return base;
    }
    return fallback;
  }
  // translate is the message id in language, its {name} slots filled by
  // args.
  function translate(language, id, args) {
    const text = (MESSAGES[language] && MESSAGES[language][id]) || MESSAGES.en[id] || id;
    return text.replace(/\{(\w+)\}/g, (whole, name) =>
      args && Object.prototype.hasOwnProperty.call(args, name) ? String(args[name]) : whole);
  }

  ns.chooseLanguage = chooseLanguage;
  ns.translate = translate;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || {});
