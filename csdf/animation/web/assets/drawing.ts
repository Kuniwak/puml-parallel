// The drawing of the animator: the marks on the SVG PlantUML renders, the
// pieces of the instances, zooming, and which part of it is shown.
(function (ns: CsdfRepl) {
  "use strict";

  // A local state with more instances than this shows the first of them
  // and the number of the others, until clicked.
  const PIECE_LIMIT = 6;
  // The colours of the pieces of the instances, each with the colour of
  // its text; none is the colour of the whole's piece.
  const PALETTE: Colour[] = [
    { fill: "#e69f00", text: "#000000" }, { fill: "#56b4e9", text: "#000000" },
    { fill: "#009e73", text: "#ffffff" }, { fill: "#f0e442", text: "#000000" },
    { fill: "#cc79a7", text: "#000000" }, { fill: "#d55e00", text: "#ffffff" },
    { fill: "#7f3c8d", text: "#ffffff" }, { fill: "#8c6d31", text: "#ffffff" },
  ];
  const WHOLE_COLOUR: Colour = { fill: "#0b57d0", text: "#ffffff" };
  const MORE_COLOUR: Colour = { fill: "#ffffff", text: "#333333" };

  // createDrawing makes them for the animator ctx, whose other parts they
  // reach through ctx.
  function createDrawing(ctx: Ctx): DrawingParts {
    const { config, app, sess, families, highlights, localLinks } = ctx;
    const admitsNone: Ctx["admitsNone"] = (...args) => ctx.admitsNone(...args);
    const chooseByHand: Ctx["chooseByHand"] = (...args) => ctx.chooseByHand(...args);
    const el: Ctx["el"] = (...args) => ctx.el(...args);
    const part: Ctx["part"] = (...args) => ctx.part(...args);
    const renderControls: Ctx["renderControls"] = (...args) => ctx.renderControls(...args);
    const t: Ctx["t"] = (...args) => ctx.t(...args);

    // renderLegend shows what each mark on the drawing means, by a small
    // sample of the mark.
    function renderLegend(): void {
      const legend = part("legend");
      if (!config.highlighted) { legend.replaceChildren(el("span", { text: t("diagram.noHighlights") })); return; }
      const items: [string, string][] = [["whole", "legend.current"]];
      if (Object.keys(families).length > 0) items.push(["piece", "legend.piece"]);
      items.push(["choosable", "legend.choosable"], ["visited", "legend.visited"], ["filtered", "legend.filtered"]);
      legend.replaceChildren(...items.map(([kind, id]) =>
        el("span", { class: "legend-item" }, [el("span", { class: "swatch swatch-" + kind }), el("span", { text: t(id) })])));
    }

    // ---- The drawing ----

    const marks = ["csdf-occupied", "csdf-current", "csdf-pending", "csdf-choosable", "csdf-visited", "csdf-visited-state", "csdf-filtered", "csdf-emphasis"];

    // svgElement is the element of the drawing whose ID is id, or null.
    function svgElement(id: string | null | undefined): SVGGraphicsElement | null {
      if (!id) return null;
      if (!app.svgIds) app.svgIds = new Map([...part("diagram").querySelectorAll<SVGGraphicsElement>("svg [id]")].map((n): [string, SVGGraphicsElement] => [n.id, n]));
      return app.svgIds.get(id) || null;
    }

    function linkOf(line: number | undefined): SVGGraphicsElement | null {
      return line ? svgElement(highlights.links[String(line)]) : null;
    }

    function localLinkOf(move: { map: string; local_edge: number }): SVGGraphicsElement | null {
      const f = families[move.map];
      return f && f.edges ? svgElement(f.edges[String(move.local_edge)]) : null;
    }

    // linksOf are the links that draw tr: its own, or those of its moves.
    function linksOf(tr: { drawn?: Position[]; moves?: Move[] }): SVGGraphicsElement[] {
      const out: SVGGraphicsElement[] = [];
      const own = linkOf(ns.lineIn(tr.drawn, config.path));
      if (own) out.push(own);
      for (const m of tr.moves || []) {
        const link = localLinkOf(m);
        if (link) out.push(link);
      }
      return out;
    }

    function markHovered(): void {
      for (const node of part("diagram").querySelectorAll(".csdf-hovered")) node.classList.remove("csdf-hovered");
      if (app.hovered) for (const link of linksOf(app.hovered)) link.classList.add("csdf-hovered");
    }

    // pieceColour is the colour of the piece of the instance id of map: the
    // colours of PALETTE in the order the page first meets the instances, so
    // an instance keeps its colour for the whole session.
    function pieceColour(map: string, id: string): Colour {
      const key = map + "\u0000" + id;
      if (!app.colours.has(key)) app.colours.set(key, PALETTE[app.colours.size % PALETTE.length]);
      return app.colours.get(key)!;
    }

    // drawPiece draws on overlay a round badge reading label, its left end
    // at x and its middle at y, in colour, and answers it and its width.
    function drawPiece(overlay: SVGGElement, x: number, y: number, label: string, colour: Colour, cls: string, tip: string): { node: SVGGElement; width: number } {
      const ns = "http://www.w3.org/2000/svg";
      const g = document.createElementNS(ns, "g");
      g.setAttribute("class", cls);
      const title = document.createElementNS(ns, "title");
      title.textContent = tip;
      const rect = document.createElementNS(ns, "rect");
      const text = document.createElementNS(ns, "text");
      text.textContent = label;
      text.setAttribute("y", String(y));
      text.setAttribute("dominant-baseline", "central");
      text.setAttribute("text-anchor", "middle");
      text.setAttribute("fill", colour.text);
      g.append(title, rect, text);
      overlay.appendChild(g);
      const h = cls.includes("csdf-piece-whole") ? 22 : 16;
      const w = Math.max(h, text.getComputedTextLength() + h * 0.7);
      text.setAttribute("x", String(x + w / 2));
      rect.setAttribute("x", String(x));
      rect.setAttribute("y", String(y - h / 2));
      rect.setAttribute("width", String(w));
      rect.setAttribute("height", String(h));
      rect.setAttribute("rx", String(h / 2));
      rect.setAttribute("fill", colour.fill);
      return { node: g, width: w };
    }

    // renderPieces draws the pieces on the drawing: the whole's piece on the
    // box of the state the diagram is in (whole), and on the box of each local
    // state one piece per instance there, in the instance's colour, side by
    // side along the top edge of the box. A state with no box gets no piece.
    function renderPieces(v: View, whole: SVGGraphicsElement | null): void {
      const svg = part("diagram").querySelector("svg");
      if (!svg) return;
      const old = svg.querySelector("#csdf-overlay");
      if (old) old.remove();
      const overlay = document.createElementNS("http://www.w3.org/2000/svg", "g");
      overlay.id = "csdf-overlay";
      svg.appendChild(overlay);
      if (whole) {
        const bbox = whole.getBBox();
        drawPiece(overlay, bbox.x + 6, bbox.y, t("piece.whole"), WHOLE_COLOUR, "csdf-piece csdf-piece-whole", t("legend.current"));
      }
      for (const fv of v.families || []) {
        const f = families[fv.map];
        if (!f) continue;
        for (const [state, ids] of Object.entries(fv.instances || {})) {
          const box = svgElement(f.states[state]);
          if (!box || ids.length === 0) continue;
          const key = fv.map + "/" + state;
          const shown = ids.length <= PIECE_LIMIT || app.expanded.has(key) ? ids : ids.slice(0, PIECE_LIMIT - 1);
          const bbox = box.getBBox();
          let x = bbox.x + 6;
          for (const id of shown) {
            const piece = drawPiece(overlay, x, bbox.y, id, pieceColour(fv.map, id), "csdf-piece", t("piece.title", { id, state }));
            piece.node.dataset.map = fv.map;
            piece.node.dataset.state = state;
            x += piece.width + 3;
          }
          if (ids.length > PIECE_LIMIT) {
            const label = app.expanded.has(key) ? "−" : t("instances.more", { n: ids.length - shown.length });
            const more = drawPiece(overlay, x, bbox.y, label, MORE_COLOUR, "csdf-piece csdf-piece-more", t("instances.title", { state, ids: ids.join(", ") }));
            more.node.dataset.key = key;
          }
        }
      }
      applyDrawing();
    }

    // elementsOf are the elements of the drawing that draw targets, what
    // resolveTargets answers.
    function elementsOf(targets: Targets): SVGGraphicsElement[] {
      return [
        ...targets.states.map((id) => svgElement(highlights.states[id])),
        ...targets.edges.map(linkOf),
        ...targets.localStates.map((s) => svgElement(families[s.map] && families[s.map].states[s.state])),
        ...targets.localEdges.map((e) => localLinkOf({ map: e.map, local_edge: e.edge })),
      ].filter((n): n is SVGGraphicsElement => !!n);
    }

    // choosableLinks are the links of the transitions out of the current
    // state of v that can be chosen: possible and not refused by the
    // checker.
    function choosableLinks(v: View): Set<SVGGraphicsElement> {
      return new Set((v.transitions || []).filter((x) => possible(v, x) && !admitsNone(x)).flatMap(linksOf));
    }

    // refused unmarks, once the checker has refused tr, the links of tr no
    // other transition still choosable takes, leaving the rest of the
    // drawing as it is: only those marks can change.
    function refused(tr: Transition): void {
      const v = sess.view;
      if (!v || v.mode !== "command") return;
      const still = choosableLinks(v);
      for (const link of linksOf(tr)) if (!still.has(link)) link.classList.remove("csdf-choosable");
    }

    function renderDiagram(): void {
      for (const mark of marks) {
        for (const node of part("diagram").querySelectorAll("." + mark)) node.classList.remove(mark);
      }
      for (const node of elementsOf(app.emphasis)) node.classList.add("csdf-emphasis");
      const v = sess.view;
      if (!v) return;
      for (const entry of sess.entries) {
        if (entry.kind !== "step") continue;
        const link = linkOf(ns.lineIn(entry.drawn, config.path));
        if (link) link.classList.add("csdf-visited");
        for (const m of entry.moves || []) {
          const local = localLinkOf(m);
          if (local) local.classList.add("csdf-visited");
        }
      }
      for (const o of [...occupiedStates(v), ...emptyInits(v)]) o.node.classList.add("csdf-occupied");
      markHovered();
      for (const h of sess.history) {
        const node = svgElement(highlights.states[h.state.state_id]);
        if (node) node.classList.add("csdf-visited-state");
      }
      if (sess.entries.length > 0) {
        const start = svgElement(highlights.start);
        if (start) start.classList.add("csdf-visited");
      }
      if (v.mode === "values") {
        const pending = v.pending!;
        const target = svgElement(highlights.states[pending.group.state_id]);
        if (target) target.classList.add("csdf-pending");
        if (pending.previous) {
          const from = svgElement(highlights.states[pending.previous.state_id]);
          if (from) from.classList.add("csdf-current");
          renderPieces(v, from);
        } else renderPieces(v, null);
        const links = sess.choice ? linksOf(sess.choice.transition) : [svgElement(highlights.start)];
        for (const link of links) if (link) link.classList.add("csdf-choosable");
        return;
      }
      const current = svgElement(highlights.states[v.state!.state_id]);
      if (current) current.classList.add("csdf-current");
      renderPieces(v, current);
      if (v.mode === "command") {
        for (const link of choosableLinks(v)) link.classList.add("csdf-choosable");
        const filter = app.edgeFilter;
        if (filter) {
          const link = localLinkOf({ map: filter.map, local_edge: filter.edge });
          if (link) link.classList.add("csdf-filtered");
        }
      }
    }

    function onDiagramClick(e: MouseEvent): void {
      const v = sess.view;
      if (!v || v.mode !== "command" || app.ui.disable.has("diagram")) return;
      const more = (e.target as Element).closest<SVGGElement>("g.csdf-piece-more");
      if (more) {
        const key = more.dataset.key!;
        if (app.expanded.has(key)) app.expanded.delete(key); else app.expanded.add(key);
        renderDiagram();
        return;
      }
      const group = (e.target as Element).closest("g.csdf-choosable");
      if (!group) return;
      const local = localLinks[group.id];
      if (local) {
        const same = app.edgeFilter && app.edgeFilter.map === local.map && app.edgeFilter.edge === local.edge;
        app.edgeFilter = same ? null : local;
        renderControls();
        renderDiagram();
        return;
      }
      const tr = (v.transitions || []).find((x) => { const line = ns.lineIn(x.drawn, config.path); return line && highlights.links[String(line)] === group.id; });
      if (tr) chooseByHand(tr);
    }

    // Zoom by scaling the drawing; pan by dragging or scrolling.
    function setupDiagram(): void {
      const box = part("diagram");
      const svg = box.querySelector("svg");
      box.addEventListener("click", onDiagramClick);
      if (!svg) return;
      const width = parseFloat(svg.getAttribute("width")!) || svg.getBoundingClientRect().width;
      const height = parseFloat(svg.getAttribute("height")!) || svg.getBoundingClientRect().height;
      app.drawing = { svg, viewBox: svg.getAttribute("viewBox") || `0 0 ${width} ${height}`, width, height };
      const apply = applyDrawing;
      // zoomTo keeps the point of the drawing at the middle of the pane
      // where it was, as far as the edges of the drawing allow.
      const zoomTo = (scale: number) => {
        const [mx, my] = slackOf();
        const cx = (box.scrollLeft - mx + box.clientWidth / 2) / app.scale;
        const cy = (box.scrollTop - my + box.clientHeight / 2) / app.scale;
        app.scale = scale;
        apply();
        const [nx, ny] = slackOf();
        box.scrollLeft = cx * scale + nx - box.clientWidth / 2;
        box.scrollTop = cy * scale + ny - box.clientHeight / 2;
      };
      setupBlockChooser();
      part("zoom-in").addEventListener("click", () => zoomTo(app.scale * 1.25));
      part("zoom-out").addEventListener("click", () => zoomTo(app.scale / 1.25));
      part("zoom-reset").addEventListener("click", () => zoomTo(1));
      let drag: { x: number; y: number; left: number; top: number } | null = null;
      box.addEventListener("pointerdown", (e) => {
        if ((e.target as Element).closest("g.csdf-choosable, g.csdf-piece-more")) return;
        drag = { x: e.clientX, y: e.clientY, left: box.scrollLeft, top: box.scrollTop };
      });
      window.addEventListener("pointermove", (e) => {
        if (!drag) return;
        box.scrollLeft = drag.left - (e.clientX - drag.x);
        box.scrollTop = drag.top - (e.clientY - drag.y);
      });
      window.addEventListener("pointerup", () => { drag = null; });
      apply();
    }

    // focusOf is what the drawing centres on. In a block: the local edges of
    // the transition chosen, else where the last step moved pieces to, else
    // the local states holding instances, else the local start. Else: the
    // whole's piece, else the edges of the last step, else the state being
    // entered or the current one, unless that state is larger than the pane
    // (the mode of a promotion), then the start edge.
    function focusOf(v: View): Element[] {
      const last = sess.entries.length > 0 ? sess.entries[sess.entries.length - 1] : null;
      if (app.block) {
        const block = app.block;
        const inBlock = (m: { map: string }) => block.includes(m.map);
        const chosen = sess.choice ? (sess.choice.transition.moves || []).filter(inBlock) : [];
        if (chosen.length > 0) {
          const links = chosen.map(localLinkOf).filter((n): n is SVGGraphicsElement => !!n);
          if (links.length > 0) return links;
        }
        const moved = movedTo(last).filter((o) => inBlock(o));
        if (moved.length > 0) return moved.map((o): Element[] => o.pieces!.length > 0 ? o.pieces! : [o.node]).flat();
        const occupied = [...occupiedStates(v), ...emptyInits(v)].filter((o) => block.includes(o.map)).map((o) => o.node);
        if (occupied.length > 0) return occupied;
        return block.map(localInitOf).filter((n): n is SVGGraphicsElement => !!n);
      }
      const whole = part("diagram").querySelector("#csdf-overlay .csdf-piece-whole");
      if (whole) return [whole];
      if (last && last.kind === "step") {
        const links = [linkOf(ns.lineIn(last.drawn, config.path)), ...(last.moves || []).map(localLinkOf)].filter((n): n is SVGGraphicsElement => !!n);
        if (links.length > 0) return links;
      }
      const box = part("diagram");
      const id = v.mode === "values" ? v.pending!.group.state_id : v.state && v.state.state_id;
      const state = svgElement(highlights.states[id as string]);
      if (state) {
        const r = state.getBoundingClientRect();
        if (r.width <= box.clientWidth && r.height <= box.clientHeight) return [state];
      }
      return [svgElement(highlights.start)].filter((n): n is SVGGraphicsElement => !!n);
    }

    // movedTo are the local states the last step, entry last, moved
    // instances to: {map, node, pieces}, their boxes and the pieces on them.
    function movedTo(last: Entry | null): Placed[] {
      if (!last || last.kind !== "step") return [];
      return (last.moves || []).map((m) => ({
        map: m.map,
        node: svgElement(families[m.map] && families[m.map].states[m.dst]),
        pieces: [...part("diagram").querySelectorAll<SVGGElement>("#csdf-overlay .csdf-piece")].filter((p) => p.dataset.map === m.map && p.dataset.state === m.dst),
      })).filter((o): o is typeof o & Placed => !!o.node);
    }

    // localInitOf is the box of the local start state of the family of map,
    // where an instance is before it exists: the end of the local start edge.
    function localInitOf(map: string): SVGGraphicsElement | null {
      const start = svgElement(families[map] && families[map].start);
      return start ? svgElement(start.getAttribute("data-entity-2")) : null;
    }

    // emptyInits are the local start states of the families, where every
    // instance not created yet is: an instance can always be created.
    function emptyInits(v: View): Placed[] {
      if (!v.families && v.mode !== "command") return [];
      return Object.keys(families).map((m) => ({ map: m, node: localInitOf(m) })).filter((o): o is Placed => !!o.node);
    }

    // possible says whether tr can be taken as far as where the instances
    // are tells: every move of it leaves a local state holding an instance,
    // or creates one. Its guard and post are checked only when it is taken.
    function possible(v: View, tr: Transition): boolean {
      return (tr.moves || []).every((m) => {
        if (m.kind === "creation") return true;
        const fv = (v.families || []).find((f) => f.map === m.map);
        const ids = fv && fv.instances ? fv.instances[m.src] || [] : [];
        return ids.length > 0;
      });
    }

    // occupiedStates are the boxes of the local states that hold instances.
    function occupiedStates(v: View): Placed[] {
      const out: Placed[] = [];
      for (const fv of v.families || []) {
        const f = families[fv.map];
        if (!f) continue;
        for (const [state, ids] of Object.entries(fv.instances || {})) {
          const node = ids.length > 0 ? svgElement(f.states[state]) : null;
          if (node) out.push({ map: fv.map, node });
        }
      }
      return out;
    }

    // centreOn scrolls the pane so that the box around nodes is in its
    // middle, as far as the edges of the drawing allow.
    function centreOn(nodes: Element[]): void {
      const box = part("diagram");
      if (nodes.length === 0) { box.scrollLeft = 0; box.scrollTop = 0; return; }
      const rects = nodes.map((n) => n.getBoundingClientRect());
      const left = Math.min(...rects.map((r) => r.left));
      const right = Math.max(...rects.map((r) => r.right));
      const top = Math.min(...rects.map((r) => r.top));
      const bottom = Math.max(...rects.map((r) => r.bottom));
      const pane = box.getBoundingClientRect();
      const margin = 40;
      // A box wider (taller) than the pane shows its left (top) edge, where
      // its title is, rather than its empty middle.
      const x = right - left > box.clientWidth - 2 * margin ? left - margin : (left + right) / 2 - box.clientWidth / 2;
      const y = bottom - top > box.clientHeight - 2 * margin ? top - margin : (top + bottom) / 2 - box.clientHeight / 2;
      box.scrollLeft += x - pane.left;
      box.scrollTop += y - pane.top;
    }

    // centreOnStep centres the drawing once per step, not on every redraw.
    // On a promotion it first shows the blocks of the families the last
    // step moved, or, before any, of the first family that can move.
    function centreOnStep(): void {
      const v = sess.view;
      if (!v) return;
      const key = sess.entries.length + ":" + v.mode;
      if (app.centredAt === key) return;
      app.centredAt = key;
      showCurrent();
    }

    // showCurrent brings the current piece into the middle of the pane: on
    // a promotion the local edges of the transition chosen, else the pieces
    // the last step moved, each in its block; else the whole's piece, in the
    // whole drawing.
    function showCurrent(): void {
      const v = sess.view;
      if (!v) return;
      const last = sess.entries.length > 0 ? sess.entries[sess.entries.length - 1] : null;
      const chosen = sess.choice ? (sess.choice.transition.moves || []).map((m) => m.map) : [];
      const moved = movedTo(last).map((o) => o.map);
      showBlocks([...new Set([...chosen, ...moved])].filter((m) => families[m]));
    }

    // ---- Showing one block at a time ----

    // viewBoxOf is the part of the drawing to show: the block shown, else
    // all of it, widened to take in the pieces on it, which may stick out
    // past the edges of the boxes they sit on.
    function viewBoxOf(): number[] {
      const [x, y, w, h] = shownArea();
      let x0 = x, y0 = y, x1 = x + w, y1 = y + h;
      for (const piece of part("diagram").querySelectorAll<SVGGElement>("#csdf-overlay .csdf-piece")) {
        const b = piece.getBBox();
        if (b.x > x1 || b.x + b.width < x0 || b.y > y1 || b.y + b.height < y0) continue;
        x0 = Math.min(x0, b.x - PIECE_MARGIN); y0 = Math.min(y0, b.y - PIECE_MARGIN);
        x1 = Math.max(x1, b.x + b.width + PIECE_MARGIN); y1 = Math.max(y1, b.y + b.height + PIECE_MARGIN);
      }
      return [x0, y0, x1 - x0, y1 - y0];
    }

    // The room left around a piece at an edge of the view.
    const PIECE_MARGIN = 4;

    // shownArea is the part of the drawing the block shown takes, else all
    // of it.
    function shownArea(): number[] {
      const d = app.drawing!;
      if (!app.block) return d.viewBox.split(/[\s,]+/).map(Number);
      let x0 = Infinity, y0 = Infinity, x1 = -Infinity, y1 = -Infinity;
      for (const map of app.block) {
        const f = families[map];
        const ids = [...Object.values(f.states || {}), ...Object.values(f.edges || {}), f.start, f.block].filter(Boolean);
        for (const id of ids) {
          const node = svgElement(id);
          if (!node || !node.getBBox) continue;
          const b = node.getBBox();
          x0 = Math.min(x0, b.x); y0 = Math.min(y0, b.y);
          x1 = Math.max(x1, b.x + b.width); y1 = Math.max(y1, b.y + b.height);
        }
      }
      if (!isFinite(x0)) return d.viewBox.split(/[\s,]+/).map(Number);
      const pad = 60;
      return [x0 - pad, y0 - pad, x1 - x0 + 2 * pad, y1 - y0 + 2 * pad];
    }

    function viewWidth(): number { return viewBoxOf()[2]; }

    function applyDrawing(): void {
      part("zoom-reset").textContent = Math.round(app.scale * 100) + "%";
      const d = app.drawing;
      if (!d) return;
      const [x, y, w, h] = viewBoxOf();
      d.svg.setAttribute("viewBox", `${x} ${y} ${w} ${h}`);
      d.svg.style.width = w * app.scale + "px";
      d.svg.style.height = h * app.scale + "px";
      // Room around the drawing of half the pane lets any part of it be
      // scrolled to the middle of the pane.
      const box = part("diagram");
      d.svg.style.margin = `${Math.round(box.clientHeight / 2)}px ${Math.round(box.clientWidth / 2)}px`;
    }

    // slackOf is the room left of and above the drawing, [x, y].
    function slackOf(): [number, number] {
      const d = app.drawing;
      if (!d) return [0, 0];
      const style = d.svg.style;
      return [parseFloat(style.marginLeft) || 0, parseFloat(style.marginTop) || 0];
    }

    // showBlocks shows only the blocks of maps (all of the drawing for
    // none) and centres on what is to be seen there.
    function showBlocks(maps: string[] | null | undefined): void {
      const known = (maps || []).filter((m) => families[m]);
      app.block = known.length > 0 ? known : null;
      const select = part("view-block") as HTMLSelectElement | null;
      if (select) select.value = app.block ? app.block[0] : "";
      applyDrawing();
      const v = sess.view;
      if (v) centreOn(focusOf(v));
    }

    function setupBlockChooser(): void {
      const select = part("view-block") as HTMLSelectElement | null;
      const maps = Object.keys(families).sort();
      if (!select || maps.length === 0) return;
      select.hidden = false;
      const fill = () => {
        const value = select.value;
        select.replaceChildren(el("option", { value: "", text: t("diagram.whole") }),
          ...maps.map((m) => el("option", { value: m, text: m })));
        select.value = value;
      };
      fill();
      app.refillBlockChooser = fill;
      select.addEventListener("change", () => showBlocks(select.value ? [select.value] : []));
    }

    // focusOn shows targets in the middle of the pane: in the blocks of
    // the families of the local ones, else in the whole drawing.
    function focusOn(targets: Targets): void {
      const maps = [...targets.localStates, ...targets.localEdges].map((x) => x.map);
      showBlocks([...new Set(maps)]);
      const nodes = elementsOf(targets);
      if (nodes.length > 0) centreOn(nodes);
    }

    return { elementsOf, focusOn, renderLegend, svgElement, linkOf, localLinkOf, linksOf, refused, markHovered, pieceColour, drawPiece, renderPieces, renderDiagram, onDiagramClick, setupDiagram, focusOf, movedTo, localInitOf, emptyInits, possible, occupiedStates, centreOn, centreOnStep, showCurrent, viewBoxOf, shownArea, viewWidth, applyDrawing, slackOf, showBlocks, setupBlockChooser };
  }

  ns.createDrawing = createDrawing;
})(globalThis.CSDFREPL = globalThis.CSDFREPL || ({} as CsdfRepl));
