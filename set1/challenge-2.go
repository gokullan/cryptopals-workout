package set1

import (
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
)

type Challenge2 struct {
	hexString1 string
	hexString2 string
	xoredString string
}

func (c *Challenge2) xor() string {
	// fmt.Printf("Len. of hex-string: %d\n", len(c.hexString1))
	// convert to bytes, then XOR
	s1Bytes, _ := hex.DecodeString(c.hexString1)
	s2Bytes, _ := hex.DecodeString(c.hexString2)
	xorBytes := make([]byte, len(s1Bytes))
	subtle.XORBytes(xorBytes, s1Bytes, s2Bytes)
	// fmt.Printf("Len. of byte-arr: %d\n", len(xorBytes))
	// convert bytes back to hex
	return hex.EncodeToString(xorBytes);
}

// DisplayInfo implements [types.Challenge].
func (c *Challenge2) DisplayInfo() {
	fmt.Println("***** Challenge 2 - Fixed XOR *****");
	fmt.Println();
	fmt.Printf("%s \u2295  %s = ?", c.hexString1, c.hexString2);
	fmt.Println();
}

// Validate implements [types.Challenge].
func (c *Challenge2) ValidateInput() error {
	if len(c.hexString1) != len(c.hexString2) {
		return errors.New("Cannot XOR - Strings are of unequal lengths")
	}
	return nil;
}

// Run implements [types.Challenge].
func (c *Challenge2) Run(printOutput bool) (any, error) {
	xoredString := c.xor();
	c.xoredString = xoredString;
	if printOutput {
		c.DisplayOutput();
	} 
	return xoredString, nil
}

// DisplayOutput implements [types.Challenge].
func (c *Challenge2) DisplayOutput(values ...any) {
	fmt.Printf("XOR-ed result: %s\n", c.xoredString);
	fmt.Println();
}
func InitAndGetChallenge2() *Challenge2 {
	challenge2 := Challenge2{
		hexString1: "1c0111001f010100061a024b53535009181c",
		hexString2: "686974207468652062756c6c277320657965",
	}
	return &challenge2;
}
