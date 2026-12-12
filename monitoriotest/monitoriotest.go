// Package monitoriotest receives the events an application sends, for tests
// of code that captures errors.
package monitoriotest

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	monitorio "github.com/monitor-io/monitorio-go/v2"
)

// Server is a local ingest endpoint. NewServer points monitorio.IngestURL and
// monitorio.IngestKey at it until the test ends.
type Server struct {
	srv    *httptest.Server
	mu     sync.Mutex
	events []map[string]any
}

// NewServer starts a Server for the length of t.
func NewServer(t testing.TB) *Server {
	t.Helper()
	s := &Server{}
	s.srv = httptest.NewServer(http.HandlerFunc(s.receive))
	prevURL, prevKey := monitorio.IngestURL, monitorio.IngestKey
	monitorio.IngestURL, monitorio.IngestKey = s.srv.URL, "monitoriotest"
	t.Cleanup(func() {
		monitorio.Flush(5 * time.Second)
		monitorio.IngestURL, monitorio.IngestKey = prevURL, prevKey
		s.srv.Close()
	})
	return s
}

// Events waits for queued events to be sent and returns every event
// received so far, decoded from JSON.
func (s *Server) Events(t testing.TB) []map[string]any {
	t.Helper()
	if !monitorio.Flush(5 * time.Second) {
		t.Fatal("monitoriotest: queued events were not sent within 5 seconds")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]map[string]any(nil), s.events...)
}

func (s *Server) receive(w http.ResponseWriter, r *http.Request) {
	if !strings.HasSuffix(r.URL.Path, "/e") {
		return
	}
	var body io.Reader = r.Body
	if r.Header.Get("Content-Encoding") == "gzip" {
		zr, err := gzip.NewReader(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		body = zr
	}
	data, _ := io.ReadAll(body)
	lines := bufio.NewScanner(bytes.NewReader(data))
	lines.Buffer(make([]byte, 0, 64*1024), 4<<20)
	var items []string
	for lines.Scan() {
		items = append(items, lines.Text())
	}
	for i := 1; i+1 < len(items); i += 2 {
		var header struct{ Type string }
		if json.Unmarshal([]byte(items[i]), &header) != nil || header.Type != "event" {
			continue
		}
		var ev map[string]any
		if json.Unmarshal([]byte(items[i+1]), &ev) == nil {
			s.mu.Lock()
			s.events = append(s.events, ev)
			s.mu.Unlock()
		}
	}
}
