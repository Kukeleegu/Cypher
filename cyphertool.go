package main

import (
	"bufio"
	"cyphertool/encryptions"
	"fmt"
	"os"
	"strings"
)

/*
Due to design desicion the code does not have the same function signatures as in the task diescription.
This is done to modularize the code into different package and reduce redundant function.
The following is the mapping for the different function that we have with ones specified in the tasks
func encrypt_rot13(s string) string {} -> func ApplyROT13(input string) string {} in encryptions/rot13.go file
func decrypt_rot13(s string) string {} -> func ApplyROT13(input string) string {} in encryptions/rot13.go file
func encrypt_reverse(s string) string {} -> func ApplyReverse(input string) string {} in encryptions/reverse.go file
func decrypt_reverse(s string) string {} -> func ApplyReverse(input string) string {} in encryptions/reverse.go file
*/

func main() {

	reader := bufio.NewReader(os.Stdin)

	fmt.Printf("Welcome to the Cypher Tool!\n\n")
	fmt.Println("Select operation (1/2):")
	fmt.Println("1. Encrypt.")
	fmt.Println("2. Decrypt.")

	var operation string

	isDecrypt := false
	for {
		fmt.Scanln(&operation)
		operation = strings.TrimSpace(operation)
		if operation == "1" {
			fmt.Println("Encrypt")
			break
		}
		if operation == "2" {
			fmt.Println("Decrypt")
			isDecrypt = true
			break
		}
		fmt.Println("Invalid input. Enter 1 for Encryption or 2 for Decryption: ")
	}

	fmt.Println("Choose an encryption algorithm:")
	fmt.Println("1. ROT13.")
	fmt.Println("2. Reverse.")
	fmt.Println("3. TTC.")
	var algorithm string

	for {
		fmt.Scanln(&algorithm)
		algorithm = strings.TrimSpace(algorithm)
		if algorithm == "1" {
			fmt.Println("ROT13")
			break
		}
		if algorithm == "2" {
			fmt.Println("Reverse")
			break
		}
		if algorithm == "3" {
			fmt.Println("TTC")
			break
		}
		fmt.Println("Invalid input. Please enter 1 for ROT13, 2 for Reverse, or 3 for TTC.")
	}
	fmt.Println("Enter the message:")
	message, _ := reader.ReadString('\n')
	message = strings.TrimSpace(message)

	var result string
	switch algorithm {
	case "1":
		if isDecrypt {
			fmt.Println("Decrypted message using ROT13:")
			result = encryptions.ApplyROT13(message)
		} else {
			fmt.Println("Encrypted message using ROT13:")
			result = encryptions.ApplyROT13(message)
		}
	case "2":
		if isDecrypt {
			fmt.Println("Decrypted message using Reverse:")
			result = encryptions.ApplyReverse(message)
		} else {
			fmt.Println("Encrypted message using Reverse:")
			result = encryptions.ApplyReverse(message)
		}
	case "3":
		if isDecrypt {
			result = encryptions.DecryptTTC(message)
			fmt.Println("Decrypted message using TTC:")
		} else {
			fmt.Println("Encrypted message using TTC:")
			result = encryptions.EncryptTTC(message)
		}
	}

	fmt.Println("Result:", result)
}
