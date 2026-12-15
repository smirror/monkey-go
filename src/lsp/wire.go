package lsp

import (
	"bufio"
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const maxHeader = 8192
const maxPacket = 32 << 20

type message struct {
	Version string         `json:"jsonrpc"`
	ID      jsontext.Value `json:"id"`
	Method  string         `json:"method"`
	Params  jsontext.Value `json:"params"`
}

func readPacket(input *bufio.Reader) ([]byte, error) {
	length, err := readLength(input)
	if err != nil {
		return nil, err
	}
	body := make([]byte, length)
	_, err = io.ReadFull(input, body)
	return body, err
}

func readLength(input *bufio.Reader) (int, error) {
	size, remaining := -1, maxHeader
	for {
		line, err := input.ReadSlice('\n')
		if err != nil {
			return 0, err
		}
		remaining -= len(line)
		if remaining < 0 || !bytes.HasSuffix(line, []byte("\r\n")) {
			return 0, errors.New("invalid LSP header")
		}
		if len(line) == 2 {
			break
		}
		next, err := header(size, string(line[:len(line)-2]))
		if err != nil {
			return 0, err
		}
		size = next
	}
	if size < 0 {
		return 0, errors.New("missing Content-Length")
	}
	return size, nil
}

func header(size int, line string) (int, error) {
	key, value, ok := strings.Cut(line, ":")
	if !ok {
		return 0, errors.New("malformed LSP header")
	}
	if !strings.EqualFold(key, "Content-Length") {
		return size, nil
	}
	if size >= 0 {
		return 0, errors.New("duplicate Content-Length")
	}
	n, err := strconv.ParseUint(strings.TrimSpace(value), 10, 32)
	if err != nil || n > maxPacket {
		return 0, errors.New("invalid Content-Length")
	}
	return int(n), nil
}

type fields = map[string]any

func (s *server) send(payload fields) error {
	payload["jsonrpc"] = "2.0"
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintf(s.out, "Content-Length: %d\r\n\r\n", len(data)); err != nil {
		return err
	}
	_, err = s.out.Write(data)
	return err
}

func (s *server) reject(id any, code int, reason string) error {
	return s.send(fields{"id": id, "error": fields{"code": code, "message": reason}})
}

func (m message) valid() bool {
	if m.Version != "2.0" || m.Method == "" {
		return false
	}
	if m.ID == nil || m.ID.Kind() == '"' {
		return true
	}
	_, err := strconv.ParseInt(string(m.ID), 10, 32)
	return err == nil
}
