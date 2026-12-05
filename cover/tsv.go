package cover

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
)

// TSVHeader names the columns WriteTSV writes.
var TSVHeader = []string{"rank", "candidate", "gain"}

// WriteTSV writes the choices as a tab-separated table with a header row: the
// rank, the candidate and the weight it added.
func WriteTSV(w io.Writer, chosen []Choice) error {
	cw := csv.NewWriter(w)
	cw.Comma = '\t'

	if err := cw.Write(TSVHeader); err != nil {
		return fmt.Errorf("cover.WriteTSV: cannot write the header: %w", err)
	}
	for i, c := range chosen {
		record := []string{strconv.Itoa(i + 1), c.Candidate, strconv.FormatFloat(c.Gain, 'g', -1, 64)}
		if err := cw.Write(record); err != nil {
			return fmt.Errorf("cover.WriteTSV: cannot write a choice: %w", err)
		}
	}

	cw.Flush()
	if err := cw.Error(); err != nil {
		return fmt.Errorf("cover.WriteTSV: cannot write: %w", err)
	}
	return nil
}
