package libs

import "strings"

func CleanAllHiddenChars(s string) string {
	remove := func(r rune) rune {
		// ASCII kontrol karakterleri (0-31 ve 127)
		if r < 32 || r == 127 {
			return -1
		}

		// Görünmez boşluk karakterleri
		switch r {
		case '\u00A0', '\u200B', '\u200C', '\u200D', '\uFEFF':
			return -1
		}

		return r
	}

	return strings.Map(remove, s)
}
