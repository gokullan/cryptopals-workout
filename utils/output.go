package utils

import (
	"fmt"
	"gokullan/cryptopals/types"
)

func PrintByteSlicesFromDecryptedEntities(entities []types.DecryptedEntity) {
	for _, entity := range entities {
		for _, b := range entity.DecryptedBytes {
			if !IsValidAscii(b) {
				fmt.Printf("*")
			} else {
				fmt.Printf("%s", []byte{b})
			}
		}
		fmt.Println()
	}
}
