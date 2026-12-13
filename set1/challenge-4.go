package set1

import (
	"cmp"
	"fmt"
	"gokullan/cryptopals/types"
	"gokullan/cryptopals/utils"
	"slices"
)

type Challenge4 struct {
	filePath string
	decryptedEntities []types.DecryptedEntity
}

func (c *Challenge4) DisplayInfo() {
	fmt.Println("***** Challenge 4 - Detect single-character XOR *****");
	fmt.Printf("Multiple hex-strings in file, %s ; one of them is \"plaintext \u2295  b\", where b a single-byte key; plaintext = ?\n", c.filePath);
	fmt.Println();
}

func (c *Challenge4) ValidateInput() error {
	return nil;
}

func (c *Challenge4) Run(printOutput bool) (any, error) {
	scanner := utils.GetScannerFromFilePath(c.filePath);
	c.decryptedEntities = make([]types.DecryptedEntity, 0);
	for scanner.Scan() {
		hexString := scanner.Text();
		singleByteCipher := &Challenge3{
			hexEncodedCipher: hexString,
		} 
		allDecryptedResultsForCurrentString, _ := singleByteCipher.Run(false)  // returns all possible decryptions sorted by highest probability
		allDecryptedEntitiesForCurrentString, _ := allDecryptedResultsForCurrentString.([]types.DecryptedEntity)
		if len(allDecryptedEntitiesForCurrentString) > 0 {
			c.decryptedEntities = append(c.decryptedEntities, allDecryptedEntitiesForCurrentString[0]);
		}
	}
	slices.SortStableFunc(c.decryptedEntities, func(a, b types.DecryptedEntity) int {
		return cmp.Compare(utils.Score(b.DecryptedBytes), utils.Score(a.DecryptedBytes));
	})
	if printOutput {
		c.DisplayOutput();
	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("%s\n", err);
		return nil, err;
	}
	return nil, nil
}

func (c *Challenge4) DisplayOutput(values ...any) {
	utils.PrintByteSlicesFromDecryptedEntities(c.decryptedEntities);
	fmt.Println();
}

func InitAndGetChallenge4() *Challenge4 {
	challenge4 := &Challenge4{
		filePath: "files/set-1-challenge-4.txt",
	}
	return challenge4;
}
