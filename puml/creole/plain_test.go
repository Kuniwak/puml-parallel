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
		"text with no markup reads as written":                    {in: "a < b & c > d |~| x ** 2", where: StateName, want: "a < b & c > d |~| x ** 2"},
		"~ before a character PlantUML escapes is that character": {in: `~[[a~]] ~__b~__ ~** ~"`, where: InLabel, want: `[[a]] __b__ ** "`},
		"~ before any other character is a ~":                     {in: "~~ ~a ~", where: StateName, want: "~~ ~a ~"},
		"a decimal character reference is its character":          {in: "&#126;-1 &#34;&#34; &#x7E; &lt;", where: StateName, want: `~-1 "" &#x7E; &lt;`},
		"a marker not closed on its line is text":                 {in: `x // 2 "" __init`, where: InLabel, want: `x // 2 "" __init`},
		"a backslash pair in a label is kept for its reader":      {in: `a\\nb \; \t`, where: InLabel, want: `a\\nb \; \t`},
		`\n in a line of a note is text`:                          {in: `a\nb\lc`, where: NoteLine, want: `a\nb\lc`},
		"a bullet past the start of a line is text":               {in: "a * b # c = d | e", where: StateName, want: "a * b # c = d | e"},
		"a visibility starts only the label of an edge":           {in: "~x -y +z", where: StateName, want: "~x -y +z"},
		"a | not closed starts no table":                          {in: "|x y", where: NoteLine, want: "|x y"},
		"a tag PlantUML does not know is text":                    {in: "<code>x</code> <em> <x>y <$> <&>", where: StateName, want: "<code>x</code> <em> <x>y <$> <&>"},
		`\\ in the name of a state is a backslash`:                {in: `a\\nb \\\\`, where: StateName, want: `a\nb \\`},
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
		"bold":                         {in: "x ** 2 + y ** 3", where: StateName, want: `"**"`},
		"italic":                       {in: "a // b // c", where: StateName, want: `"//"`},
		"monospace":                    {in: `s = "" or t = ""`, where: InLabel, want: `"\"\""`},
		"underline":                    {in: "__init__", where: StateName, want: `"__"`},
		"strike":                       {in: "a -- b -- c", where: StateName, want: `"--"`},
		"wavy underline":               {in: "~~a~~", where: StateName, want: `"~~"`},
		"a link":                       {in: "P [[a <- b]]", where: StateName, want: `"[[a <- b]]"`},
		"a tag":                        {in: "<b>x</b>", where: StateName, want: `"<b>"`},
		"a tag in upper case":          {in: "<B>x", where: StateName, want: `"<B>"`},
		"a tag with a value":           {in: "<color:red>x", where: StateName, want: `"<color:red>"`},
		"a closing tag":                {in: "x</size>", where: StateName, want: `"</size>"`},
		"a code point":                 {in: "<U+0041>", where: StateName, want: `"<U+0041>"`},
		"an icon":                      {in: "<&star>", where: StateName, want: `"<&star>"`},
		"a sprite":                     {in: "<$foo>", where: StateName, want: `"<$foo>"`},
		"a stereotype":                 {in: "<<x>>", where: StateName, want: `"<<x>>"`},
		`a break \n in a label`:        {in: `a\nb`, where: StateName, want: `"\\n"`},
		`a break \l in a clause`:       {in: `\lst -> x`, where: InLabel, want: `"\\l"`},
		"a bullet at the start":        {in: "*x", where: StateName, want: `"*"`},
		"a numbered item at the start": {in: "#x", where: NoteLine, want: `"#"`},
		"a heading at the start":       {in: "=x", where: StateName, want: `"="`},
		"a visibility at the start of the label of an edge": {in: "-1", where: EdgeLabel, want: `"-"`},
		"a table at the start":                              {in: "|x|y|", where: StateName, want: `"|x|y|"`},
		"a separator at the start":                          {in: "----", where: NoteLine, want: `"----"`},
		"a titled separator":                                {in: ".. x ..", where: NoteLine, want: `".. x .."`},
		"a coloured table at the start":                     {in: "<#red>|x|", where: StateName, want: `"<#"`},
		`" in the name of a state`:                          {in: `say \"hi`, where: StateName, want: `"\""`},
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
		"text with no markup is written as it is":                    {in: "a < b |~| x ** 2", where: StateName, want: "a < b |~| x ** 2"},
		"the marks that would be markup":                             {in: `P [[a <- b]] __x__ "" "" <<x>>`, where: InLabel, want: `P ~[[a <- b]] ~__x__ &#34;" "" &#60;<x>>`},
		"the first character, which ~ does not escape there":         {in: "~_x", where: EdgeLabel, want: "&#126;_x"},
		"a backslash before ~ and at the end":                        {in: `\~ \\~ \`, where: InLabel, want: `&#92;~ &#92;&#92;~ &#92;`},
		"an escape and a reference written":                          {in: "~_ &#1;", where: StateName, want: "&#126;_ &#38;#1;"},
		"a break in a label":                                         {in: `a\nb \\n`, where: InLabel, want: `a&#92;nb \\n`},
		"a bullet at the start of a line":                            {in: "* x", where: NoteLine, want: "&#42; x"},
		`the name of a state, its " and \ written as between quotes`: {in: `say "hi" \ \n \~ x\`, where: StateName, want: `say &#34;hi&#34; \\ \\n &#92;~ x&#92;`},
		"a heading and a table":                                      {in: "= x", where: StateName, want: "&#61; x"},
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

func TestReferenceLenIsTheLengthOfADecimalReference(t *testing.T) {
	for in, want := range map[string]int{"&#59; x": 5, "&#x3B;": 0, "&#;": 0, "&#99999999;": 0, "a&#59;": 0} {
		if got := ReferenceLen(in); got != want {
			t.Errorf("ReferenceLen(%q) = %d, want %d", in, got, want)
		}
	}
}

// TestPlainOfEscapeIsTheText reads back what Escape writes of random texts
// made of the characters of markup.
func TestPlainOfEscapeIsTheText(t *testing.T) {
	alphabet := []string{"~", `\`, "*", "/", `"`, "_", "-", "~", "<", ">", "[", "]", "&", "#", ";", "1", "a", "b", " ", `\`, "n", "l", "=", "|", ".", "$", "U", "+", ":", "{"}
	r := rand.New(rand.NewSource(1))
	for _, where := range []Where{StateName, EdgeLabel, InLabel, NoteLine, InNoteLine} {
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
