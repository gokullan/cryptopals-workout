package set1

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
)

type Challenge1 struct {
	hexString string
	base64String string
}

func (c *Challenge1) convertToBase64() (base64Result string, err error) {
	// convert string to hex
	hexBytes, err := hex.DecodeString(c.hexString);
	if err != nil {
		return "", err
	}
	// bytes to base64
	base64Result = base64.StdEncoding.EncodeToString(hexBytes)
	return base64Result, nil
}

// Validate implements [types.Challenge].
func (c *Challenge1) ValidateInput() error {
	// hex-strings are expected to be even-lengthed
	if len(c.hexString) & 0x01 == 1 {
		return errors.New("Hex-string is of odd-length; check input or pad a 0 to the left");
	}
	return nil;
}

// DisplayInfo implements [types.Challenge].
func (c *Challenge1) DisplayInfo() {
	fmt.Println("***** Challenge 1 - Convert hex to base64 *****");
	fmt.Println();
	fmt.Printf("Hex-string: %s", c.hexString);
	fmt.Println();
}

// Run implements [types.Challenge].
func (c *Challenge1) Run(printOutput bool) (any, error) {
	base64String, err := c.convertToBase64();
	if err != nil {
		fmt.Println(err);
		return "", err;
	} else {
		c.base64String = base64String
	}
	if printOutput {
		c.DisplayOutput();
	}
	return base64String, nil;
}

// DisplayOutput implements [types.Challenge].
func (c *Challenge1) DisplayOutput(values ...any) {
	fmt.Printf("Base64-string: %s\n", c.base64String);
	fmt.Println();
}

func InitAndGetChallenge1() *Challenge1 {
	challenge1 := &Challenge1{
		hexString: "49276d206b696c6c696e6720796f757220627261696e206c696b65206120706f69736f6e6f7573206d757368726f6f6d",
	}
	return challenge1;
}
