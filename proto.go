package main

// Wire protocol of the PCCooler DC360 Pro LCD, as used by the official CPS app 1.5.34.
//
//   message  = 5A | esc( len:u16be | payload | sum8(len+payload) ) | 5A     len = payload+5
//   esc      : 5B -> 5B 02, 5A -> 5B 01
//   payload  = "POST conn 1\r\nSeqNumber=0\r\nDate=<ms>\r\n[ContentType=json\r\nContentLength=n\r\n]\r\n<body>"
//   data     = the file's plain bytes in writes of up to 1000: no 5A markers, escaping, header or checksum.
//              (CPS also contains a 5C block header, but does not use it for this cooler.)
//   a frame  = transport{type,fileSize,fileName} -> data -> one "200 AckNumber=0" -> transported{md5,fileName}
//   the file = a 240x320 RGBA PNG named *.osd. Every file name must be new, or the cooler answers 400.

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

const blockData = 1000

func esc(b []byte) []byte {
	o := make([]byte, 0, len(b)+16)
	for _, c := range b {
		switch c {
		case 0x5b:
			o = append(o, 0x5b, 2)
		case 0x5a:
			o = append(o, 0x5b, 1)
		default:
			o = append(o, c)
		}
	}
	return o
}

func unesc(b []byte) []byte {
	o := make([]byte, 0, len(b))
	for i := 0; i < len(b); i++ {
		if b[i] == 0x5b && i+1 < len(b) {
			i++
			if b[i] == 1 {
				o = append(o, 0x5a)
			} else {
				o = append(o, 0x5b)
			}
		} else {
			o = append(o, b[i])
		}
	}
	return o
}

func packFrame(p []byte) []byte {
	b := make([]byte, 2, len(p)+3)
	binary.BigEndian.PutUint16(b, uint16(len(p)+5))
	b = append(b, p...)
	var s byte
	for _, c := range b {
		s += c
	}
	b = append(b, s)
	return append(append([]byte{0x5a}, esc(b)...), 0x5a)
}

// errBusy means the cooler ignored a new picture, before any of it was sent.
var errBusy = errors.New("the cooler was busy")

type Cooler struct {
	port io.ReadWriteCloser // Read returns 0,nil or a timeout error when idle
	seq  int
	buf  []byte
	last string
	clip string // what it is playing behind the pictures
	flip bool   // which of two file names to use next
	Info map[string]any
}

func (c *Cooler) readFrame(d time.Duration) (string, error) {
	end := time.Now().Add(d)
	tmp := make([]byte, 4096)
	for {
		for {
			i := bytes.IndexByte(c.buf, 0x5a)
			if i < 0 {
				c.buf = nil
				break
			}
			j := bytes.IndexByte(c.buf[i+1:], 0x5a)
			if j < 0 {
				c.buf = c.buf[i:]
				break
			}
			body := unesc(c.buf[i+1 : i+1+j])
			if len(body) < 3 || int(binary.BigEndian.Uint16(body)) != len(body)+2 {
				c.buf = c.buf[i+1+j:] // out of step: treat the closing marker as an opening one
				continue
			}
			c.buf = c.buf[i+j+2:]
			return string(body[2 : len(body)-1]), nil
		}
		if time.Now().After(end) {
			return "", errors.New("the cooler did not answer")
		}
		n, err := c.port.Read(tmp)
		if err != nil {
			return "", err
		}
		c.buf = append(c.buf, tmp[:n]...)
	}
}

func (c *Cooler) request(cmd string, body any, d time.Duration) (string, error) {
	h := fmt.Sprintf("POST %s 1\r\nSeqNumber=%d\r\nDate=%d\r\n", cmd, c.seq, time.Now().UnixMilli())
	want := fmt.Sprintf("AckNumber=%d\r\n", c.seq+1)
	c.seq++
	var js []byte
	if body != nil {
		js, _ = json.Marshal(body)
		h += fmt.Sprintf("ContentType=json\r\nContentLength=%d\r\n", len(js))
	}
	if _, err := c.port.Write(packFrame(append([]byte(h+"\r\n"), js...))); err != nil {
		return "", err
	}
	end := time.Now().Add(d)
	for {
		r, err := c.readFrame(time.Until(end))
		if err != nil {
			return "", fmt.Errorf("%s: %w", cmd, err)
		}
		if strings.Contains(r, want) {
			if !strings.HasPrefix(r, "1 200") {
				return r, fmt.Errorf("%s refused: %.160q", cmd, r)
			}
			return r, nil
		}
	}
}

func (c *Cooler) Connect() error {
	r, err := c.request("conn", nil, 3*time.Second)
	if err != nil {
		return err
	}
	if i := strings.Index(r, "\r\n\r\n"); i > 0 {
		json.Unmarshal([]byte(r[i+4:]), &c.Info)
	}
	if _, err = c.request("power", map[string]string{"event": "resume"}, 3*time.Second); err != nil {
		return err
	}
	_, err = c.request("timeout", map[string]int{"value": 60}, 3*time.Second)
	return err
}

// SendFrame shows one full picture.
func (c *Cooler) SendFrame(png []byte) error {
	name := time.Now().Format("2006-01-02_15-04-05.000")
	name = strings.Replace(name, ".", "-", 1) + ".osd"
	if name == c.last {
		time.Sleep(2 * time.Millisecond)
		return c.SendFrame(png)
	}
	c.last = name
	return c.send(name, png, 5*time.Second)
}

func (c *Cooler) send(name string, png []byte, d time.Duration) error {
	if _, err := c.request("transport", struct {
		T string `json:"type"`
		S int    `json:"fileSize"`
		N string `json:"fileName"`
	}{"media", len(png), name}, 5*time.Second); err != nil {
		if strings.Contains(err.Error(), "did not answer") {
			return fmt.Errorf("%w (%v)", errBusy, err)
		}
		return err
	}
	for i := 0; i < len(png); i += blockData {
		if _, err := c.port.Write(png[i:min(i+blockData, len(png))]); err != nil {
			return err
		}
	}
	r, err := c.readFrame(d)
	if err != nil {
		return fmt.Errorf("image data: %w", err)
	}
	if !strings.HasPrefix(r, "1 200") {
		return fmt.Errorf("image data refused: %.160q", r)
	}
	_, err = c.request("transported", struct {
		M string `json:"md5"`
		N string `json:"fileName"`
	}{"todo", name}, d)
	return err
}
