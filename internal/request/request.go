package request

import (
	"bytes"
	"fmt"
	"io"
)

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}
type parserState string

const (
	StateInit  parserState = "init"
	StateDone  parserState = "done"
	StateError parserState = "error"
)

type Request struct {
	RequestLine RequestLine
	state       parserState
	//Headers     map[string]string
	//Body        []byte
}

func newRequest() *Request {
	return &Request{
		state: StateInit,
	}
}

var ErrorMalformedRequestLine = fmt.Errorf("malformed request line")
var ErrorRequestErrorState = fmt.Errorf("request in error state")
var SEPARATOR = []byte("\r\n")

func parseRequestLine(b []byte) (*RequestLine, int, error) {
	idx := bytes.Index(b, SEPARATOR)

	// Have not found SEPARATOR
	if idx == -1 {
		return nil, 0, nil
	}

	startLine := b[:idx]
	// How many bytes were read. Include "\r\n"
	read := idx + len(SEPARATOR)

	// Split on white space
	parts := bytes.Split(startLine, []byte(" "))
	// There should be 3 parts : HttpVersion | RequestTarget | Method
	if len(parts) != 3 {
		return nil, 0, ErrorMalformedRequestLine
	}

	httpParts := bytes.Split(parts[2], []byte("/"))
	if len(httpParts) != 2 || string(httpParts[0]) != "HTTP" || string(httpParts[1]) != "1.1" {
		return nil, 0, ErrorMalformedRequestLine
	}

	requestLine := &RequestLine{
		Method:        string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion:   string(httpParts[1])}

	return requestLine, read, nil
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0

outer:
	for {
		switch r.state {
		case StateError:
			return 0, ErrorRequestErrorState
		case StateInit:
			rl, n, err := parseRequestLine(data[read:])
			if err != nil {
				r.state = StateError
				return 0, err
			}
			// Did not read any byte
			if n == 0 {
				break outer
			}
			r.RequestLine = *rl
			read += n
			r.state = StateDone

		case StateDone:
			break outer
		}
	}
	return read, nil
}

func (r *Request) done() bool {
	return r.state == StateDone || r.state == StateError
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := newRequest()

	// init a slice with 1024 bytes capacity
	buf := make([]byte, 1024)
	// length of valid data stored in buf
	bufLen := 0

	for !request.done() {
		// 'buf[bufLen:]' is a view into 'buf'
		n, err := reader.Read(buf[bufLen:])
		if err != nil {
			return nil, err
		}

		bufLen += n
		readN, err := request.parse(buf[:bufLen])
		if err != nil {
			return nil, err
		}

		// 'buf[readN:bufLen]' bytes that are not read so far
		copy(buf, buf[readN:bufLen])
		bufLen -= readN
	}

	return request, nil
}
