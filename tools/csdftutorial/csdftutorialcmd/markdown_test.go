package csdftutorialcmd

import (
	"strings"
	"testing"
)

func TestRenderMarkdownWritesHTMLWithTheTablesOfGitHub(t *testing.T) {
	// Execute
	got, err := renderMarkdown("# 状態\n\n| 状態 | 意味 |\n|---|---|\n| idle | 待機 |\n")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "<h1>状態</h1>") || !strings.Contains(got, "<td>idle</td>") {
		t.Errorf("html = %s", got)
	}
}

func TestRenderMarkdownLeavesOutTheHTMLItHolds(t *testing.T) {
	// Execute
	got, err := renderMarkdown("<script>alert(1)</script>\n\ntext\n")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got, "<script>") {
		t.Errorf("html = %s, want the script left out", got)
	}
}

func TestRenderMarkdownOfNothingIsNothing(t *testing.T) {
	// Execute
	got, err := renderMarkdown("")

	// Assert
	if err != nil || got != "" {
		t.Errorf("html = %q, err = %v", got, err)
	}
}

func TestRenderMarkdownWritesAFootnoteAtTheEnd(t *testing.T) {
	// Execute
	got, err := renderMarkdown("安定失敗モデル[^m]です。\n\n[^m]: CSP の意味論の一つです。\n")

	// Assert
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `class="footnotes"`) || !strings.Contains(got, "CSP の意味論の一つです。") || strings.Contains(got, "[^m]") {
		t.Errorf("html = %s", got)
	}
}
