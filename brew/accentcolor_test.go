package brew

import "testing"

func TestParseAccentColorKnown(t *testing.T) {
	tests := []struct {
		input   string
		name    string
		wantHex string
	}{
		{"'blue'", "blue", "#3584e4"},
		{"'teal'", "teal", "#2190a4"},
		{"'green'", "green", "#3a944a"},
		{"'yellow'", "yellow", "#c88800"},
		{"'orange'", "orange", "#e66100"},
		{"'red'", "red", "#e01b24"},
		{"'pink'", "pink", "#e04d9f"},
		{"'purple'", "purple", "#9141ac"},
		{"'slate'", "slate", "#6f8396"},
		{"'indigo'", "indigo", "#6155a6"},
	}
	for _, tt := range tests {
		c := parseAccentColor(tt.input)
		if c.Name != tt.name {
			t.Errorf("input %q: name = %q, want %q", tt.input, c.Name, tt.name)
		}
		if string(c.Hex) != tt.wantHex {
			t.Errorf("input %q: hex = %q, want %q", tt.input, c.Hex, tt.wantHex)
		}
	}
}

func TestParseAccentColorUnknown(t *testing.T) {
	c := parseAccentColor("'magenta'")
	if c.Name != DefaultAccentColor.Name {
		t.Errorf("unknown color: name = %q, want default %q", c.Name, DefaultAccentColor.Name)
	}
}

func TestParseAccentColorNoQuotes(t *testing.T) {
	c := parseAccentColor("blue")
	if c.Name != "blue" {
		t.Errorf("unquoted: name = %q, want %q", c.Name, "blue")
	}
}
