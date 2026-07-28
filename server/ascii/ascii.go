package ascii

import (
	"fmt"
	"os"
	"strings"
)

const (
	STARTCHAR  = 32
	FINALCHAR  = 126
	HEIGHTCHAR = 9
)

// accentReplacer maps accented, cedilla, and other non-ASCII characters
// to their closest ASCII equivalents so they fall within the printable
// STARTCHAR–FINALCHAR range.
var accentReplacer = strings.NewReplacer(
	// a
	"à", "a", "á", "a", "â", "a", "ã", "a", "ä", "a", "å", "a",
	"À", "A", "Á", "A", "Â", "A", "Ã", "A", "Ä", "A", "Å", "A",
	// c
	"ç", "c", "Ç", "C", "ć", "c", "Ć", "C", "č", "c", "Č", "C",
	// e
	"è", "e", "é", "e", "ê", "e", "ë", "e",
	"È", "E", "É", "E", "Ê", "E", "Ë", "E",
	// i
	"ì", "i", "í", "i", "î", "i", "ï", "i",
	"Ì", "I", "Í", "I", "Î", "I", "Ï", "I",
	// n
	"ñ", "n", "Ñ", "N",
	// o
	"ò", "o", "ó", "o", "ô", "o", "õ", "o", "ö", "o", "ø", "o",
	"Ò", "O", "Ó", "O", "Ô", "O", "Õ", "O", "Ö", "O", "Ø", "O",
	// u
	"ù", "u", "ú", "u", "û", "u", "ü", "u",
	"Ù", "U", "Ú", "U", "Û", "U", "Ü", "U",
	// y
	"ý", "y", "ÿ", "y", "Ý", "Y",
	// ligatures / special letters
	"ß", "ss", "ẞ", "SS",
	"æ", "ae", "Æ", "AE",
	"œ", "oe", "Œ", "OE",
	"ð", "d", "Ð", "D",
	"þ", "th", "Þ", "Th",
	"đ", "d", "Đ", "D",
	"ł", "l", "Ł", "L",
	// typographic symbols
	"€", "EUR", "£", "GBP",
	"“", "\"", "”", "\"",
	"‘", "'", "’", "'",
	"–", "-", "—", "-",
	"…", "...",
)

// removeAccents replaces accented/cedilla and other non-ASCII characters
// with their closest ASCII equivalents.
func removeAccents(text string) string {
	return accentReplacer.Replace(text)
}

func GenerateAsciiArt(text, banner string) (string, error) {
	// Read banner file
	filename := fmt.Sprintf("client/statics/banners/%s.txt", banner)
	content, err := os.ReadFile(filename)
	if err != nil {
		return "", fmt.Errorf("Error reading banner file: %v", err)
	}

	// Parse banner
	lines := strings.Split(string(content), "\n")

	// Handle special characters
	text = strings.ReplaceAll(text, "\\n", "\n")

	// Pre-replace accented/cedilla letters with their base ASCII form
	text = removeAccents(text)

	var result strings.Builder

	// Split text by newlines
	paragraphs := strings.Split(text, "\n")

	for _, paragraph := range paragraphs {
		if paragraph == "" {
			result.WriteString("\n")
			continue
		}

		// Generate ASCII art for each line
		for i := 0; i < 8; i++ {
			for _, char := range paragraph {
				if char < STARTCHAR || char > FINALCHAR {
					continue
				}

				// Calculate position in banner file
				position := int(char-STARTCHAR)*HEIGHTCHAR + 1 + i
				if position < len(lines) {
					result.WriteString(lines[position])
				}
			}
			result.WriteString("\n")
		}
	}
	return result.String(), nil
}
