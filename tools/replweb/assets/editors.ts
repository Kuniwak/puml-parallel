// The editors of values of a known shape (-shapes), entered as a form.
(function (ns: CsdfRepl) {
  "use strict";

  // createEditors makes them for the animator ctx, whose other parts they
  // reach through ctx.
  function createEditors(ctx: Ctx): EditorsParts {
    const { config } = ctx;
    const el: Ctx["el"] = (...args) => ctx.el(...args);
    const isInstance = (value: unknown): value is Instance => ctx.isInstance(value);
    const isMap = (value: unknown): value is Record<string, unknown> => ctx.isMap(value);
    const localStateLabel: Ctx["localStateLabel"] = (...args) => ctx.localStateLabel(...args);
    const show: Ctx["show"] = (...args) => ctx.show(...args);
    const t: Ctx["t"] = (...args) => ctx.t(...args);

    // typeShape is what csdfirbmc shapes (-shapes) says the values of the type
    // named type look like, or null when it says nothing worth showing: for
    // a map type K ⇸ V, that of V, each value under its key.
    function typeShape(type: string): { node: ShapeNode; key: string | null } | null {
      const types: Record<string, ShapeNode> = (config.shapes && config.shapes.types) || {};
      const known = (node: ShapeNode | undefined): node is ShapeNode => !!node && !!(node.kind !== "scalar" || (node.values || []).length > 0 || (node.examples || []).length > 0 || node.numeric);
      if (known(types[type])) return { node: types[type], key: null };
      const [key, value] = String(type).split("⇸").map((x) => x.trim());
      return value && known(types[value]) ? { node: types[value], key } : null;
    }

    // ---- Value editors: a value of a known shape entered as a form ----

    // An editor is {node, get, set, focus}: get() is {value} when every box
    // holds a value, else {problem}; set(value) shows value in the boxes.
    // Each fires "input" on node when edited.

    // editorOf is the editor of a value of the shape node.
    function editorOf(node: ShapeNode): Editor {
      if (node.kind === "record") return recordEditor(node);
      if (node.kind === "collection") return listEditor(node.items!);
      return leafEditor(node);
    }

    const UNKNOWN: ShapeNode = { kind: "scalar" };

    // edited tells the editors around node that it was edited.
    function edited(node: HTMLElement): void {
      node.dispatchEvent(new Event("input", { bubbles: true }));
    }

    // leafEditor is the editor of a scalar: a list to pick from for one of
    // values known, with any other value still enterable but for a truth
    // value; a number box for a number; else one line of JSON.
    function leafEditor(node: ShapeNode): Editor {
      const values = node.values || [];
      const truth = values.length === 2 && values.includes(true) && values.includes(false);
      const free = node.numeric ? numberEditor() : jsonEditor(node.examples || []);
      if (values.length === 0) return free;
      const OTHER = "other";
      const select = el("select", { class: "leaf" }, [
        el("option", { value: "", text: t("editor.unset") }),
        ...values.map((v, i) => el("option", { value: String(i), text: typeof v === "string" ? v : show(v) })),
        truth ? null : el("option", { value: OTHER, text: t("editor.other") }),
      ]);
      const pick = el("span", { class: "leaf-pick" }, [select, free.node]);
      const sync = () => { free.node.hidden = select.value !== OTHER; };
      select.addEventListener("change", () => { sync(); if (select.value === OTHER) free.focus(); edited(pick); });
      sync();
      return {
        node: pick,
        get: () => select.value === OTHER ? free.get() : select.value === "" ? { problem: true } : { value: values[Number(select.value)] },
        set: (v: unknown) => {
          const i = values.findIndex((x) => show(x) === show(v) || (typeof v === "string" && typeof x !== "string" && String(x) === v));
          select.value = i >= 0 ? String(i) : OTHER;
          if (i < 0) free.set(v);
          sync();
        },
        focus: () => select.focus(),
      };
    }

    function numberEditor(): Editor {
      const box = el("input", { type: "number", class: "leaf", step: "any" });
      return {
        node: box,
        get: () => box.value === "" || !Number.isFinite(Number(box.value)) ? { problem: true } : { value: Number(box.value) },
        set: (v: unknown) => { box.value = typeof v === "number" || (typeof v === "string" && v.trim() !== "" && Number.isFinite(Number(v))) ? String(Number(v)) : ""; },
        focus: () => box.focus(),
      };
    }

    // jsonEditor is one line of JSON, the constants examples shown in it
    // while it is empty.
    function jsonEditor(examples: unknown[]): Editor {
      const box = el("input", { type: "text", class: "leaf json", autocomplete: "off", spellcheck: "false" });
      if (examples && examples.length > 0) box.placeholder = examples.map(show).join(", ");
      return {
        node: box,
        get: () => { try { return box.value.trim() === "" ? { problem: true } : { value: JSON.parse(box.value) }; } catch (e) { return { problem: true }; } },
        set: (v: unknown) => { box.value = v === undefined ? "" : show(v); },
        focus: () => box.focus(),
      };
    }

    // rowTable is the editor of a value as a table of a key and a value a
    // row. keyOf(key, fixed) is the key of a row, valueOf(key) the editor of
    // its value; spread(value) are the rows of a value, {key, fixed, value},
    // and gather(pairs) the value of the rows' keys and values. Growing, rows
    // can be added; a row not fixed can be removed and moved by dragging its
    // key.
    function rowTable({ keyOf, valueOf, spread, gather, growing }: RowTableSpec): Editor {
      const body = el("tbody");
      const table = el("table", { class: "value-table editor-table" }, [body]);
      interface Row { key: KeyEditor; value: Editor; fixed: boolean; keyCell: HTMLElement; tr: HTMLElement }
      const rows: Row[] = [];
      const node = el("div", { class: "editor-wrap" }, [table]);
      const changed = () => edited(node);
      const renumber = () => rows.forEach((r, i) => { if (r.key.place) r.key.place(i); });
      let dragging: Row | null = null;
      const addRow = (key: unknown, fixed: boolean): Row => {
        const row = { key: keyOf(key, fixed), value: valueOf(key), fixed, keyCell: null, tr: null } as unknown as Row;
        row.keyCell = el("th", null, [row.key.node]);
        const remove = fixed ? null : el("button", { type: "button", class: "row-remove", "aria-label": t("editor.remove"), title: t("editor.remove"), text: "×",
          onclick: () => { rows.splice(rows.indexOf(row), 1); row.tr.remove(); renumber(); changed(); } });
        row.tr = el("tr", null, [row.keyCell, el("td", null, [row.value.node]), remove ? el("td", { class: "row-tools" }, [remove]) : null]);
        if (!fixed) draggable(row);
        rows.push(row);
        body.appendChild(row.tr);
        renumber();
        return row;
      };
      // draggable lets row be dragged by its key to another place among the
      // rows of this table, not of a table nested in it or around it.
      const draggable = (row: Row) => {
        const handle = row.keyCell;
        handle.classList.add("drag-handle");
        handle.setAttribute("draggable", "true");
        handle.title = t("editor.drag");
        handle.addEventListener("dragstart", (e) => { e.stopPropagation(); dragging = row; e.dataTransfer!.effectAllowed = "move"; e.dataTransfer!.setData("text/plain", ""); });
        handle.addEventListener("dragend", () => { dragging = null; });
        row.tr.addEventListener("dragover", (e) => { if (dragging && dragging !== row) { e.preventDefault(); e.stopPropagation(); } });
        row.tr.addEventListener("drop", (e) => {
          const from: Row | null = dragging;
          if (!from || from === row) return;
          e.preventDefault();
          e.stopPropagation();
          const i = rows.indexOf(from), j = rows.indexOf(row);
          rows.splice(i, 1);
          rows.splice(j, 0, from);
          body.insertBefore(from.tr, i < j ? row.tr.nextSibling : row.tr);
          dragging = null;
          renumber();
          changed();
        });
      };
      const set = (v: unknown) => {
        for (const r of rows.splice(0)) r.tr.remove();
        for (const { key, fixed, value } of spread(v)) {
          const r = addRow(key, fixed);
          if (value !== undefined) r.value.set(value);
        }
      };
      set(undefined);
      if (growing) {
        node.appendChild(el("button", { type: "button", class: "row-add", text: t("editor.add"),
          onclick: () => { const r = addRow(undefined, false); (r.key.focus ? r.key.focus() : r.value.focus()); changed(); } }));
      }
      return {
        node,
        get: (): Got => {
          const pairs: [unknown, unknown][] = [];
          for (const r of rows) {
            const k = r.key.get(), v = r.value.get();
            if ("problem" in k || "problem" in v) return { problem: true };
            pairs.push([k.value, v.value]);
          }
          return { value: gather(pairs) };
        },
        // filled is the value of the rows whose key and value are filled in.
        filled: () => gather(rows.map((r): [Got, Got] => [r.key.get(), r.value.get()])
          .filter((p): p is [{ value: unknown }, { value: unknown }] => "value" in p[0] && "value" in p[1]).map(([k, v]): [unknown, unknown] => [k.value, v.value])),
        set,
        focus: () => { const r = rows[0]; if (r) (r.key.focus && !r.fixed ? r.key.focus() : r.value.focus()); else table.focus(); },
      };
    }

    // fixedKey is the key key, as it is.
    function fixedKey(key: string): KeyEditor {
      return { node: el("span", { text: key }), get: () => ({ value: key }) };
    }

    // writtenKey is a key written, as keyNode tells when it tells which
    // values or that a number, else as text; key is what it starts with.
    function writtenKey(keyNode: ShapeNode | null, key: unknown): KeyEditor {
      const editor = keyNode && ((keyNode.values || []).length > 0 || keyNode.numeric) ? leafEditor(keyNode) : textKeyEditor();
      if (key !== undefined) editor.set(key);
      return {
        node: editor.node,
        focus: () => editor.focus(),
        get: (): Got => { const k = editor.get(); return "problem" in k ? k : { value: typeof k.value === "string" ? k.value : show(k.value) }; },
      };
    }

    // placeKey is the key of a list's row, its place.
    function placeKey(): KeyEditor {
      const node = el("span");
      let at = 0;
      return { node, place: (i: number) => { at = i; node.textContent = String(i); }, get: () => ({ value: at }) };
    }

    // recordEditor is the editor of a record of the shape node: a row each
    // attribute, which stay when the checks declare it; else attributes
    // can be added and removed. valueOf(key) is the editor of an attribute.
    function recordEditor(node: ShapeNode, valueOf = (key: unknown) => editorOf(node.fields![key as string] || UNKNOWN)): Editor {
      const open = !node.declared;
      const names = Object.keys(node.fields!);
      return rowTable({
        keyOf: (key, fixed) => fixed ? fixedKey(key as string) : writtenKey(null, key),
        valueOf,
        spread: (v) => {
          const given = isMap(v) ? v : {};
          return names.concat(Object.keys(given).filter((k) => !names.includes(k)))
            .map((key) => ({ key, fixed: !open, value: given[key] }));
        },
        gather: (pairs) => Object.fromEntries(pairs as [PropertyKey, unknown][]),
        growing: open,
      });
    }

    // mapEditor is the editor of a map whose keys are of the shape keyNode,
    // or unknown when null, and whose values valueOf() edits.
    function mapEditor(keyNode: ShapeNode | null, valueOf: (key: unknown) => Editor): Editor {
      return rowTable({
        keyOf: (key) => writtenKey(keyNode, key),
        valueOf,
        spread: (v) => Object.entries(isMap(v) ? v : {}).map(([key, value]) => ({ key, fixed: false, value })),
        gather: (pairs) => Object.fromEntries(pairs as [PropertyKey, unknown][]),
        growing: true,
      });
    }

    // listEditor is the editor of a list of items of the shape items.
    function listEditor(items: ShapeNode): Editor {
      return rowTable({
        keyOf: () => placeKey(),
        valueOf: () => editorOf(items),
        spread: (v) => (Array.isArray(v) ? v : []).map((value) => ({ key: undefined, fixed: false, value })),
        gather: (pairs) => pairs.map(([, value]) => value),
        growing: true,
      });
    }

    // instancesEditor is the editor of the instances of a local diagram,
    // as shape tells of them: a row each instance by its ID, with the local
    // state it is at and the fields it holds there.
    function instancesEditor(shape: InstanceShape): Editor {
      return mapEditor(keyNodeOf(shape.key_type), () => instanceEditor(shape));
    }

    // keyNodeOf is the shape -shapes gives of the key type named type when
    // it is a scalar, else null.
    function keyNodeOf(type: string | undefined): ShapeNode | null {
      const node: ShapeNode | undefined = ((config.shapes && config.shapes.types) || {})[type as string];
      return node && node.kind === "scalar" ? node : null;
    }

    // typeEditor is the editor of a value of the type named type: as -shapes
    // tells of it, else one line of JSON.
    function typeEditor(type: string | undefined): Editor {
      return varEditor(type) || jsonEditor([]);
    }

    // instanceEditor is the editor of an instance: the local state it is at,
    // picked, and a table of the fields it holds there, which follows the
    // state picked, keeping the values of the fields of the same names.
    function instanceEditor(shape: InstanceShape): Editor {
      const at = el("select", { class: "leaf instance-state" }, [
        el("option", { value: "", text: t("editor.unset") }),
        ...shape.states.map((s) => el("option", { value: s.state, text: localStateLabel(shape.map, s.state) })),
      ]);
      const holder = el("div", { class: "instance-fields" });
      let fields: Editor | null = null;
      const local = () => shape.states.find((s) => s.state === at.value);
      const build = (values: Record<string, unknown> | undefined) => {
        const s = local();
        const names = s ? (s.fields || []).map((f) => f.name) : [];
        fields = s && names.length > 0 ? recordEditor(
          { declared: true, fields: Object.fromEntries(names.map((n) => [n, UNKNOWN])) },
          (key) => typeEditor(s.fields!.find((f) => f.name === key)!.type)) : null;
        if (fields && values) fields.set(Object.fromEntries(names.filter((n) => n in values).map((n) => [n, values[n]])));
        holder.replaceChildren(...(fields ? [fields.node] : []));
      };
      const kept = () => (fields ? fields.filled!() : {}) as Record<string, unknown>;
      at.addEventListener("change", () => { build(kept()); edited(node); });
      const node = el("div", { class: "instance-editor" }, [at, holder]);
      build(undefined);
      return {
        node,
        get: (): Got => {
          if (!local()) return { problem: true };
          const v: Got = fields ? fields.get() : { value: {} };
          return "problem" in v ? v : { value: { at: at.value, fields: v.value } };
        },
        set: (v: unknown) => {
          at.value = isInstance(v) && shape.states.some((s) => s.state === v.at) ? v.at : "";
          build(isInstance(v) ? v.fields : undefined);
        },
        focus: () => at.focus(),
      };
    }

    // textKeyEditor is a key as written, a string.
    function textKeyEditor(): Editor {
      const box = el("input", { type: "text", class: "leaf key", autocomplete: "off", spellcheck: "false" });
      return {
        node: box,
        get: () => box.value === "" ? { problem: true } : { value: box.value },
        set: (v: unknown) => { box.value = v === undefined ? "" : String(v); },
        focus: () => box.focus(),
      };
    }

    // varEditor is the editor of a value of the type named type, as -shapes
    // tells of it, or null when it tells nothing. A record of a type the
    // checks declare keeps its attributes; one the clauses reveal may have
    // more, and so takes rows added.
    function varEditor(type: string | undefined): Editor | null {
      const shape = typeShape(type as string);
      if (!shape) return null;
      const declared = (config.shapes && config.shapes.declared) || [];
      if (!shape.key) return editorOf(markDeep(shape.node, declared.includes(type as string)));
      const valueNode = markDeep(shape.node, declared.includes(String(type).split("⇸")[1].trim()));
      return mapEditor(keyNodeOf(shape.key), () => editorOf(valueNode));
    }

    // markDeep is node with every record in it marked declared, or not.
    function markDeep(node: ShapeNode, declared: boolean): ShapeNode {
      if (node.kind === "record") return { ...node, declared, fields: Object.fromEntries(Object.entries(node.fields!).map(([k, v]) => [k, markDeep(v, declared)])) };
      if (node.kind === "collection") return { ...node, items: markDeep(node.items!, declared) };
      return node;
    }

    // withJSON is editor with a "{}" button, kept out of the way, that shows
    // a box of the value as JSON text, read and written both ways.
    function withJSON(editor: Editor): Editor {
      const text = el("textarea", { class: "json-text", rows: "3", spellcheck: "false", hidden: "" });
      const toggle = el("button", { type: "button", class: "json-toggle", "aria-label": t("editor.json"), title: t("editor.json"), "aria-expanded": "false", text: "{}" });
      const fill = () => { const v = editor.get(); text.value = "value" in v ? show(v.value) : ""; };
      toggle.addEventListener("click", () => {
        text.hidden = !text.hidden;
        toggle.setAttribute("aria-expanded", String(!text.hidden));
        if (!text.hidden) { fill(); text.focus(); }
      });
      editor.node.addEventListener("input", () => { if (!text.hidden && document.activeElement !== text) fill(); });
      text.addEventListener("input", () => {
        try { editor.set(JSON.parse(text.value)); text.classList.remove("bad"); } catch (e) { text.classList.add("bad"); }
      });
      return { ...editor, toggle, node: el("div", { class: "editor" }, [editor.node, text]) };
    }

    return { typeShape, editorOf, edited, leafEditor, numberEditor, jsonEditor, rowTable, fixedKey, writtenKey, placeKey, recordEditor, mapEditor, listEditor, instancesEditor, keyNodeOf, typeEditor, instanceEditor, textKeyEditor, varEditor, markDeep, withJSON };
  }

  ns.createEditors = createEditors;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
