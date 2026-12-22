package keybindings

import (
	"regexp"
	"strings"
)

// Entry is one action as the frontend's table describes it: where it lives in
// the file and the exact text of its commented default line.
type Entry struct {
	Section            string
	SectionDescription string
	Key                string
	Description        string
	// DefaultLine is the TOML assignment without the leading "# ",
	// e.g. `next = ["j", "ArrowDown"]`.
	DefaultLine string
}

var sectionHeader = regexp.MustCompile(`^\s*\[\s*([^\[\]\s]+)\s*\]\s*(#.*)?$`)

// anyKeyLine matches "key = …" or "# key = …" for any key; used to tell a
// description comment apart from a commented assignment.
var anyKeyLine = regexp.MustCompile(`^\s*#?\s*"?[A-Za-z0-9_.-]+"?\s*=`)

func keyLinePattern(key string) *regexp.Regexp {
	return regexp.MustCompile(`^\s*(#\s*)?"?` + regexp.QuoteMeta(key) + `"?\s*=`)
}

// Sync returns the file text with every entry present as a commented default,
// and reports whether anything changed. Rules (also stated in the file header
// the frontend generates):
//
//   - a commented line ("# key = …") is Aerion's and is rewritten when the
//     default (or its description comment directly above) changed;
//   - an uncommented line is the user's and is never touched;
//   - missing keys are appended at the end of their section, missing sections
//     at the end of the file;
//   - nothing is ever removed.
//
// The merge is purely textual: re-serialising the TOML would destroy the
// user's comments and layout. An empty existing text yields the full
// template (header + all sections).
func Sync(existing, header string, entries []Entry) (string, bool) {
	if strings.TrimSpace(existing) == "" {
		return buildTemplate(header, entries), true
	}

	newline := "\n"
	if strings.Contains(existing, "\r\n") {
		newline = "\r\n"
	}
	lines := strings.Split(strings.ReplaceAll(existing, "\r\n", "\n"), "\n")
	hadTrailingNewline := strings.HasSuffix(existing, "\n")
	if hadTrailingNewline {
		lines = lines[:len(lines)-1]
	}

	changed := false
	for _, section := range sectionOrder(entries) {
		sectionEntries := entriesFor(entries, section)
		start, end, found := findSection(lines, section)
		if !found {
			lines = appendSection(lines, sectionEntries)
			changed = true
			continue
		}
		for _, e := range sectionEntries {
			idx := findKey(lines, start, end, e.Key)
			if idx < 0 {
				insertAt := lastContentLine(lines, start, end) + 1
				block := []string{"", "# " + e.Description, "# " + e.DefaultLine}
				lines = insertLines(lines, insertAt, block)
				end += len(block)
				changed = true
				continue
			}
			if !isCommented(lines[idx]) {
				continue // user-owned
			}
			want := "# " + e.DefaultLine
			if lines[idx] != want {
				lines[idx] = want
				changed = true
			}
			if idx-1 >= start && isDescriptionComment(lines[idx-1]) {
				wantDesc := "# " + e.Description
				if lines[idx-1] != wantDesc {
					lines[idx-1] = wantDesc
					changed = true
				}
			}
		}
	}

	out := strings.Join(lines, newline)
	if hadTrailingNewline || changed {
		out += newline
	}
	return out, changed
}

func buildTemplate(header string, entries []Entry) string {
	var b strings.Builder
	b.WriteString(strings.TrimRight(header, "\n"))
	b.WriteString("\n")
	for _, section := range sectionOrder(entries) {
		se := entriesFor(entries, section)
		b.WriteString("\n[" + section + "]\n")
		if se[0].SectionDescription != "" {
			b.WriteString("# " + se[0].SectionDescription + "\n")
		}
		for _, e := range se {
			b.WriteString("\n# " + e.Description + "\n")
			b.WriteString("# " + e.DefaultLine + "\n")
		}
	}
	return b.String()
}

func sectionOrder(entries []Entry) []string {
	var order []string
	seen := map[string]bool{}
	for _, e := range entries {
		if seen[e.Section] {
			continue
		}
		seen[e.Section] = true
		order = append(order, e.Section)
	}
	return order
}

func entriesFor(entries []Entry, section string) []Entry {
	var out []Entry
	for _, e := range entries {
		if e.Section == section {
			out = append(out, e)
		}
	}
	return out
}

// findSection returns the line range (start = header line, end = exclusive
// index of the next header or len(lines)) of the first [section] table.
func findSection(lines []string, section string) (start, end int, found bool) {
	start = -1
	for i, l := range lines {
		m := sectionHeader.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		if start >= 0 {
			return start, i, true
		}
		if m[1] == section {
			start = i
		}
	}
	if start >= 0 {
		return start, len(lines), true
	}
	return -1, -1, false
}

func findKey(lines []string, start, end int, key string) int {
	pat := keyLinePattern(key)
	for i := start + 1; i < end; i++ {
		if pat.MatchString(lines[i]) {
			return i
		}
	}
	return -1
}

// lastContentLine is the index of the last non-blank line in the section
// (the header itself when the section is otherwise empty).
func lastContentLine(lines []string, start, end int) int {
	for i := end - 1; i > start; i-- {
		if strings.TrimSpace(lines[i]) != "" {
			return i
		}
	}
	return start
}

func insertLines(lines []string, at int, block []string) []string {
	out := make([]string, 0, len(lines)+len(block))
	out = append(out, lines[:at]...)
	out = append(out, block...)
	out = append(out, lines[at:]...)
	return out
}

func appendSection(lines []string, entries []Entry) []string {
	// Trim trailing blank lines so sections are separated by exactly one.
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	lines = append(lines, "", "["+entries[0].Section+"]")
	if entries[0].SectionDescription != "" {
		lines = append(lines, "# "+entries[0].SectionDescription)
	}
	for _, e := range entries {
		lines = append(lines, "", "# "+e.Description, "# "+e.DefaultLine)
	}
	return lines
}

func isCommented(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "#")
}

// isDescriptionComment: a comment that is not itself a (commented) assignment.
func isDescriptionComment(line string) bool {
	return isCommented(line) && !anyKeyLine.MatchString(line)
}
