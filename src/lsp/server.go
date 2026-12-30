package lsp

import (
	"bufio"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"monkey-go/src/fileio"
	"os"
)

type server struct {
	workspace
	out                   io.Writer
	initialized, shutdown bool
}

// Serve runs one serialized language server. It borrows the root, never
// treats a client's workspace URI as a grant and never evaluates programs.
func Serve(in io.Reader, out io.Writer, root *os.Root) error {
	s := server{workspace: workspace{root: root, open: make(map[string]*document)}, out: out}
	r := bufio.NewReaderSize(in, maxHeader)
	for {
		packet, err := readPacket(r)
		if err != nil {
			return err
		}
		done, err := s.handle(packet)
		if err != nil || done {
			return err
		}
	}
}

func (s *server) handle(body jsontext.Value) (bool, error) {
	var m message
	if err := json.Unmarshal(body, &m); err != nil || !m.valid() {
		if !body.IsValid() {
			return false, s.reject(nil, -32700, "Parse error")
		}
		return false, s.reject(nil, -32600, "Invalid request")
	}
	if m.ID != nil {
		return false, s.request(m)
	}
	if m.Method != "exit" {
		return false, s.notify(m)
	}
	if !s.shutdown {
		return true, errors.New("exit before shutdown")
	}
	return true, nil
}

func capabilities() fields {
	return fields{
		"positionEncoding":   "utf-16",
		"textDocumentSync":   fields{"openClose": true, "change": 2, "save": true},
		"hoverProvider":      true,
		"codeActionProvider": fields{"codeActionKinds": []string{"quickfix"}},
		"definitionProvider": true,
		"completionProvider": fields{"triggerCharacters": []string{"."}},
	}
}

func (s *server) request(m message) error {
	if s.shutdown {
		return s.reject(m.ID, -32600, "Server shut down")
	}
	if !s.initialized && m.Method != "initialize" {
		return s.reject(m.ID, -32002, "Server not initialized")
	}
	var result any
	switch m.Method {
	case "initialize":
		if s.initialized {
			return s.reject(m.ID, -32600, "Already initialized")
		}
		s.initialized = true
		result = fields{"capabilities": capabilities()}
	case "shutdown":
		s.shutdown = true
	case "textDocument/hover", "textDocument/definition", "textDocument/completion", "textDocument/codeAction":
		return s.query(m)
	default:
		return s.reject(m.ID, -32601, "Method not found")
	}
	return s.send(fields{"id": m.ID, "result": result})
}

type params struct {
	Document struct {
		URI     string  `json:"uri"`
		Text    *string `json:"text"`
		Version *int    `json:"version"`
	} `json:"textDocument"`
	Position inputPosition `json:"position"`
	Range    editRange     `json:"range"`
	Context  struct {
		Only []string `json:"only"`
	} `json:"context"`
	Changes []change `json:"contentChanges"`
}

func (s *server) query(m message) error {
	codeAction := m.Method == "textDocument/codeAction"
	var p params
	if json.Unmarshal(m.Params, &p) != nil {
		if codeAction {
			return s.reject(m.ID, -32602, "Invalid code action parameters")
		}
		return s.reject(m.ID, -32602, "Invalid position")
	}
	d := s.document(p.Document.URI)
	if d == nil {
		return s.reject(m.ID, -32602, "Document is not open")
	}
	if codeAction {
		return s.holeActions(m, p, d)
	}
	n, ok := p.Position.offset(buffer(d.text))
	if !ok {
		return s.reject(m.ID, -32602, "Invalid position")
	}
	return s.send(fields{"id": m.ID, "result": s.answer(m.Method, d, n)})
}

func (s *server) answer(method string, d *document, n int) any {
	switch method {
	case "textDocument/completion":
		return s.complete(d, n)
	case "textDocument/definition":
		return s.definition(d.symbolAt(n))
	case "textDocument/hover":
		if target := d.symbolAt(n); target.detail != "" {
			return fields{"contents": fields{"kind": "plaintext", "value": target.detail}, "range": coordinates(target.use)}
		}
	}
	return nil
}

func (s *server) publish(p publication) error {
	return s.send(fields{"method": "textDocument/publishDiagnostics", "params": p})
}

func (s *server) notify(m message) error {
	if !s.initialized || s.shutdown {
		return nil
	}
	var p params
	if json.Unmarshal(m.Params, &p) != nil {
		return nil
	}
	if m.Method == "textDocument/didOpen" {
		return s.openDocument(p)
	}
	d := s.document(p.Document.URI)
	if d == nil {
		return nil
	}
	return s.changed(d, m.Method, p)
}

func (s *server) changed(d *document, method string, p params) error {
	switch method {
	case "textDocument/didChange":
		if !update(d, p) {
			return nil
		}
	case "textDocument/didClose":
		delete(s.open, d.name)
		if err := s.publish(publication{URI: d.uri, Version: d.version}); err != nil {
			return err
		}
	case "textDocument/didSave":
		return s.report("")
	default:
		return nil
	}
	return s.report(d.name)
}

func (s *server) report(key string) error {
	for _, d := range s.refresh(key) {
		if err := s.publish(d.diagnostics()); err != nil {
			return err
		}
	}
	return nil
}

func (s *server) openDocument(p params) error {
	doc := p.Document
	if doc.Version == nil || doc.Text == nil {
		return nil
	}
	key := logicalName(s.root, doc.URI)
	if key == "" || len(*doc.Text) > fileio.MaxTextBytes {
		return nil
	}
	if s.open[key] != nil {
		return nil
	}
	s.open[key] = &document{uri: doc.URI, name: key, text: *doc.Text, version: *doc.Version}
	return s.report(key)
}

func update(d *document, p params) bool {
	v := p.Document.Version
	if v == nil {
		return false
	}
	if *v <= d.version || len(p.Changes) == 0 {
		return false
	}
	text, ok := buffer(d.text).apply(p.Changes)
	if !ok {
		return false
	}
	d.text, d.version = text, *v
	return true
}
