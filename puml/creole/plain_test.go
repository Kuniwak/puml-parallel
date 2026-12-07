package creole

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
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
		`\\ in a label is a backslash`:                            {in: `a\\nb \; \\;`, where: InLabel, want: `a\nb \; \;`},
		`\\ in a line of a note is two`:                           {in: `a\\b`, where: NoteLine, want: `a\\b`},
		`\t is a tab`:                                             {in: `a\tb`, where: NoteLine, want: "a\tb"},
		`\~ is a ~, before ~ escapes`:                             {in: `\~_ \~a`, where: InNoteLine, want: `_ ~a`},
		`\\ is read before \t in a label`:                         {in: `a\\tb \\~_`, where: InLabel, want: "a\tb _"},
		`\\ is not read before \t in a note`:                      {in: `a\\tb`, where: InNoteLine, want: "a\\\tb"},
		`\n in a line of a note is text`:                          {in: `a\nb\lc`, where: NoteLine, want: `a\nb\lc`},
		"a bullet past the start of a line is text":               {in: "a * b # c = d | e", where: StateName, want: "a * b # c = d | e"},
		"a visibility starts only the label of an edge":           {in: "~x -y +z", where: StateName, want: "~x -y +z"},
		"a | not closed starts no table":                          {in: "|x y", where: NoteLine, want: "|x y"},
		"a tag PlantUML does not know is text":                    {in: "<code>x</code> <em> <x>y <$> <&>", where: StateName, want: "<code>x</code> <em> <x>y <$> <&>"},
		`\\ in the name of a state is a backslash`:                {in: `a\\nb \\\\`, where: StateName, want: `a\nb \\`},
		"a line's markup is text past its start":                  {in: "* x", where: InLabel, want: "* x"},
		// Whether a backslash at the end of a line continues it is the
		// line's, not the text's.
		"a backslash at the end": {in: `a\ \\`, where: InLabel, want: `a\ \`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got, err := Plain(tt.in, tt.where)

			// Assert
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
		"an item of a tree at the start":                    {in: "|_$x", where: EdgeLabel, want: `"|_"`},
		"a heading after spaces at the start":               {in: " =x", where: NoteLine, want: `"="`},
		// PlantUML draws \~ in a line of a state as ~, which then escapes
		// nothing, unlike in a label.
		`\~ in a line of a state`:       {in: `a\~_`, where: InStateLine, want: `"\\~"`},
		"a titled separator":            {in: ".. x ..", where: NoteLine, want: `".. x .."`},
		"a coloured table at the start": {in: "<#red>|x|", where: StateName, want: `"<#"`},
		`" in the name of a state`:      {in: `say \"hi`, where: StateName, want: `"\""`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			_, err := Plain(tt.in, tt.where)

			// Assert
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
		"text with no markup is written as it is":            {in: "a < b |~| x ** 2", where: StateName, want: "a < b |~| x ** 2"},
		"the marks that would be markup":                     {in: `P [[a <- b]] __x__ "" "" <<x>>`, where: InLabel, want: `P ~[[a <- b]] ~__x__ &#34;" "" &#60;<x>>`},
		"the first character, which ~ does not escape there": {in: "~_x", where: EdgeLabel, want: "&#126;_x"},
		"a backslash before ~ and at the end":                {in: `\~ \\~ \`, where: InLabel, want: `&#92;~ \&#92;~ &#92;`},
		"a backslash before a backslash, t or a break":       {in: `\\ \t \n \x`, where: InLabel, want: `&#92;\ &#92;t &#92;n \x`},
		"a backslash before t in a note":                     {in: `\\ \t \n`, where: NoteLine, want: `\\ &#92;t \n`},
		"an escape and a reference written":                  {in: "~_ &#1;", where: StateName, want: "&#126;_ &#38;#1;"},
		"a break in a label":                                 {in: `a\nb \\n`, where: InLabel, want: `a&#92;nb \&#92;n`},
		"a bullet at the start of a line":                    {in: "* x", where: NoteLine, want: "&#42; x"},
		`the name of a state, its " written as a reference`:  {in: `say "hi" \ \n \~ x\`, where: StateName, want: `say &#34;hi&#34; \ &#92;n &#92;~ x&#92;`},
		"a heading and a table":                              {in: "= x", where: StateName, want: "&#61; x"},
		"a heading after spaces":                             {in: " = x", where: NoteLine, want: " &#61; x"},
		"a backslash before ~ in a line of a state":          {in: `\~_`, where: StateLine, want: `\&#126;_`},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := Escape(tt.in, tt.where)

			// Assert
			if got != tt.want {
				t.Errorf("Escape(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestTrailingBackslashesCountsTheBackslashesDrawnAtTheEnd(t *testing.T) {
	tests := map[string]struct {
		in    string
		where Where
		want  int
	}{
		"none":                  {in: `a\b`, where: InLabel, want: 0},
		"one":                   {in: `a\`, where: InLabel, want: 1},
		`\\ in a label is one`:  {in: `a\\`, where: InLabel, want: 1},
		`\\\ in a label is two`: {in: `a\\\`, where: InLabel, want: 2},
		`\\ in a note is two`:   {in: `a\\`, where: InNoteLine, want: 2},
		"a reference":           {in: `a&#92;\`, where: InLabel, want: 2},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := TrailingBackslashes(tt.in, tt.where)

			// Assert
			if got != tt.want {
				t.Errorf("TrailingBackslashes(%q) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestReferenceLenIsTheLengthOfADecimalReference(t *testing.T) {
	for in, want := range map[string]int{"&#59; x": 5, "&#x3B;": 0, "&#;": 0, "&#99999999;": 0, "a&#59;": 0} {
		// Execute
		got := ReferenceLen(in)

		// Assert
		if got != want {
			t.Errorf("ReferenceLen(%q) = %d, want %d", in, got, want)
		}
	}
}

// TestPlainOfEscapeIsTheText reads back what Escape writes of random texts
// made of the characters of markup.
func TestPlainOfEscapeIsTheText(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	places := []struct {
		name  string
		where Where
	}{{"StateName", StateName}, {"EdgeLabel", EdgeLabel}, {"InLabel", InLabel}, {"NoteLine", NoteLine}, {"InNoteLine", InNoteLine}, {"StateLine", StateLine}, {"InStateLine", InStateLine}}
	for _, place := range places {
		// The texts are drawn here, in order, so that each place gets the
		// same texts however its subtest is scheduled.
		texts := drawTexts(r, 50000)
		t.Run(place.name, func(t *testing.T) {
			t.Parallel()
			for _, s := range texts {
				// Execute
				escaped := Escape(s, place.where)
				got, err := Plain(escaped, place.where)

				// Assert
				if err != nil || got != s {
					t.Fatalf("Plain(Escape(%q, %+v) = %q) = %q, %v", s, place.where, escaped, got, err)
				}
			}
		})
	}
}

// drawTexts are n texts of up to 13 characters drawn by r from the
// characters escaping treats specially, and some it does not.
func drawTexts(r *rand.Rand, n int) []string {
	alphabet := []string{"~", `\`, "t", "*", "/", `"`, "_", "-", "~", "<", ">", "[", "]", "&", "#", ";", "1", "a", "b", " ", `\`, "n", "l", "=", "|", ".", "$", "U", "+", ":", "{"}
	texts := make([]string, n)
	for i := range texts {
		var b strings.Builder
		for range r.Intn(14) {
			b.WriteString(alphabet[r.Intn(len(alphabet))])
		}
		texts[i] = b.String()
	}
	return texts
}

func TestATagWriterShouldWriteTextThatParseReadsInItsStyle(t *testing.T) {
	tests := map[string]struct {
		written string
		want    Style
	}{
		"Colour": {written: Colour("#888", "Guard:"), want: Style{Color: "#888"}},
		"Size":   {written: Size(9, "Guard:"), want: Style{Size: 9}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// Execute
			got := Parse(tt.written)

			// Assert
			want := []Line{{Align: Center, Spans: []Span{{Text: "Guard:", Style: tt.want}}}}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("Parse(%q) mismatch (-want +got):\n%s", tt.written, diff)
			}
		})
	}
}
