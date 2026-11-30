package csdftutorialcmd

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

// markdown is the Markdown of the texts: CommonMark with GitHub's tables,
// strikethrough, task lists, links written bare and footnotes. HTML written
// in a text is left out, so a text shows only what Markdown writes.
var markdown = goldmark.New(goldmark.WithExtensions(extension.GFM, extension.Footnote))

// renderMarkdown is the HTML of the Markdown src.
func renderMarkdown(src string) (string, error) {
	var buf bytes.Buffer
	if err := markdown.Convert([]byte(src), &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}
