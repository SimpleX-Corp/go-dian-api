package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Mock handler that simulates the full invoice flow
func mockInvoiceHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Read body
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		// 2. Parse JSON
		var req map[string]interface{}
		if err := json.Unmarshal(body, &req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		// 3. Build response
		resp := APIResponse{
			Success:     true,
			StatusCode:  "00",
			Status:      "Procesado Correctamente",
			DocumentKey: "cufe-12345",
			CUFE:        "cufe-12345",
		}

		// 4. Write response
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}

// BenchmarkJSONDecode benchmarks JSON request parsing.
func BenchmarkJSONDecode(b *testing.B) {
	jsonReq := []byte(`{
		"type": "01",
		"prefix": "SETP",
		"number": "990000001",
		"issuer": {"nit": "900123456", "dv": "7", "name": "Test Company SAS"},
		"customer": {"nit": "800987654", "name": "Customer SA"},
		"lines": [{"quantity": 1, "unit_code": "EA", "description": "Test", "unit_price": 1000000,
			"taxes": [{"type": "01", "percent": 19, "amount": 190000, "taxable_base": 1000000}]}]
	}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var req map[string]interface{}
		json.Unmarshal(jsonReq, &req)
	}
}

// BenchmarkJSONEncode benchmarks JSON response encoding.
func BenchmarkJSONEncode(b *testing.B) {
	resp := APIResponse{
		Success:     true,
		StatusCode:  "00",
		Status:      "Procesado Correctamente",
		DocumentKey: "cufe-abc123def456",
		CUFE:        "cufe-abc123def456",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		json.Marshal(resp)
	}
}

// BenchmarkHTTPHandler benchmarks the full HTTP handler.
func BenchmarkHTTPHandler(b *testing.B) {
	handler := mockInvoiceHandler()

	jsonReq := []byte(`{
		"type": "01",
		"prefix": "SETP",
		"number": "990000001",
		"issuer": {"nit": "900123456", "name": "Test"},
		"customer": {"nit": "800987654", "name": "Customer"},
		"lines": [{"quantity": 1, "unit_code": "EA", "description": "Test", "unit_price": 1000000}]
	}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/api/v1/invoices", bytes.NewReader(jsonReq))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
	}
}

// BenchmarkHTTPHandlerParallel benchmarks parallel HTTP requests.
func BenchmarkHTTPHandlerParallel(b *testing.B) {
	handler := mockInvoiceHandler()

	jsonReq := []byte(`{
		"type": "01",
		"prefix": "SETP",
		"number": "990000001",
		"issuer": {"nit": "900123456", "name": "Test"},
		"customer": {"nit": "800987654", "name": "Customer"},
		"lines": [{"quantity": 1, "unit_code": "EA", "description": "Test", "unit_price": 1000000}]
	}`)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			req := httptest.NewRequest("POST", "/api/v1/invoices", bytes.NewReader(jsonReq))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
		}
	})
}

// BenchmarkHealthCheck benchmarks health endpoint.
func BenchmarkHealthCheck(b *testing.B) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
	}
}

// BenchmarkWriteJSON benchmarks writeJSON helper.
func BenchmarkWriteJSON(b *testing.B) {
	data := map[string]interface{}{
		"success":      true,
		"status_code":  "00",
		"document_key": "cufe-12345",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		writeJSON(w, http.StatusOK, data)
	}
}

// BenchmarkBodyRead benchmarks request body reading.
func BenchmarkBodyRead(b *testing.B) {
	jsonReq := []byte(`{"type":"01","prefix":"SETP","number":"1","issuer":{"nit":"900123456"},"customer":{"nit":"800987654"},"lines":[]}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/", bytes.NewReader(jsonReq))
		body, _ := io.ReadAll(req.Body)
		req.Body.Close()
		_ = body
	}
}

// BenchmarkFastHealthCheck benchmarks optimized health endpoint.
func BenchmarkFastHealthCheck(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()
		FastHealthHandler(w, req)
	}
}

// BenchmarkFastWriteError benchmarks optimized error response.
func BenchmarkFastWriteError(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		fastWriteError(w, http.StatusBadRequest, "Test error message")
	}
}

// BenchmarkFastBodyRead benchmarks optimized body reading.
func BenchmarkFastBodyRead(b *testing.B) {
	jsonReq := []byte(`{"type":"01","prefix":"SETP","number":"1","issuer":{"nit":"900123456"},"customer":{"nit":"800987654"},"lines":[]}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("POST", "/", bytes.NewReader(jsonReq))
		body, _ := fastReadBody(req)
		req.Body.Close()
		_ = body
	}
}

// BenchmarkHealthComparison compares original vs optimized health.
func BenchmarkHealthComparison(b *testing.B) {
	originalHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	b.Run("Original", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest("GET", "/health", nil)
			w := httptest.NewRecorder()
			originalHandler.ServeHTTP(w, req)
		}
	})

	b.Run("Optimized", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			req := httptest.NewRequest("GET", "/health", nil)
			w := httptest.NewRecorder()
			FastHealthHandler(w, req)
		}
	})
}
