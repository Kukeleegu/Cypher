package encryptions

import (
	"strings"
)

func EncryptTTC(message string) string {
	var result strings.Builder
	shift := 1 // basic shift
	shiftCount := 1

	for _, char := range message {
			if char >= 'A' && char <= 'Z' {
					shifted := char + rune(shift)
					if shifted > 'Z' {
							shifted -= 26
					}
					result.WriteRune(shifted)
			} else if char >= 'a' && char <= 'z' {
					shifted := char + rune(shift)
					if shifted > 'z' {
							shifted -= 26
					}
					result.WriteRune(shifted)
			} else {
					result.WriteRune(char)
			}

			shiftCount++
			if shiftCount > 10 {
					shiftCount = 1
			}
			shift = shiftCount
	}

	return result.String()
}

func DecryptTTC(message string) string {
	var result strings.Builder
	shift := 1
	shiftCount := 1

	for _, char := range message {
			if char >= 'A' && char <= 'Z' {
					shifted := char - rune(shift)
					if shifted < 'A' {
							shifted += 26
					}
					result.WriteRune(shifted)
			} else if char >= 'a' && char <= 'z' {
					shifted := char - rune(shift)
					if shifted < 'a' {
							shifted += 26
					}
					result.WriteRune(shifted)
			} else {
					result.WriteRune(char)
			}

			shiftCount++
			if shiftCount > 10 {
					shiftCount = 1
			}
			shift = shiftCount
	}

	return result.String()
}