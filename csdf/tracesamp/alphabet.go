package tracesamp

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Kuniwak/puml-parallel/v14/csdf/tracechk"
)

// ParseAlphabet is the alphabet of the elements of list, separated by
// semicolons, then of the TSV tsv (nil for none), a single-column TSV of the
// column "event" read as tracechk.ReadSingleColumnTSV reads it; each element
// once, in the order first given, read by ParseEntry. An alphabet of no
// element is refused: it is given to be taken, never to fall back on another.
func ParseAlphabet(list string, tsv io.Reader) ([]Entry, error) {
	var texts []string
	for _, part := range strings.Split(list, ";") {
		if part = strings.TrimSpace(part); part != "" {
			texts = append(texts, part)
		}
	}
	if tsv != nil {
		listed, err := tracechk.ReadSingleColumnTSV(tsv, tracechk.TSVHeader)
		if err != nil {
			return nil, fmt.Errorf("tracesamp.ParseAlphabet: %w", err)
		}
		texts = append(texts, listed...)
	}
	var alphabet []Entry
	seen := map[string]bool{}
	for _, text := range texts {
		if seen[text] {
			continue
		}
		seen[text] = true
		e, err := ParseEntry(text)
		if err != nil {
			return nil, fmt.Errorf("tracesamp.ParseAlphabet: %w", err)
		}
		alphabet = append(alphabet, e)
	}
	if len(alphabet) == 0 {
		return nil, fmt.Errorf("tracesamp.ParseAlphabet: %w", errors.New("the alphabet given has no element"))
	}
	return alphabet, nil
}
