package main

import (
	"fmt"
	"os"
)

func fileLen(fileName string) (int, error) {
	file, err := os.Open(fileName)
	if err != nil {
		return 0, err
	}

	defer file.Close() // close must come immediately after open

	info, err := file.Stat()
	if err != nil {
		return 0, err
	}

	fileLengthInBytes := int(info.Size())

	return fileLengthInBytes, nil
}

func main() {
	length, err := fileLen("example file")
	if err != nil {
		fmt.Println("Error", err)
		return
	}

	fmt.Println("Length in Bytes:", length)
}
