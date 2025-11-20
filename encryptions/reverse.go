package encryptions

import (
	"strings"
)

func ReverseAlphabetValue(ch rune) rune {

	//LOWERCASE letters
	if ch >= 'a' && ch <= 'z' {

		reverse := 'z' - (ch - 'a')

		return reverse
	}

	//UPPERCASE letters
	if ch >= 'A' && ch <= 'Z' {

		reverse := 'Z' - (ch - 'A')

		return reverse
	}

	// NOT a letter
	return ch
}

func ApplyReverse(input string) string {

	return strings.Map(ReverseAlphabetValue, input)
}

/* //Main function
func Reverse()string{

	//Encrypts
    if selectCypher == "Encrypt"{
        encrypted := ApplyReverse(input)

	return fmt.Sprintf("Input text: %s\nEncrypted text: %s", input, encrypted)
}

//Decrypts
	if selectCypher == "Decrypt"{
		decrypted := ApplyReverse(input)

	return fmt.Sprintf("Input text: %s\nDecrypted text: %s", input, decrypted)
	}

return "Invalid: Encrypt or Decrypt not selected."
} */
