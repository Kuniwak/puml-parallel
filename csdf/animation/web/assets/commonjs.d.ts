// module is CommonJS's, where Node's tests load a script; a page has none.
// The tests, type-checked with Node's own types, leave this out.
declare var module: { exports: unknown } | undefined;
