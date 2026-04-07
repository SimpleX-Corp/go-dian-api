package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sync"

	"github.com/SimpleX-Corp/go-dian"
)

// Buffer pools for zero-allocation request handling
var (
	// Pool for request body buffers
	bodyBufferPool = sync.Pool{
		New: func() interface{} {
			return bytes.NewBuffer(make([]byte, 0, 8192)) // 8KB initial
		},
	}

	// Pool for response buffers
	responseBufferPool = sync.Pool{
		New: func() interface{} {
			return bytes.NewBuffer(make([]byte, 0, 1024)) // 1KB for responses
		},
	}

	// Pool for InvoiceRequest structs
	invoiceRequestPool = sync.Pool{
		New: func() interface{} {
			return &dian.InvoiceRequest{}
		},
	}
)

// Pre-computed response bytes
var (
	jsonContentType     = []byte("application/json")
	healthResponseBytes = []byte(`{"status":"ok"}`)
	methodNotAllowedBytes = []byte(`{"success":false,"message":"Method not allowed"}`)
	badRequestBytes     = []byte(`{"success":false,"message":"Bad request"}`)
)

// OptimizedServer wraps Server with optimized handlers.
type OptimizedServer struct {
	*Server
}

// NewOptimizedServer creates an optimized server.
func NewOptimizedServer(s *Server) *OptimizedServer {
	return &OptimizedServer{Server: s}
}

// FastHealthHandler is an optimized health check - zero allocations.
func FastHealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write(healthResponseBytes)
}

// FastInvoiceHandler handles invoices with optimized allocations.
func (s *OptimizedServer) FastInvoiceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write(methodNotAllowedBytes)
		return
	}

	// Read body with pooled buffer
	body, err := fastReadBody(r)
	if err != nil {
		fastWriteError(w, http.StatusBadRequest, "Failed to read body")
		return
	}

	// Get request struct from pool
	req := invoiceRequestPool.Get().(*dian.InvoiceRequest)
	defer func() {
		*req = dian.InvoiceRequest{} // Reset
		invoiceRequestPool.Put(req)
	}()

	// Parse JSON
	if err := json.Unmarshal(body, req); err != nil {
		fastWriteError(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Default type
	if req.Type == "" {
		req.Type = dian.DocInvoice
	}

	// Send to DIAN
	resp, err := s.client.Send(*req)
	if err != nil {
		fastWriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	fastWriteResponse(w, resp)
}

// FastStatusHandler handles status checks with optimizations.
func (s *OptimizedServer) FastStatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		w.Write(methodNotAllowedBytes)
		return
	}

	// Extract trackID efficiently
	path := r.URL.Path
	trackID := path[len("/api/v1/status/"):]
	if trackID == "" {
		trackID = r.URL.Query().Get("id")
	}
	if trackID == "" {
		fastWriteError(w, http.StatusBadRequest, "Track ID required")
		return
	}

	resp, err := s.client.GetStatus(trackID)
	if err != nil {
		fastWriteError(w, http.StatusInternalServerError, err.Error())
		return
	}

	fastWriteResponse(w, resp)
}

// fastReadBody reads request body with pooled buffer.
func fastReadBody(r *http.Request) ([]byte, error) {
	// For known small bodies, allocate exact size
	if r.ContentLength > 0 && r.ContentLength < 32768 {
		body := make([]byte, r.ContentLength)
		_, err := io.ReadFull(r.Body, body)
		return body, err
	}

	// For unknown size, use pooled buffer
	buf := bodyBufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer bodyBufferPool.Put(buf)

	_, err := io.Copy(buf, r.Body)
	if err != nil {
		return nil, err
	}

	// Return copy since buffer is recycled
	result := make([]byte, buf.Len())
	copy(result, buf.Bytes())
	return result, nil
}

// fastWriteResponse writes DIAN response with pooled buffer.
func fastWriteResponse(w http.ResponseWriter, resp *dian.Response) {
	buf := responseBufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer responseBufferPool.Put(buf)

	// Build JSON manually for speed (avoid reflection)
	buf.WriteString(`{"success":`)
	if resp.IsSuccess() {
		buf.WriteString("true")
	} else {
		buf.WriteString("false")
	}
	buf.WriteString(`,"status_code":"`)
	buf.WriteString(resp.StatusCode)
	buf.WriteString(`","status":"`)
	buf.WriteString(resp.StatusDescription)
	buf.WriteString(`"`)

	if resp.DocumentKey != "" {
		buf.WriteString(`,"document_key":"`)
		buf.WriteString(resp.DocumentKey)
		buf.WriteString(`","cufe":"`)
		buf.WriteString(resp.DocumentKey)
		buf.WriteString(`"`)
	}

	if resp.StatusMessage != "" {
		buf.WriteString(`,"message":"`)
		buf.WriteString(resp.StatusMessage)
		buf.WriteString(`"`)
	}

	if len(resp.ErrorMessages) > 0 {
		buf.WriteString(`,"errors":[`)
		for i, msg := range resp.ErrorMessages {
			if i > 0 {
				buf.WriteByte(',')
			}
			buf.WriteByte('"')
			buf.WriteString(msg)
			buf.WriteByte('"')
		}
		buf.WriteByte(']')
	}

	buf.WriteByte('}')

	// Set headers and write
	w.Header().Set("Content-Type", "application/json")
	if resp.IsPending() {
		w.WriteHeader(http.StatusAccepted)
	} else if resp.IsError() {
		w.WriteHeader(http.StatusUnprocessableEntity)
	}
	w.Write(buf.Bytes())
}

// fastWriteError writes error response with minimal allocations.
func fastWriteError(w http.ResponseWriter, status int, message string) {
	buf := responseBufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer responseBufferPool.Put(buf)

	buf.WriteString(`{"success":false,"message":"`)
	// Escape message for JSON
	for i := 0; i < len(message); i++ {
		c := message[i]
		switch c {
		case '"':
			buf.WriteString(`\"`)
		case '\\':
			buf.WriteString(`\\`)
		case '\n':
			buf.WriteString(`\n`)
		case '\r':
			buf.WriteString(`\r`)
		case '\t':
			buf.WriteString(`\t`)
		default:
			buf.WriteByte(c)
		}
	}
	buf.WriteString(`"}`)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(buf.Bytes())
}
