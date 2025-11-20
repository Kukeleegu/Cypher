package encryptions

import (
	"strings"
)

func rot13(r rune) rune {

	//LOWERCASE letter
	if r >= 'a' && r <= 'z' {

		newPos := int(r) + 13

		for newPos > 'z' {

			newPos = 'a' + (newPos - 'z' - 1)
		}

		for newPos < 'a' {

			newPos = 'z' - ('a' - newPos - 1)
		}
		return rune(newPos)
	}

	//UPPERCASE letter
	if r >= 'A' && r <= 'Z' {

		newPos := int(r) + 13

		for newPos > 'Z' {

			newPos = 'A' + (newPos - 'Z' - 1)
		}

		for newPos < 'A' {

			newPos = 'Z' - ('A' - newPos - 1)
		}
		return rune(newPos)
	}
	return r
}

func ApplyROT13(input string) string {

	return strings.Map(rot13, input)
}

/* func RunROT()string{

	//ENCRYPTS
	if selectCypher == "Encrypt"{
		encrypted := ApplyROT13(input)

	return fmt.Sprintf("Input text: %s\nDecrypted text: %s", input, encrypted)
	}

	//DECRIPTS
	if selectCypher == "Decrypt"{
		decrypted := ApplyROT13(input)

	return fmt.Sprintf("Input text: %s\nDecrypted text: %s", input, decrypted)
	}
return "Invalid: Encrypt or Decrypt not selected."
} */
