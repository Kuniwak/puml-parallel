package protocol

import "strings"

// ShellQuote is word as a POSIX shell, and SplitCommand, read it back as
// one word: as it is when it has only characters a shell keeps as they
// are, else in single quotes, a single quote in it ending the quotes,
// escaped and reopening them. It is exported for the tools that write a
// command line a user pastes back (tools.GeneratedBy) and for the tests
// that give a glue as one (-evaluator).
func ShellQuote(word string) string {
	if word != "" && !strings.ContainsFunc(word, needsShellQuote) {
		return word
	}
	return "'" + strings.ReplaceAll(word, "'", `'\''`) + "'"
}

// ShellWords is words as one command line, each ShellQuote'd, apart by a
// blank: the inverse of SplitCommand.
func ShellWords(words []string) string {
	quoted := make([]string, len(words))
	for i, w := range words {
		quoted[i] = ShellQuote(w)
	}
	return strings.Join(quoted, " ")
}

func needsShellQuote(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		return false
	case strings.ContainsRune("_-./=:@,+", r):
		return false
	default:
		return true
	}
}
