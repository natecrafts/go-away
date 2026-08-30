package main

import (
	"io"
	"os"
	"strings"
)

type rot13Reader struct {
	r io.Reader
}

func (reader rot13Reader) Read(p []byte) (int, error) {
	n, err := reader.r.Read(p)
	for i := range n {
		if 'A' <= p[i] && p[i] <= 'Z' {
			shift := ((p[i] - 'A') + 13) % 26
			p[i] = 'A' + shift
		} else if 'a' <= p[i] && p[i] <= 'z' {
			shift := ((p[i] - 'a') + 13) % 26
			p[i] = 'a' + shift
		}
	}
	return n, err
}

func main() {
	s := strings.NewReader("Lbh penpxrq gur pbqr!")
	r := rot13Reader{s}
	io.Copy(os.Stdout, &r)
}
