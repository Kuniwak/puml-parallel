// Package svg writes a laid-out drawing (layout.Doc) as SVG, by render.ts.
//
// render.ts is the one renderer: a web page runs it, and a tool runs it by
// the JavaScript runtime -js-cmd names (RenderBy), so that a drawing is the
// same SVG wherever it is drawn. It writes each group and shape as it is.
//
// An entity and a link carry what PlantUML marks its own with
// (data-qualified-name, data-entity-1, data-entity-2 and data-source-line,
// 0-based), so a page that reads PlantUML's SVG reads this too.
package svg
