package main

import (
	"errors"
	"io"
	"net"
	"os"
	"time"
)

type tport struct{ net.Conn }

func (t tport) Read(b []byte) (int, error) {
	t.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
	n, err := t.Conn.Read(b)
	if errors.Is(err, os.ErrDeadlineExceeded) {
		err = nil
	}
	return n, err
}
func dialTest(p string) (io.ReadWriteCloser, error) {
	c, err := net.Dial("tcp", p)
	if err != nil {
		return nil, err
	}
	return tport{c}, nil
}
