package main

import (
	"bytes"
	"errors"
	"fmt"
	"httpfromtcp/internal/request"
	"io"
	"log"
	"net"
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

	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal(err)
	}

	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal("error", "error", err)
		}

		req, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatal("error", "error", err)
		}

		fmt.Printf("Request line:\n")
		fmt.Printf("- Method: %s\n", req.RequestLine.Method)
		fmt.Printf("- Target: %s\n", req.RequestLine.RequestTarget)
		fmt.Printf("- Version: %s\n", req.RequestLine.HttpVersion)
	}
}
