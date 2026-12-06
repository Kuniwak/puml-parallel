// The words of the tutorial around the animators, added to those of the
// animators (CSDFREPL_MESSAGES) by message ID and language.
(function (messages: Messages) {
  "use strict";

  Object.assign(messages.en, {
    "tutorial.prev": "Back",
    "tutorial.next": "Next",
    "tutorial.progress": "{n} / {total}",
    "tutorial.chapter": "Chapter {n}: {title}",
    "tutorial.step": "{chapter}.{step}",
    "tutorial.stepFailed": "This step could not be shown: {message}",
  });
  Object.assign(messages.ja, {
    "tutorial.prev": "前へ",
    "tutorial.next": "次へ",
    "tutorial.progress": "{n} / {total}",
    "tutorial.chapter": "第 {n} 章 {title}",
    "tutorial.step": "{chapter}.{step}",
    "tutorial.stepFailed": "この手順を再現できませんでした: {message}",
  });
})(globalThis.CSDFREPL_MESSAGES);
