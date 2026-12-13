package utils

import (
	"bytes"
	"errors"
	"fmt"
	"gokullan/cryptopals/types"
	"math/bits"
	"strings"
)

func RunChallenge(c types.Challenge) {
	c.DisplayInfo()
	if err := c.ValidateInput(); err != nil {
		fmt.Println(err);
	}
	c.Run(true)
}

func IsValidEnglishAlphabet(b byte) bool {
	return (b >= byte(65) && b <= byte(90)) ||
		(b >= byte(97) && b <= byte(122));
}

func IsValidAscii(b byte) bool {
	return b >= byte(32) && b <= byte(126);
}

func IsETAOINSHRDLU(b byte) bool {
	most_common_letters := "ETAOINSHRDLU";
	return strings.Contains(most_common_letters, string(b)) ||
	strings.Contains(strings.ToLower(most_common_letters), string(b));
}

func Score(byteSlice []byte) int {
	score := 0;
	for _, _byte := range byteSlice {
		if IsValidEnglishAlphabet(_byte) {
			score++;
			if IsETAOINSHRDLU(_byte) {
				score++;
			}
		} else {
			score--;
		}
	}
	return score;
}

func GetRepeatingKey(key []byte, plaintextLen int) []byte {
	keyLen := len(key)
	nRepeats := plaintextLen / keyLen
	remLen := plaintextLen % keyLen
	// Repeat whole keys
	repeatingKey := bytes.Repeat(key, nRepeats);
	repeatingKey = append(repeatingKey, key[:remLen]...);
	return repeatingKey;
}

func HammingDistance(s1 string, s2 string) (int, error) {
	s1Bytes := []byte(s1);
	s2Bytes := []byte(s2);
	if len(s1Bytes) != len(s2Bytes) {
		return 0, errors.New("Unequal lengths");
	} else {
		hammmingDistance := 0;
		for index, _byte := range s1Bytes {	
			diffMask := _byte ^ s2Bytes[index];
			hammmingDistance += bits.OnesCount8(diffMask)
		}
		return hammmingDistance, nil;
	}
}
