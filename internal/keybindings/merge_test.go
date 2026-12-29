package keybindings

import (
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

const header = "# Aerion keyboard shortcuts\n# header line two\n"

var entries = []Entry{
	{Section: "list", SectionDescription: "Message list pane", Key: "next", Description: "Next message", DefaultLine: `next = ["j", "ArrowDown"]`},
	{Section: "list", SectionDescription: "Message list pane", Key: "prev", Description: "Previous message", DefaultLine: `prev = ["k", "ArrowUp"]`},
	{Section: "mail", SectionDescription: "Mail", Key: "compose", Description: "Compose", DefaultLine: `compose = "Ctrl+N"`},
}

func TestSync_EmptyFileYieldsTemplateThatParses(t *testing.T) {
	out, changed := Sync("", header, entries)
	if !changed {
		t.Fatal("expected changed for an empty file")
	}
	if !strings.HasPrefix(out, header) {
		t.Fatalf("template must start with the header:\n%s", out)
	}
	for _, want := range []string{"[list]", "# Message list pane", "# Next message", `# next = ["j", "ArrowDown"]`, "[mail]", `# compose = "Ctrl+N"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("template missing %q:\n%s", want, out)
		}
	}
	var raw map[string]any
	if _, err := toml.Decode(out, &raw); err != nil {
		t.Fatalf("template is not valid TOML: %v\n%s", err, out)
	}
	// Section headers are real (empty) tables; every assignment is commented.
	for section, v := range raw {
		table, ok := v.(map[string]any)
		if !ok || len(table) != 0 {
			t.Fatalf("template defines a value under [%s]: %v", section, v)
		}
	}
}

func TestSync_UnchangedFileIsNoop(t *testing.T) {
	first, _ := Sync("", header, entries)
	second, changed := Sync(first, header, entries)
	if changed || second != first {
		t.Fatalf("second sync changed a current file:\n%s", second)
	}
}

func TestSync_AddsMissingKeyInsideItsSection(t *testing.T) {
	existing := header + "\n[list]\n# Message list pane\n\n# Next message\n# next = [\"j\", \"ArrowDown\"]\n\n[mail]\n# Mail\n\n# Compose\n# compose = \"Ctrl+N\"\n"
	out, changed := Sync(existing, header, entries)
	if !changed {
		t.Fatal("expected changed")
	}
	listIdx := strings.Index(out, "[list]")
	mailIdx := strings.Index(out, "[mail]")
	prevIdx := strings.Index(out, `# prev = ["k", "ArrowUp"]`)
	if prevIdx < 0 || prevIdx < listIdx || prevIdx > mailIdx {
		t.Fatalf("prev was not inserted inside [list]:\n%s", out)
	}
	if !strings.Contains(out, "# Previous message\n# prev =") {
		t.Fatalf("description comment missing above inserted line:\n%s", out)
	}
}

func TestSync_AppendsMissingSectionAtEnd(t *testing.T) {
	existing := header + "\n[list]\n# next = [\"j\", \"ArrowDown\"]\n# prev = [\"k\", \"ArrowUp\"]\n"
	out, changed := Sync(existing, header, entries)
	if !changed || !strings.HasSuffix(strings.TrimRight(out, "\n"), `# compose = "Ctrl+N"`) {
		t.Fatalf("mail section not appended at end:\n%s", out)
	}
	if !strings.Contains(out, "\n[mail]\n# Mail\n") {
		t.Fatalf("section header/description missing:\n%s", out)
	}
}

func TestSync_RefreshesStaleCommentedDefaultAndDescription(t *testing.T) {
	existing := header + "\n[list]\n\n# Old description\n# next = \"j\"\n\n# Previous message\n# prev = [\"k\", \"ArrowUp\"]\n\n[mail]\n# compose = \"Ctrl+N\"\n"
	out, changed := Sync(existing, header, entries)
	if !changed {
		t.Fatal("expected changed")
	}
	if strings.Contains(out, `# next = "j"`) || !strings.Contains(out, `# next = ["j", "ArrowDown"]`) {
		t.Fatalf("stale commented default not refreshed:\n%s", out)
	}
	if strings.Contains(out, "# Old description") || !strings.Contains(out, "# Next message\n# next =") {
		t.Fatalf("stale description not refreshed:\n%s", out)
	}
}

func TestSync_NeverTouchesUncommentedLines(t *testing.T) {
	existing := header + "\n[list]\nnext = \"n\"\nprev = [\"k\", \"ArrowUp\"]\n\n[mail]\ncompose = \"\"\n"
	out, changed := Sync(existing, header, entries)
	if changed {
		t.Fatalf("user-owned lines were modified:\n%s", out)
	}
	for _, keep := range []string{`next = "n"`, `prev = ["k", "ArrowUp"]`, `compose = ""`} {
		if !strings.Contains(out, keep) {
			t.Fatalf("lost user line %q:\n%s", keep, out)
		}
	}
	if strings.Contains(out, "# next =") {
		t.Fatalf("a commented default was added next to a user override:\n%s", out)
	}
}

func TestSync_QuotedKeyCountsAsPresent(t *testing.T) {
	existing := header + "\n[list]\n\"next\" = \"n\"\n# prev = [\"k\", \"ArrowUp\"]\n\n[mail]\n# compose = \"Ctrl+N\"\n"
	out, changed := Sync(existing, header, entries)
	if changed {
		t.Fatalf("quoted user key treated as missing:\n%s", out)
	}
}

func TestSync_PreservesCRLF(t *testing.T) {
	existing := strings.ReplaceAll(header+"\n[list]\n# next = [\"j\", \"ArrowDown\"]\n# prev = [\"k\", \"ArrowUp\"]\n", "\n", "\r\n")
	out, changed := Sync(existing, header, entries)
	if !changed {
		t.Fatal("expected mail section to be added")
	}
	if strings.Contains(strings.ReplaceAll(out, "\r\n", ""), "\n") {
		t.Fatalf("mixed line endings in output:\n%q", out)
	}
	if !strings.Contains(out, "\r\n[mail]\r\n") {
		t.Fatalf("CRLF not preserved:\n%q", out)
	}
}

func TestSync_HeaderOnlyFileGetsAllSections(t *testing.T) {
	out, changed := Sync(header, header, entries)
	if !changed || !strings.Contains(out, "[list]") || !strings.Contains(out, "[mail]") {
		t.Fatalf("sections not added to header-only file:\n%s", out)
	}
	if strings.Count(out, "# Aerion keyboard shortcuts") != 1 {
		t.Fatalf("header duplicated:\n%s", out)
	}
}
