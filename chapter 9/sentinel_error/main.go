package main

import (
	"archive/zip"
	"bytes"
	"fmt"
)

func main() {
	// data1 := []byte{2, 3, 4, 225}
	// fmt.Println(data1)
	data := []byte("This is not a zip file")
	fmt.Println(data)

	notAZipFile := bytes.NewReader(data)

	_, err := zip.NewReader(notAZipFile, int64(len(data)))
	if err == zip.ErrFormat {
		fmt.Println("Told you so")
	}
}
