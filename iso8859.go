package cyrillic

// DecodeMojibakeFromISO8859 fixes UTF-8 text that was incorrectly read as ISO-8859-1 (Latin-1).
// This happens when UTF-8 bytes are interpreted as ISO-8859-1, producing garbled characters.
//
// The function reverses this by converting each Unicode codepoint (≤ 0xFF) back to its
// byte value and reinterpreting the result as UTF-8. Characters outside the Latin-1 range
// are passed through as-is.
func DecodeMojibakeFromISO8859(mojibake string) string {
	var utf8Bytes []byte
	for _, r := range mojibake {
		if r <= 0xFF {
			utf8Bytes = append(utf8Bytes, byte(r))
		} else {
			utf8Bytes = append(utf8Bytes, []byte(string(r))...)
		}
	}
	return string(utf8Bytes)
}

// IsASCIIPrintable returns true if every character in the string is a printable ASCII
// character (byte value 32-127). This is useful for detecting whether text tagged as
// ISO-8859-1 actually contains only ASCII, or has higher bytes indicating a different encoding.
func IsASCIIPrintable(str string) bool {
	for _, ch := range str {
		if ch > 0x7F || ch < 0x20 {
			return false
		}
	}
	return true
}

// ReencodeISO8859AsCP1251 fixes text where CP1251 (Windows-1251) bytes were decoded
// as ISO-8859-1 (Latin-1). This is the most common encoding issue with Russian MP3 tags:
// the tag contains CP1251 bytes but the ID3 header declares ISO-8859-1 encoding.
//
// The function reverses the ISO-8859-1 interpretation by mapping each Unicode codepoint
// back to its byte value, then reinterpreting those bytes as CP1251.
//
// Returns the corrected string and true if successful, or the original string and false
// if any character cannot be mapped back to a single byte (i.e., codepoint > 0xFF).
func ReencodeISO8859AsCP1251(str string) (string, bool) {
	out := make([]rune, 0, len(str))
	for _, ch := range str {
		if ch > 0xFF {
			return str, false
		}
		bt := byte(ch)
		// Decode the byte as CP1251
		rn := decodeByte1251(bt)
		out = append(out, rn)
	}
	return string(out), true
}

// decodeByte1251 decodes a single byte as CP1251 to a Unicode rune.
func decodeByte1251(b byte) rune {
	// ASCII range is identity
	if b <= 0x7F {
		return rune(b)
	}

	// Cyrillic capital letters (0xC0-0xDF → U+0410-U+042F)
	if b >= 0xC0 && b <= 0xDF {
		return 0x0410 + rune(b-0xC0)
	}

	// Cyrillic small letters (0xE0-0xFF → U+0430-U+044F)
	if b >= 0xE0 {
		return 0x0430 + rune(b-0xE0)
	}

	// Special characters
	switch b {
	case 0xA8:
		return 0x0401 // Ё
	case 0xB8:
		return 0x0451 // ё
	case 0xA5:
		return 0x0490 // Ґ
	case 0xB4:
		return 0x0491 // ґ
	case 0xAA:
		return 0x0404 // Є
	case 0xBA:
		return 0x0454 // є
	case 0xB2:
		return 0x0406 // І
	case 0xB3:
		return 0x0456 // і
	case 0xAF:
		return 0x0407 // Ї
	case 0xBF:
		return 0x0457 // ї

	// Punctuation
	case 0xA0:
		return 0x00A0 // non-breaking space
	case 0xA4:
		return 0x00A4 // currency sign
	case 0xA6:
		return 0x00A6 // broken bar
	case 0xA7:
		return 0x00A7 // section sign
	case 0xA9:
		return 0x00A9 // copyright
	case 0xAB:
		return 0x00AB // left double angle quote
	case 0xAC:
		return 0x00AC // not sign
	case 0xAD:
		return 0x00AD // soft hyphen
	case 0xAE:
		return 0x00AE // registered
	case 0xB0:
		return 0x00B0 // degree
	case 0xB1:
		return 0x00B1 // plus-minus
	case 0xB5:
		return 0x00B5 // micro
	case 0xB6:
		return 0x00B6 // paragraph
	case 0xB7:
		return 0x00B7 // middle dot
	case 0xBB:
		return 0x00BB // right double angle quote

	// Windows-specific 0x80-0x9F range
	case 0x80:
		return 0x0402 // Ђ
	case 0x81:
		return 0x0403 // Ѓ
	case 0x82:
		return 0x201A // single low quote
	case 0x83:
		return 0x0453 // ѓ
	case 0x84:
		return 0x201E // double low quote
	case 0x85:
		return 0x2026 // ellipsis
	case 0x86:
		return 0x2020 // dagger
	case 0x87:
		return 0x2021 // double dagger
	case 0x88:
		return 0x20AC // euro
	case 0x89:
		return 0x2030 // per mille
	case 0x8A:
		return 0x0409 // Љ
	case 0x8B:
		return 0x2039 // left single angle quote
	case 0x8C:
		return 0x040A // Њ
	case 0x8D:
		return 0x040C // Ќ
	case 0x8E:
		return 0x040B // Ћ
	case 0x8F:
		return 0x040F // Џ
	case 0x90:
		return 0x0452 // ђ
	case 0x91:
		return 0x2018 // left single quote
	case 0x92:
		return 0x2019 // right single quote
	case 0x93:
		return 0x201C // left double quote
	case 0x94:
		return 0x201D // right double quote
	case 0x95:
		return 0x2022 // bullet
	case 0x96:
		return 0x2013 // en dash
	case 0x97:
		return 0x2014 // em dash
	case 0x99:
		return 0x2122 // trademark
	case 0x9A:
		return 0x0459 // љ
	case 0x9B:
		return 0x203A // right single angle quote
	case 0x9C:
		return 0x045A // њ
	case 0x9D:
		return 0x045C // ќ
	case 0x9E:
		return 0x045B // ћ
	case 0x9F:
		return 0x045F // џ
	}

	// Unmapped bytes in A0-BF range — return as Latin-1 codepoint
	return rune(b)
}
