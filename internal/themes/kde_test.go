package themes

import (
	"strings"
	"testing"
)

// Trimmed from Plasma's BreezeDark.colors.
const breezeDark = `[ColorEffects:Disabled]
Color=56,56,56

[Colors:Button]
BackgroundAlternate=30,87,116
BackgroundNormal=49,54,59
ForegroundActive=61,174,233
ForegroundNormal=252,252,252

[Colors:Selection]
BackgroundNormal=61,174,233
ForegroundNormal=252,252,252

[Colors:View]
BackgroundAlternate=35,38,41
BackgroundNormal=27,30,32
ForegroundNormal=252,252,252

[Colors:Window]
BackgroundAlternate=49,54,59
BackgroundNormal=42,46,50
ForegroundInactive=161,169,177
ForegroundNegative=218,68,83
ForegroundNormal=252,252,252

[General]
ColorScheme=BreezeDark
Name=Breeze Dark
AccentColor=

[WM]
activeBackground=42,46,50
`

func declMap(decls []decl) map[string]string {
	m := map[string]string{}
	for _, d := range decls {
		m[d.name] = d.value
	}
	return m
}

func TestParseKDEScheme(t *testing.T) {
	decls, err := parseKDEScheme(breezeDark)
	if err != nil {
		t.Fatalf("parseKDEScheme: %v", err)
	}
	if err := validateDecls(decls); err != nil {
		t.Fatalf("adapter output failed the palette gate: %v", err)
	}
	m := declMap(decls)

	want := map[string]string{
		"color-scheme":             "dark",
		"--background":             toTriplet(parseKDE(t, "42,46,50")),
		"--foreground":             toTriplet(parseKDE(t, "252,252,252")),
		"--card":                   toTriplet(parseKDE(t, "27,30,32")),
		"--popover":                toTriplet(parseKDE(t, "27,30,32")),
		"--primary":                toTriplet(parseKDE(t, "61,174,233")), // AccentColor empty → Selection
		"--ring":                   toTriplet(parseKDE(t, "61,174,233")),
		"--secondary":              toTriplet(parseKDE(t, "49,54,59")),
		"--muted-foreground":       toTriplet(parseKDE(t, "161,169,177")),
		"--destructive":            toTriplet(parseKDE(t, "218,68,83")),
		"--destructive-foreground": "0 0% 100%",
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("%s = %q, want %q", k, m[k], v)
		}
	}
	if m["--dark-mail-bg-l"] == "" {
		t.Error("dark scheme should set --dark-mail-bg-l")
	}
}

func TestParseKDESchemeAccentOverridesSelection(t *testing.T) {
	body := strings.Replace(breezeDark, "AccentColor=", "AccentColor=233,30,99", 1)
	decls, err := parseKDEScheme(body)
	if err != nil {
		t.Fatal(err)
	}
	if got := declMap(decls)["--primary"]; got != toTriplet(parseKDE(t, "233,30,99")) {
		t.Fatalf("--primary = %q, accent not applied", got)
	}
}

func TestParseKDESchemeRejectsIncomplete(t *testing.T) {
	_, err := parseKDEScheme("[Colors:Window]\nBackgroundNormal=1,2,3\n")
	if err == nil || !strings.Contains(err.Error(), "ForegroundNormal") {
		t.Fatalf("expected missing-key error, got %v", err)
	}
	_, err = parseKDEScheme("[Colors:Window]\nBackgroundNormal=1,2\nForegroundNormal=1,2,3\n[Colors:Selection]\nBackgroundNormal=1,2,3\n")
	if err == nil {
		t.Fatal("expected invalid colour error")
	}
}

func TestParseINIStripsKeyFlags(t *testing.T) {
	ini := parseINI("[General]\nName[$i]=Breeze\n# comment\nAccentColor=1,2,3\n")
	if ini["General"]["Name"] != "Breeze" || ini["General"]["AccentColor"] != "1,2,3" {
		t.Fatalf("parseINI = %+v", ini)
	}
}

func parseKDE(t *testing.T, s string) rgba {
	t.Helper()
	c, ok := parseKDEColor(s)
	if !ok {
		t.Fatalf("bad fixture colour %q", s)
	}
	return c
}
