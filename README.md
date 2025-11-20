# Cypher

Chyper is a command-line tool that allows users to encrypt and decrypt messages using various encryption techniques.

## About Cypher

Chyper is a CLI tool that allows you to encrypt and decrypt messages using various encryption algorithms. Check the chyper encryptions section below for the supported algorithms and how they work. Check the usage section to see how to use the tool. 

## Using Cypher

To build the tool from source clone the repo to you local environment and run the build command. 

```bash
$ go build cyphertool.go
```

To run the tool run the chypertool command from your command line.

```bash
$ ./cyphertool
```

You will be greeted and will require to choose wheather to enrypt or decrypt your message. 
```bash
Welcome to the Cypher Tool!

Select operation (1/2):
1. Encrypt.
2. Decrypt.
```

After choosing the operation you will be able to select the encryption algorithm. 
```bash
Select cypher (1/3):
1. ROT13.
2. Reverse.
3. TTC.
```

Finally you will be able to encrypt or decrypt your message. Below is an example encryption with TTC selected.

```bash
Enter the message:
Hello! World!! Lezzzzz Go!!

Encrypted message using TTC:
Igopt! Exbmf!! Rlhijab Kt!!
```

## Cypher Encrytpions
The tool has the following encryption mechanisms.

### ROT13

ROT13 algorithm takes the characters from a latin alphabet and shifts it by 13 places. A becomes N, B becomes 0, C becomes P and so on. This encrption work only on the capital and small letters of latin alphabet. Any numbers and speacial characters are kept as it is. 

### Reverse

Reverse algorithm takes the characters and resturns the mirror of it in the alphabet. A becomes Z, B becomees Y, C becomes x and so on. All special characters and numbers are kept as it is.

### TTC

TTC algorithm takes the input value and shifts it according to its position in the input. The shift happens till the 10th value and then the shift counter is reset to 1 for the 11th character. For example if user inputs "Kood 1, Kood 2, Kood 3, Kood 4" the first character 'K' is shifted by 1 and beccomes 'L', second character 'o' is shifted by 2 and becomes 'q', third character 'o' is shifted by 3 and becomes 'r' and so on till the 11th character. In the 11th character the shift resets to 1 so the character 'o' is shifted by 1 and becomes 'p' and the 12th characted 'd' is shifted by 2 and becomes 'f' and so on. The numbers and special characters are kept as it is.

## Authors
This tool has been developed by the following team
- Mikhail Demchenko
- Nirab Pudasaini
- Siim Siren

