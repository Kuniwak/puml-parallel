// The globals the scripts of a page share. Each script is a script, not a
// module, and puts what it defines in globalThis.CSDFREPL, which the
// scripts after it read; CsdfRepl is what they put there, each script
// adding what it defines.

// Messages are the words of the page (messages.ts): by language, by
// message ID.
type Messages = { en: Record<string, string> } & Record<string, Record<string, string>>;

// Args are what a message fills its {name} slots with.
type Args = Record<string, unknown>;

interface CsdfRepl {
  // words.ts
  translate(language: string, id: string, args?: Args): string;
}

declare var CSDFREPL: CsdfRepl;
declare var CSDFREPL_MESSAGES: Messages;
