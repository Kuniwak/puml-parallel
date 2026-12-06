package creole

import (
	"math/rand"
	"strings"
	"testing"
)

func TestPlainReadsTheTextPlantUMLDraws(t *testing.T) {
	tests := map[string]struct {
		in    string
		where Where
		want  string
	}{
		"text with no markup reads as written":                    {in: "a < b & c > d |~| x ** 2", where: Label, want: "a < b & c > d |~| x ** 2"},
		"~ before a character PlantUML escapes is that character": {in: `~[[a~]] ~__b~__ ~** ~"`, where: Label, want: `[[a]] __b__ ** "`},
		"~ before any other character is a ~":                     {in: "~~ ~a ~", where: Label, want: "~~ ~a ~"},
		"a decimal character reference is its character":          {in: "&#126;-1 &#34;&#34; &#x7E; &lt;", where: Label, want: `~-1 "" &#x7E; &lt;`},
		"a marker not closed on its line is text":                 {in: `x // 2 "" __init`, where: Label, want: `x // 2 "" __init`},
		"a backslash pair in a label is kept for its reader":      {in: `a\\nb \; \t`, where: Label, want: `a\\nb \; \t`},
		`\n in a line of a note is text`:                          {in: `a\nb\lc`, where: NoteLine, want: `a\nb\lc`},
		"a bullet past the start of a line is text":               {in: "a * b # c = d | e", where: Label, want: "a * b # c = d | e"},
		"a visibility starts only the label of an edge":           {in: "~x -y +z", where: Label, want: "~x -y +z"},
		"a | not closed starts no table":                          {in: "|x y", where: NoteLine, want: "|x y"},
		"a tag PlantUML does not know is text":                    {in: "<code>x</code> <em> <x>y <$> <&>", where: Label, want: "<code>x</code> <em> <x>y <$> <&>"},
		"a line's markup is text past its start":                  {in: "* x", where: InLabel, want: "* x"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Exercise
			got, err := Plain(tt.in, tt.where)

			// Verify
			if err != nil {
				t.Fatalf("Plain(%q): %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("Plain(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestPlainRefusesMarkup(t *testing.T) {
	tests := map[string]struct {
		in    string
		where Where
		want  string
	}{
		"bold":                         {in: "x ** 2 + y ** 3", where: Label, want: `"**"`},
		"italic":                       {in: "a // b // c", where: Label, want: `"//"`},
		"monospace":                    {in: `s = "" or t = ""`, where: Label, want: `"\"\""`},
		"underline":                    {in: "__init__", where: Label, want: `"__"`},
		"strike":                       {in: "a -- b -- c", where: Label, want: `"--"`},
		"wavy underline":               {in: "~~a~~", where: Label, want: `"~~"`},
		"a link":                       {in: "P [[a <- b]]", where: Label, want: `"[[a <- b]]"`},
		"a tag":                        {in: "<b>x</b>", where: Label, want: `"<b>"`},
		"a tag in upper case":          {in: "<B>x", where: Label, want: `"<B>"`},
		"a tag with a value":           {in: "<color:red>x", where: Label, want: `"<color:red>"`},
		"a closing tag":                {in: "x</size>", where: Label, want: `"</size>"`},
		"a code point":                 {in: "<U+0041>", where: Label, want: `"<U+0041>"`},
		"an icon":                      {in: "<&star>", where: Label, want: `"<&star>"`},
		"a sprite":                     {in: "<$foo>", where: Label, want: `"<$foo>"`},
		"a stereotype":                 {in: "<<x>>", where: Label, want: `"<<x>>"`},
		`a break \n in a label`:        {in: `a\nb`, where: Label, want: `"\\n"`},
		`a break \l in a clause`:       {in: `\lst -> x`, where: InLabel, want: `"\\l"`},
		"a bullet at the start":        {in: "*x", where: Label, want: `"*"`},
		"a numbered item at the start": {in: "#x", where: NoteLine, want: `"#"`},
		"a heading at the start":       {in: "=x", where: Label, want: `"="`},
		"a visibility at the start of the label of an edge": {in: "-1", where: EdgeLabel, want: `"-"`},
		"a table at the start":                              {in: "|x|y|", where: Label, want: `"|x|y|"`},
		"a separator at the start":                          {in: "----", where: NoteLine, want: `"----"`},
		"a titled separator":                                {in: ".. x ..", where: NoteLine, want: `".. x .."`},
		"a coloured table at the start":                     {in: "<#red>|x|", where: Label, want: `"<#"`},
		`\~, which is a ~`:                                  {in: `a\~b`, where: NoteLine, want: `"\\~"`},
		`\ at the end, which continues the line`:            {in: `a\`, where: InLabel, want: `"\\"`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Exercise
			_, err := Plain(tt.in, tt.where)

			// Verify
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Plain(%q) error = %v, want one naming %s", tt.in, err, tt.want)
			}
		})
	}
}

func TestEscapeWritesWhatPlainReadsAsTheText(t *testing.T) {
	tests := map[string]struct {
		in    string
		where Where
		want  string
	}{
		"text with no markup is written as it is":            {in: "a < b |~| x ** 2", where: Label, want: "a < b |~| x ** 2"},
		"the marks that would be markup":                     {in: `P [[a <- b]] __x__ "" "" <<x>>`, where: Label, want: `P ~[[a <- b]] ~__x__ &#34;" "" &#60;<x>>`},
		"the first character, which ~ does not escape there": {in: "~_x", where: EdgeLabel, want: "&#126;_x"},
		"a backslash before ~ and at the end":                {in: `\~ \\~ \`, where: Label, want: `&#92;~ &#92;&#92;~ &#92;`},
		"an escape and a reference written":                  {in: "~_ &#1;", where: Label, want: "&#126;_ &#38;#1;"},
		"a break in a label":                                 {in: `a\nb \\n`, where: Label, want: `a&#92;nb \\n`},
		"a bullet at the start of a line":                    {in: "* x", where: NoteLine, want: "&#42; x"},
		"a heading and a table":                              {in: "= x", where: Label, want: "&#61; x"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Exercise
			got := Escape(tt.in, tt.where)

			// Verify
			if got != tt.want {
				t.Errorf("Escape(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// TestPlainOfEscapeIsTheText reads back what Escape writes of random texts
// made of the characters of markup.
func TestPlainOfEscapeIsTheText(t *testing.T) {
	alphabet := []string{"~", `\`, "*", "/", `"`, "_", "-", "~", "<", ">", "[", "]", "&", "#", ";", "1", "a", "b", " ", `\`, "n", "l", "=", "|", ".", "$", "U", "+", ":", "{"}
	r := rand.New(rand.NewSource(1))
	for _, where := range []Where{Label, EdgeLabel, InLabel, NoteLine, InNoteLine} {
		for range 50000 {
			var b strings.Builder
			for range r.Intn(14) {
				b.WriteString(alphabet[r.Intn(len(alphabet))])
			}
			s := b.String()
			escaped := Escape(s, where)
			got, err := Plain(escaped, where)
			if err != nil || got != s {
				t.Fatalf("Plain(Escape(%q, %+v) = %q) = %q, %v", s, where, escaped, got, err)
			}
		}
	}
}
