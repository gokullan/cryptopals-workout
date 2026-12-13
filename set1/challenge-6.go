package set1

import (
	"fmt"
)

type Challenge6 struct {
	filePath string
	cipherText []byte
	keysize int
	key string
	plaintext string
}

func (c *Challenge6) findKeySize() {
}

func (c *Challenge6) findKey() {
}

func (c *Challenge6) decrypt() {
}

func (c *Challenge6) DisplayInfo() {
	fmt.Println();
}

func (c *Challenge6) ValidateInput() error {
	return nil;
}

func (c *Challenge6) Run(printOutput bool) (any, error) {
	return nil, nil
}

func (c *Challenge6) DisplayOutput(values ...any) {
	fmt.Println();
}

