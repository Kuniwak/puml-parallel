// How the animator shows values: of a state variable, of the instances of a
// family, and what a step changes of them.
(function (ns) {
  "use strict";

  // createValues makes them for the animator ctx, whose other parts they
  // reach through ctx.
  function createValues(ctx) {
    const { sess, families } = ctx;
    const el = (...args) => ctx.el(...args);
    const fieldChip = (...args) => ctx.fieldChip(...args);
    const isMap = (...args) => ctx.isMap(...args);
    const pieceColour = (...args) => ctx.pieceColour(...args);
    const show = (...args) => ctx.show(...args);
    const stateChip = (...args) => ctx.stateChip(...args);
    const t = (...args) => ctx.t(...args);
    const tNodes = (...args) => ctx.tNodes(...args);

    // valueView shows value as a reader sees it: a record as a table of its
    // keys and values, a list as a list (as a table of rows when its items
    // are records of the same keys), a string without quotes. Given before
    // (compare), the parts that differ from before are marked changed.
    function valueView(value, before, compare) {
      const differs = (a, b) => show(a) !== show(b);
      const mark = (node, a, b) => {
        if (compare && differs(a, b)) { node.classList.add("changed"); node.title = t("history.changed"); }
        return node;
      };
      if (isMap(value)) {
        const keys = Object.keys(value);
        if (keys.length === 0) return el("span", { class: "value-scalar", text: "{}" });
        const inner = compare && isMap(before);
        const table = el("table", { class: "value-table" });
        for (const k of keys) {
          const prev = inner ? before[k] : undefined;
          const cell = el("td", null, [valueView(value[k], prev, inner && k in before)]);
          if (inner && !(k in before)) mark(cell, value[k], undefined);
          table.appendChild(el("tr", null, [el("th", { text: k }), cell]));
        }
        return compare && !inner ? mark(table, value, before) : table;
      }
      if (Array.isArray(value)) {
        if (value.length === 0) return mark(el("span", { class: "value-scalar", text: "[]" }), value, before);
        const keys = value.every(isMap) ? Object.keys(value[0]) : null;
        const sameKeys = keys && keys.length > 0 && value.every((x) => show(Object.keys(x)) === show(keys));
        const inner = compare && Array.isArray(before);
        if (sameKeys) {
          const table = el("table", { class: "value-table value-rows" }, [el("tr", null, keys.map((k) => el("th", { text: k })))]);
          value.forEach((row, i) => {
            const prev = inner && isMap(before[i]) ? before[i] : undefined;
            table.appendChild(el("tr", null, keys.map((k) =>
              el("td", null, [valueView(row[k], prev ? prev[k] : undefined, inner && !!prev && k in prev)]))));
          });
          return compare && !inner ? mark(table, value, before) : table;
        }
        const list = el("ul", { class: "value-list" }, value.map((x, i) =>
          el("li", null, [valueView(x, inner ? before[i] : undefined, inner && i < before.length)])));
        return compare && !inner ? mark(list, value, before) : list;
      }
      const text = typeof value === "string" ? value : show(value);
      return mark(el("span", { class: "value-scalar", text }), value, before);
    }

    // variableView shows the value of the variable name: the instances of
    // a family by instancesView, or in words when there are none, anything
    // else by valueView.
    function variableView(name, value, before, compare) {
      if (isInstances(name, value)) return instancesView(name, value, isMap(before) ? before : undefined, compare);
      if (isFamily(name) && isMap(value) && Object.keys(value).length === 0) {
        const none = el("span", { class: "hint", text: t("instances.none") });
        if (compare && show(before) !== show(value)) { none.classList.add("changed"); none.title = t("history.changed"); }
        return none;
      }
      return valueView(value, before, compare);
    }

    function isFamily(name) {
      return sess.familyLabels.has(name) || Object.prototype.hasOwnProperty.call(families, name);
    }

    // isInstance says whether value is an instance of a family as the
    // engine writes it: {"at": local state, "fields": {...}}.
    function isInstance(value) {
      return isMap(value) && Object.keys(value).length === 2 && typeof value.at === "string" && isMap(value.fields);
    }

    function isInstances(name, value) {
      return isFamily(name) && isMap(value) && Object.keys(value).length > 0 && Object.values(value).every(isInstance);
    }

    // instancesView shows the instances of the family map one by one, as
    // the history shows a state: where each is, then its fields.
    function instancesView(map, value, before, compare) {
      return el("ul", { class: "instances" }, Object.keys(value).sort().map((id) =>
        instanceItem(map, id, value[id], before ? before[id] : undefined, compare)));
    }

    // instanceItem is the instance id of map, inst, in its piece's colour:
    // the label of its local state, then its fields as the history lists
    // the values of a state. Given before (compare), what differs from
    // before is marked changed; a new instance is marked whole.
    function instanceItem(map, id, inst, before, compare) {
      const known = compare && isInstance(before);
      const dot = el("span", { class: "dot" });
      dot.style.background = pieceColour(map, id).fill;
      const at = el("span", { class: "instance-at" }, [stateChip(localStateLabel(map, inst.at))]);
      if (known && before.at !== inst.at) { at.classList.add("changed"); at.title = t("history.changed"); }
      const fields = Object.entries(inst.fields).map(([name, value]) => ({ name, value }));
      const beforeFields = known ? Object.entries(before.fields).map(([name, value]) => ({ name, value })) : null;
      const item = el("li", { class: "instance" }, [
        el("div", { class: "instance-head" }, [dot, el("span", { class: "instance-id", text: id }), at]),
        fields.length > 0 ? valuesList(fields, beforeFields) : null,
      ]);
      if (compare && !known) { item.classList.add("changed"); item.title = t("history.changed"); }
      return item;
    }

    // localStateLabel is the label of the local state id of the diagram map.
    function localStateLabel(map, id) {
      return (sess.familyLabels.get(map) || {})[id] || id;
    }

    function valuesList(values, before) {
      if (!values || values.length === 0) return el("p", { class: "hint", text: t("history.noValues") });
      const list = el("dl", { class: "values" });
      for (const v of values) {
        const prev = before ? before.find((b) => b.name === v.name) : undefined;
        list.appendChild(el("dt", { text: v.name }));
        const dd = el("dd", null, [variableView(v.name, v.value, prev ? prev.value : undefined, !!prev)]);
        if (before && !prev) {
          dd.classList.add("changed");
          dd.title = t("history.changed");
        }
        list.appendChild(dd);
      }
      return list;
    }

    // paramsView shows the values params, by field name, the fields of the
    // event of tr took, in the order of the fields: each field as fieldChip
    // shows it, then its value.
    function paramsView(params, tr) {
      const out = el("span", { class: "params" });
      const fields = (tr && tr.fields) || [];
      const at = (name) => { const i = fields.findIndex((f) => f.name === name); return i < 0 ? fields.length : i; };
      Object.entries(params).sort(([a], [b]) => at(a) - at(b)).forEach(([name, value], i) => {
        if (i > 0) out.appendChild(document.createTextNode(", "));
        const field = fields.find((f) => f.name === name);
        out.appendChild(tNodes("suggest.set", { name: field ? fieldChip(field) : name, value: valueView(value, undefined, false) }));
      });
      return out;
    }

    // changesOf are the rows of what values make of the variables vars held
    // in previous, {name, before, after}, before or after null when there
    // was or is none: a map entry by entry, the instances of a family one
    // by one.
    function changesOf(vars, previous, values) {
      const rows = [];
      const view = (x) => valueView(x, undefined, false);
      vars.forEach((name, i) => {
        const before = previous.find((p) => p.name === name);
        const after = values[i];
        if (!before) { rows.push({ name, before: null, after: variableView(name, after, undefined, false) }); return; }
        if (show(before.value) === show(after)) return;
        if (isInstances(name, after) || (isFamily(name) && isInstances(name, before.value))) {
          rows.push(...instanceChanges(name, before.value, after));
          return;
        }
        if (isMap(before.value) && isMap(after)) {
          for (const key of new Set(Object.keys(before.value).concat(Object.keys(after)))) {
            const had = key in before.value, has = key in after;
            if (had && has && show(before.value[key]) === show(after[key])) continue;
            rows.push({
              name: name + "[" + key + "]",
              before: had ? view(before.value[key]) : null,
              after: has ? valueView(after[key], had ? before.value[key] : undefined, had) : null,
            });
          }
          return;
        }
        rows.push({ name, before: view(before.value), after: valueView(after, before.value, true) });
      });
      return rows;
    }

    // instanceChanges are the rows of what after makes of the instances of
    // map held in before, each shown as instanceItem shows it.
    function instanceChanges(map, before, after) {
      const rows = [];
      const prev = isMap(before) ? before : {};
      const next = isMap(after) ? after : {};
      const item = (id, inst, was, compare) => el("ul", { class: "instances" }, [instanceItem(map, id, inst, was, compare)]);
      for (const id of [...new Set(Object.keys(prev).concat(Object.keys(next)))].sort()) {
        if (show(prev[id]) === show(next[id])) continue;
        rows.push({
          name: map + "[" + id + "]",
          before: id in prev ? item(id, prev[id], undefined, false) : null,
          after: id in next ? item(id, next[id], prev[id], id in prev) : null,
        });
      }
      return rows;
    }

    // changesTable shows rows of changesOf as a table of each variable, its
    // value before and after, a dash where there is none.
    function changesTable(rows) {
      const none = () => el("span", { class: "none", text: t("changes.none") });
      return el("table", { class: "value-table changes" }, [
        el("tr", null, [el("th", { text: t("changes.variable") }), el("th", { text: t("changes.before") }), el("th", { text: t("changes.after") })]),
        ...rows.map((r) => el("tr", null, [
          el("th", { text: r.name }),
          el("td", null, [r.before || none()]),
          el("td", { class: r.before ? "" : "changed" }, [r.after || none()]),
        ])),
      ]);
    }

    return { valueView, variableView, isFamily, isInstance, isInstances, instancesView, instanceItem, localStateLabel, valuesList, paramsView, changesOf, instanceChanges, changesTable };
  }

  ns.createValues = createValues;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || {});
