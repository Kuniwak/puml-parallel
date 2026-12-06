package creole

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParse(t *testing.T) {
	tests := map[string]struct {
		in   string
		want []Line
	}{
		"plain text is one centred line of one span": {
			in:   "insert",
			want: []Line{{Align: Center, Spans: []Span{{Text: "insert"}}}},
		},
		"~~ draws a wavy underline, as PlantUML does": {
			in: "a ~~b~~ c",
			want: []Line{{Align: Center, Spans: []Span{
				{Text: "a "},
				{Text: "b", Style: Style{Wave: true}},
				{Text: " c"},
			}}},
		},
		"a wiki marker closed with nothing between is text, as PlantUML draws it": {
			in:   `****z ""`,
			want: []Line{{Align: Center, Spans: []Span{{Text: `****z ""`}}}},
		},
		`\~ is a ~, and ~" a "`: {
			in:   `a\~b ~"`,
			want: []Line{{Align: Center, Spans: []Span{{Text: `a~b "`}}}},
		},
		"an empty text has no line": {
			in:   "",
			want: nil,
		},
		`\n breaks a centred line, \l a left one and \r a right one`: {
			in: `a\nb\lc\rd`,
			want: []Line{
				{Align: Center, Spans: []Span{{Text: "a"}}},
				{Align: Left, Spans: []Span{{Text: "b"}}},
				{Align: Right, Spans: []Span{{Text: "c"}}},
				{Align: Center, Spans: []Span{{Text: "d"}}},
			},
		},
		"a break that ends the text leaves no empty line after it": {
			in:   `a\l`,
			want: []Line{{Align: Left, Spans: []Span{{Text: "a"}}}},
		},
		"an empty line between two breaks is kept": {
			in: `a\l\lb\l`,
			want: []Line{
				{Align: Left, Spans: []Span{{Text: "a"}}},
				{Align: Left},
				{Align: Left, Spans: []Span{{Text: "b"}}},
			},
		},
		"tags nest and close": {
			in: `<color:#888>head:</color> <b>ch!<color:#0b57d0>x</color></b>`,
			want: []Line{{Align: Center, Spans: []Span{
				{Text: "head:", Style: Style{Color: "#888"}},
				{Text: " "},
				{Text: "ch!", Style: Style{Bold: true}},
				{Text: "x", Style: Style{Bold: true, Color: "#0b57d0"}},
			}}},
		},
		"size, italic, underline, strike and back tags": {
			in: `<size:9>a</size><i>b</i><u>c</u><s>d</s><back:yellow>e</back>`,
			want: []Line{{Align: Center, Spans: []Span{
				{Text: "a", Style: Style{Size: 9}},
				{Text: "b", Style: Style{Italic: true}},
				{Text: "c", Style: Style{Underline: true}},
				{Text: "d", Style: Style{Strike: true}},
				{Text: "e", Style: Style{Back: "yellow"}},
			}}},
		},
		"wiki markers toggle a style when they are closed on the line": {
			in: `**b** //i// ""m"" __u__ --s--`,
			want: []Line{{Align: Center, Spans: []Span{
				{Text: "b", Style: Style{Bold: true}},
				{Text: " "},
				{Text: "i", Style: Style{Italic: true}},
				{Text: " "},
				{Text: "m", Style: Style{Mono: true}},
				{Text: " "},
				{Text: "u", Style: Style{Underline: true}},
				{Text: " "},
				{Text: "s", Style: Style{Strike: true}},
			}}},
		},
		"a marker not closed on its line is text": {
			in:   `a -- b`,
			want: []Line{{Align: Center, Spans: []Span{{Text: "a -- b"}}}},
		},
		"a tilde makes the next character text, of those PlantUML escapes": {
			in:   `~<b>~**x~[~]~_~#~-~.~/`,
			want: []Line{{Align: Center, Spans: []Span{{Text: "<b>**x[]_#-./"}}}},
		},
		"a tilde before any other character is text, as PlantUML draws it": {
			in:   `P |~| Q ~~ ~a ~`,
			want: []Line{{Align: Center, Spans: []Span{{Text: "P |~| Q ~~ ~a ~"}}}},
		},
		"a decimal character reference is its character, as csdfdecorate writes a ~": {
			in:   `a&#126;b`,
			want: []Line{{Align: Center, Spans: []Span{{Text: "a~b"}}}},
		},
		"any other reference is text, as PlantUML draws it": {
			in:   `&#x7E; &lt; &#; &#12a; &#9999999999;`,
			want: []Line{{Align: Center, Spans: []Span{{Text: "&#x7E; &lt; &#; &#12a; &#9999999999;"}}}},
		},
		"a link is drawn as its label, or as its target with none, in blue and underlined, as PlantUML draws it": {
			in: `A [[a <- c]] z [[a]] [[a{tip}]] [[ a <- b ]] [[a **b** c]]`,
			want: []Line{{Align: Center, Spans: []Span{
				{Text: "A "},
				{Text: "<- c", Style: Style{Color: "#00F", Underline: true}},
				{Text: " z "},
				{Text: "a", Style: Style{Color: "#00F", Underline: true}},
				{Text: " "},
				{Text: "a", Style: Style{Color: "#00F", Underline: true}},
				{Text: " "},
				{Text: "<- b", Style: Style{Color: "#00F", Underline: true}},
				{Text: " "},
				{Text: "**b** c", Style: Style{Color: "#00F", Underline: true}},
			}}},
		},
		"a link is read from the last [ of a run, and ends at the first ]]": {
			in: `[[[a b]]]]`,
			want: []Line{{Align: Center, Spans: []Span{
				{Text: "["},
				{Text: "b", Style: Style{Color: "#00F", Underline: true}},
				{Text: "]]"},
			}}},
		},
		"what PlantUML reads as no link is text": {
			in:   `[[]] [[a  b  ]] [[a b`,
			want: []Line{{Align: Center, Spans: []Span{{Text: "[[]] [[a  b  ]] [[a b"}}}},
		},
		"an escaped bracket opens no link": {
			in:   `~[[a <- c]]`,
			want: []Line{{Align: Center, Spans: []Span{{Text: "[[a <- c]]"}}}},
		},
		"a less-than that opens no known tag is text": {
			in:   `$n < $r <foo> <color:>`,
			want: []Line{{Align: Center, Spans: []Span{{Text: "$n < $r <foo> <color:>"}}}},
		},
		"a closing tag with nothing open is text": {
			in:   `a</b>`,
			want: []Line{{Align: Center, Spans: []Span{{Text: "a</b>"}}}},
		},
		"a tag open at a line break goes on on the next line": {
			in: `<b>a\lb</b>`,
			want: []Line{
				{Align: Left, Spans: []Span{{Text: "a", Style: Style{Bold: true}}}},
				{Align: Center, Spans: []Span{{Text: "b", Style: Style{Bold: true}}}},
			},
		},
		"a colour is a name or a hexadecimal code, else the tag is text": {
			in:   `<color:Red>a</color><color:#a"b>c`,
			want: []Line{{Align: Center, Spans: []Span{{Text: "a", Style: Style{Color: "Red"}}, {Text: `<color:#a"b>c`}}}},
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got := Parse(tt.in)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Parse(%q) mismatch (-want +got):\n%s", tt.in, diff)
			}
		})
	}
}
