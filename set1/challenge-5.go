package set1

import (
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"gokullan/cryptopals/utils"
)

type Challenge5 struct {
	plaintext string
	key string
	hexEncodedCiphertext string
}

func (c *Challenge5) DisplayInfo() {
	fmt.Println("***** Challenge 5 - Implement repeating-key XOR *****")
	fmt.Printf("%s \u2295  %s (repeated) = ?\n", c.plaintext, c.key);
	fmt.Println();
}

func (c *Challenge5) ValidateInput() error {
	return nil;
}

func (c *Challenge5) Run(printOutput bool) (any, error) {
	// convert to bytes
	textBytes := []byte(c.plaintext)
	keyBytes := []byte(c.key)
	repeatingKey := utils.GetRepeatingKey(keyBytes, len(textBytes));
	// perfrom XOR
	xorResultBytes := make([]byte, len(textBytes));
	subtle.XORBytes(xorResultBytes, textBytes, repeatingKey);
	// convert to Hex
	hexEncodedString := hex.EncodeToString(xorResultBytes);
	c.hexEncodedCiphertext = hexEncodedString;
	if printOutput {
		c.DisplayOutput();
	}
	return hexEncodedString, nil
}

func (c *Challenge5) DisplayOutput(values ...any) {
	fmt.Printf("XOR-Encrypted hex-encoded string: %s\n", c.hexEncodedCiphertext);
	fmt.Println();
}

func InitAndGetChallenge5() *Challenge5 {
	return &Challenge5{
		plaintext: "Burning 'em, if you ain't quick and nimble\nI go crazy when I hear a cymbal",
		key: "ICE",
	}
}
