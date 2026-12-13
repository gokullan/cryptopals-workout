package set1

import (
	"bytes"
	"cmp"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"gokullan/cryptopals/types"
	"gokullan/cryptopals/utils"
	"slices"
)

type Challenge3 struct {
	hexEncodedCipher string
	decryptedEntities []types.DecryptedEntity
}

func (c *Challenge3) xorWithSingleByte(key byte) []byte {
	finalKey := bytes.Repeat([]byte{key}, len(c.hexEncodedCipher));
	// fmt.Printf("%b\n", finalKey);
	byteSlice, _ := hex.DecodeString(c.hexEncodedCipher);
	resultBytes := make([]byte, len(byteSlice));
	subtle.XORBytes(resultBytes, byteSlice, finalKey);
	return resultBytes;
}

func (c *Challenge3) DisplayInfo() {
	fmt.Println("***** Challenge 3 - Single-byte XOR cipher *****")
	fmt.Println();
	fmt.Printf("Plaintext \u2295  c = %s\n, where c is the \"single-byte\"; plaintext = ?", c.hexEncodedCipher);
	fmt.Println();
}

func (c *Challenge3) Run(printOutput bool) (any, error) {
	c.decryptedEntities = make([]types.DecryptedEntity, 0);
	for k := range 0x100 {
		key := byte(k)
		decryptedBytes := c.xorWithSingleByte(key);
		c.decryptedEntities = append(c.decryptedEntities, types.DecryptedEntity{
			DecryptedBytes: decryptedBytes,
			Key: key,
		})
	}
	slices.SortStableFunc(c.decryptedEntities, func(a, b types.DecryptedEntity) int {
		return cmp.Compare(utils.Score(b.DecryptedBytes), utils.Score(a.DecryptedBytes))
	})
	if printOutput {
		c.DisplayOutput();
	}
	return c.decryptedEntities, nil
}

func (c *Challenge3) ValidateInput() error {
	return nil;
}

func (c *Challenge3) DisplayOutput(values ...any) {
	utils.PrintByteSlicesFromDecryptedEntities(c.decryptedEntities);
	println();
}

func InitAndGetChallenge3() *Challenge3 {
	challenge3 := &Challenge3{
		hexEncodedCipher: "1b37373331363f78151b7f2b783431333d78397828372d363c78373e783a393b3736",
	}
	return challenge3;
}
