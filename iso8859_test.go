package cyrillic

import "testing"

func TestDecodeMojibakeFromISO8859(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"ASCII unchanged", "Hello", "Hello"},
		{"empty", "", ""},
		{"Latin-1 test", "Test", "Test"},
		{
			"UTF-8 misread as Latin-1",
			"\u00d0\u0091\u00d1\u0080\u00d0\u00b0\u00d0\u00b2\u00d0\u00be",
			"Браво",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DecodeMojibakeFromISO8859(tt.input)
			if got != tt.expected {
				t.Errorf("DecodeMojibakeFromISO8859(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestIsASCIIPrintable(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"pure ASCII", "Hello World", true},
		{"with digits", "Test 123", true},
		{"empty", "", true},
		{"Cyrillic", "Привет", false},
		{"control char", "Hello\x01", false},
		{"newline", "Hello\n", false},
		{"Latin-1 high byte", "caf\u00e9", false},
		{"tilde (127)", "~", true},
		{"space (32)", " ", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsASCIIPrintable(tt.input)
			if got != tt.expected {
				t.Errorf("IsASCIIPrintable(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestReencodeISO8859AsCP1251(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		expected   string
		expectedOk bool
	}{
		{"ASCII passthrough", "Hello", "Hello", true},
		{"empty", "", "", true},
		{
			"CP1251 as ISO-8859-1",
			"\u00c0\u00eb\u00e5\u00ea\u00f1\u00e0\u00ed\u00e4\u00f0",
			"Александр",
			true,
		},
		{"unmappable rune", "Hello \u0100 World", "Hello \u0100 World", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ReencodeISO8859AsCP1251(tt.input)
			if ok != tt.expectedOk {
				t.Errorf("ReencodeISO8859AsCP1251(%q) ok = %v, want %v", tt.input, ok, tt.expectedOk)
			}
			if got != tt.expected {
				t.Errorf("ReencodeISO8859AsCP1251(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestDecodeByte1251Roundtrip(t *testing.T) {
	// Verify that CP1251ToByte and decodeByte1251 are inverses for Cyrillic
	for r := rune(0x0410); r <= 0x044F; r++ {
		b := CP1251ToByte(r)
		if b == 0 && r != 0 {
			t.Errorf("CP1251ToByte(%c/U+%04X) returned 0", r, r)
			continue
		}
		got := decodeByte1251(b)
		if got != r {
			t.Errorf("roundtrip failed: rune %c (U+%04X) -> byte 0x%02X -> rune %c (U+%04X)", r, r, b, got, got)
		}
	}
}

func BenchmarkReencodeISO8859AsCP1251(b *testing.B) {
	input := "\u00c0\u00eb\u00e5\u00ea\u00f1\u00e0\u00ed\u00e4\u00f0"
	for i := 0; i < b.N; i++ {
		ReencodeISO8859AsCP1251(input)
	}
}
