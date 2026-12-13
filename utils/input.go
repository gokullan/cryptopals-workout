package utils

import (
	"bufio"
	"fmt"
	"os"
)

func GetScannerFromFilePath(filePath string) *bufio.Scanner {
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("%s\n", err)
		return nil;
	}
	return bufio.NewScanner(file)
}
