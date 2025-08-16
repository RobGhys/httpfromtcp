package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	result := make(chan string, 1)

	go func() {
		// defer are LIFO. First, close(result) is executed. Then, f.Close()
		defer f.Close()
		// close the channel
		defer close(result)

		currentLine := ""

		for {
			data := make([]byte, 8)

			n, err := f.Read(data)
			if err != nil && errors.Is(err, io.EOF) {
				break
			}

			data = data[:n]
			// find new line in data
			if i := bytes.IndexByte(data, '\n'); i != -1 {
				currentLine += string(data[:i])
				data = data[i+1:]
				result <- currentLine
				currentLine = ""
			}

			currentLine += string(data)
		}

		// print last bytes of the file
		if len(currentLine) != 0 {
			result <- currentLine
		}
	}()
	return result
}

func main() {
	f, err := os.Open("messages.txt")
	if err != nil {
		log.Fatal(err)
	}
	lines := getLinesChannel(f)

	for line := range lines {
		fmt.Printf("read: %s\n", line)
	}
}
