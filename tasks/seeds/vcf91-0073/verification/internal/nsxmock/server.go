// Package nsxmock is the withheld acceptance harness for this exercise. It
// serves only the operations named in the derived contract, so a client that
// invents a route or a method is refused rather than quietly accommodated.
package nsxmock

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
)

var ErrNotImplemented = errors.New("nsxmock: not implemented")

type Failure struct {
	OperationID string
	Path        string
	Status      int
	ErrorCode   int
	Message     string
	ModuleName  string
}

type Request struct {
	OperationID string
	Method      string
	RequestURI  string
	Header      http.Header
	Body        []byte
}

type operation struct {
	OperationID    string   `json:"operation_id"`
	Method         string   `json:"method"`
	Path           string   `json:"path"`
	PathParameters []string `json:"path_parameters"`
	RequestSchema  string   `json:"request_schema"`
	SuccessStatus  int      `json:"success_status"`
	ErrorStatuses  []int    `json:"error_statuses"`

	segments []string
}

type contract struct {
	BasePath   string      `json:"base_path"`
	Operations []operation `json:"operations"`
}

type Server struct {
	server  *httptest.Server
	failure *Failure

	mu  sync.Mutex
	log []Request

	operations []operation
}

// New loads the derived contract, starts a loopback-only server, and optionally
// configures one operation/path to fail.
func New(contractPath string, failure *Failure) (*Server, error) {
	data, err := os.ReadFile(contractPath)
	if err != nil {
		return nil, err
	}
	var loaded contract
	if err := json.Unmarshal(data, &loaded); err != nil {
		return nil, err
	}
	if loaded.BasePath == "" || len(loaded.Operations) == 0 {
		return nil, errors.New("nsxmock: contract declares no operations")
	}

	s := &Server{failure: failure}
	for _, op := range loaded.Operations {
		if op.OperationID == "" || op.Method == "" || op.Path == "" {
			return nil, errors.New("nsxmock: contract operation is incomplete")
		}
		// Routing is driven by the pinned contract rather than by hand-written
		// patterns so the harness cannot drift from what the seed claims the
		// specification says.
		op.segments = strings.Split(strings.TrimPrefix(loaded.BasePath+op.Path, "/"), "/")
		s.operations = append(s.operations, op)
	}
	s.server = httptest.NewServer(http.HandlerFunc(s.handle))
	return s, nil
}

func (s *Server) URL() string {
	return s.server.URL
}

func (s *Server) Client() *http.Client {
	return s.server.Client()
}

func (s *Server) Close() {
	s.server.Close()
}

// Requests returns a deep copy of the request log.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	copied := make([]Request, 0, len(s.log))
	for _, entry := range s.log {
		duplicate := entry
		duplicate.Header = entry.Header.Clone()
		duplicate.Body = append([]byte(nil), entry.Body...)
		copied = append(copied, duplicate)
	}
	return copied
}

func (s *Server) match(r *http.Request) *operation {
	requested := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
	for i := range s.operations {
		op := &s.operations[i]
		if op.Method != r.Method || len(op.segments) != len(requested) {
			continue
		}
		matched := true
		for j, segment := range op.segments {
			if strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}") {
				// A path parameter matches any single non-empty segment.
				if requested[j] == "" {
					matched = false
					break
				}
				continue
			}
			if segment != requested[j] {
				matched = false
				break
			}
		}
		if matched {
			return op
		}
	}
	return nil
}

func (s *Server) handle(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		body = nil
	}
	op := s.match(r)

	entry := Request{
		Method:     r.Method,
		RequestURI: r.RequestURI,
		Header:     r.Header.Clone(),
		Body:       body,
	}
	if op != nil {
		entry.OperationID = op.OperationID
	}
	// Requests that match nothing are logged too: a test that asserts a client
	// never reached an unnamed route needs the evidence, not just the status.
	s.mu.Lock()
	s.log = append(s.log, entry)
	s.mu.Unlock()

	if op == nil {
		http.NotFound(w, r)
		return
	}

	if f := s.failure; f != nil && f.OperationID == op.OperationID && f.Path == r.URL.Path {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.Status)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error_code":    f.ErrorCode,
			"error_message": f.Message,
			"module_name":   f.ModuleName,
		})
		return
	}

	status := op.SuccessStatus
	if status == 0 {
		status = http.StatusOK
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte("{}"))
}
