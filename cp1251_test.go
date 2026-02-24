package cyrillic

import "testing"

func TestCP1251ToByte(t *testing.T) {
	tests := []struct {
		name     string
		input    rune
		expected byte
	}{
		// ASCII range
		{"space", ' ', 0x20},
		{"A", 'A', 0x41},
		{"z", 'z', 0x7A},
		{"0", '0', 0x30},

		// Cyrillic capital letters
		{"А", 'А', 0xC0},
		{"Б", 'Б', 0xC1},
		{"Я", 'Я', 0xDF},

		// Cyrillic small letters
		{"а", 'а', 0xE0},
		{"б", 'б', 0xE1},
		{"я", 'я', 0xFF},

		// Special Cyrillic
		{"Ё", 'Ё', 0xA8},
		{"ё", 'ё', 0xB8},
		{"Ґ", 'Ґ', 0xA5},
		{"ґ", 'ґ', 0xB4},

		// Punctuation
		{"non-breaking space", '\u00A0', 0xA0},
		{"copyright", '©', 0xA9},
		{"left angle quote", '«', 0xAB},

		// Windows-specific
		{"euro", '€', 0x88},
		{"ellipsis", '…', 0x85},
		{"em dash", '—', 0x97},
		{"trademark", '™', 0x99},

		// Out of range
		{"Chinese", '中', 0},
		{"emoji", '😀', 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CP1251ToByte(tt.input)
			if got != tt.expected {
				t.Errorf("CP1251ToByte(%c) = 0x%02X, want 0x%02X", tt.input, got, tt.expected)
			}
		})
	}
}

func TestDecodeMojibakeFromCP1251(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"mojibake Russian", "\u0420\u0443\u0441\u0441\u043a\u0438\u0439", "Русский"},
		{"already correct", "Браво", "Браво"},
		{"ASCII unchanged", "Hello World", "Hello World"},
		{"empty", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DecodeMojibakeFromCP1251(tt.input)
			if got != tt.expected {
				t.Errorf("DecodeMojibakeFromCP1251(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestCountCyrillic(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"lowercase", "браво", 10},      // 5 letters × 2
		{"uppercase", "БРАВО", 5},       // 5 letters × 1
		{"mixed", "Браво", 9},           // 1×1 + 4×2
		{"no cyrillic", "Hello", 0},
		{"empty", "", 0},
		{"mixed with ASCII", "Hello мир", 6}, // 3 lowercase × 2
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CountCyrillic(tt.input)
			if got != tt.expected {
				t.Errorf("CountCyrillic(%q) = %d, want %d", tt.input, got, tt.expected)
			}
		})
	}
}

func BenchmarkCP1251ToByte(b *testing.B) {
	for i := 0; i < b.N; i++ {
		CP1251ToByte('а')
	}
}

func BenchmarkDecodeMojibakeFromCP1251(b *testing.B) {
	input := "\u0420\u0443\u0441\u0441\u043a\u0438\u0439"
	for i := 0; i < b.N; i++ {
		DecodeMojibakeFromCP1251(input)
	}
}

func BenchmarkCountCyrillic(b *testing.B) {
	input := "Стиляги из Москвы"
	for i := 0; i < b.N; i++ {
		CountCyrillic(input)
	}
}
