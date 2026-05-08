package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	data := make([]byte, 8)
	file, err := os.Open("message.txt")
	if err != nil {
		log.Fatal(err)
	}
	for {
		_, err := file.Read(data)
		fmt.Printf("read: %s\n", data)
		if err == io.EOF {
			break
		}
	}
}
