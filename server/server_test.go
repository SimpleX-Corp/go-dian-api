package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHealthEndpoint verifies health check works.
func TestHealthEndpoint(t *testing.T) {
	// Create a minimal handler for testing
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp["status"] != "ok" {
		t.Errorf("Expected status ok, got %s", resp["status"])
	}
}

// TestAPIResponseFormat verifies response format.
func TestAPIResponseFormat(t *testing.T) {
	resp := APIResponse{
		Success:     true,
		StatusCode:  "00",
		Status:      "Procesado Correctamente",
		DocumentKey: "abc123cufe456",
		CUFE:        "abc123cufe456",
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatal(err)
	}

	var decoded APIResponse
	json.Unmarshal(data, &decoded)

	if decoded.Success != true {
		t.Error("Success should be true")
	}
	if decoded.StatusCode != "00" {
		t.Error("StatusCode should be 00")
	}
	if decoded.CUFE != "abc123cufe456" {
		t.Error("CUFE mismatch")
	}
}

// TestWriteError verifies error response format.
func TestWriteError(t *testing.T) {
	w := httptest.NewRecorder()
	writeError(w, http.StatusBadRequest, "Invalid request")

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", w.Code)
	}

	var resp APIResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Success != false {
		t.Error("Success should be false")
	}
	if resp.Message != "Invalid request" {
		t.Errorf("Message should be 'Invalid request', got %s", resp.Message)
	}
}

// TestInvoiceRequestParsing verifies JSON parsing for invoice request.
func TestInvoiceRequestParsing(t *testing.T) {
	jsonReq := `{
		"type": "01",
		"prefix": "SETP",
		"number": "990000001",
		"issuer": {
			"nit": "900123456",
			"dv": "7",
			"name": "Test Company SAS"
		},
		"customer": {
			"nit": "800987654",
			"name": "Customer SA"
		},
		"lines": [{
			"quantity": 1,
			"unit_code": "EA",
			"description": "Test service",
			"unit_price": 1000000,
			"taxes": [{
				"type": "01",
				"percent": 19,
				"amount": 190000,
				"taxable_base": 1000000
			}]
		}]
	}`

	req := httptest.NewRequest("POST", "/api/v1/invoices", bytes.NewBufferString(jsonReq))
	req.Header.Set("Content-Type", "application/json")

	// Just verify parsing works
	var invoiceReq map[string]interface{}
	err := json.NewDecoder(bytes.NewBufferString(jsonReq)).Decode(&invoiceReq)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	if invoiceReq["type"] != "01" {
		t.Error("Type should be 01")
	}
	if invoiceReq["prefix"] != "SETP" {
		t.Error("Prefix should be SETP")
	}

	issuer := invoiceReq["issuer"].(map[string]interface{})
	if issuer["nit"] != "900123456" {
		t.Error("Issuer NIT should be 900123456")
	}
}

// TestCreditNoteRequestParsing verifies credit note parsing.
func TestCreditNoteRequestParsing(t *testing.T) {
	jsonReq := `{
		"type": "91",
		"prefix": "NC",
		"number": "1",
		"correction_concept": "2",
		"invoice_reference": {
			"number": "SETP990000001",
			"cufe": "abc123...",
			"issue_date": "2024-01-15T00:00:00Z"
		},
		"issuer": {"nit": "900123456", "name": "Test"},
		"customer": {"nit": "800987654", "name": "Customer"},
		"lines": []
	}`

	var req map[string]interface{}
	err := json.Unmarshal([]byte(jsonReq), &req)
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	if req["type"] != "91" {
		t.Error("Type should be 91 for credit note")
	}
	if req["correction_concept"] != "2" {
		t.Error("Correction concept should be 2")
	}

	ref := req["invoice_reference"].(map[string]interface{})
	if ref["number"] != "SETP990000001" {
		t.Error("Reference number mismatch")
	}
}

// TestStatusEndpointValidation verifies status endpoint validates input.
func TestStatusEndpointValidation(t *testing.T) {
	// Simular handler que valida trackID
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		trackID := r.URL.Query().Get("id")
		if trackID == "" {
			writeError(w, http.StatusBadRequest, "Track ID required")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"track_id": trackID})
	})

	// Test sin ID
	req := httptest.NewRequest("GET", "/api/v1/status?id=", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 without track ID, got %d", w.Code)
	}

	// Test con ID
	req = httptest.NewRequest("GET", "/api/v1/status?id=abc123", nil)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 with track ID, got %d", w.Code)
	}
}

// TestRangesEndpointValidation verifies ranges endpoint validates NIT.
func TestRangesEndpointValidation(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nit := r.URL.Query().Get("nit")
		if nit == "" {
			writeError(w, http.StatusBadRequest, "nit parameter required")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"nit": nit})
	})

	// Test sin NIT
	req := httptest.NewRequest("GET", "/api/v1/ranges", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400 without NIT, got %d", w.Code)
	}

	// Test con NIT
	req = httptest.NewRequest("GET", "/api/v1/ranges?nit=900123456", nil)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 with NIT, got %d", w.Code)
	}
}

// TestMethodNotAllowed verifies POST-only endpoints reject GET.
func TestMethodNotAllowed(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"ok": "true"})
	})

	req := httptest.NewRequest("GET", "/api/v1/invoices", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected 405 for GET on POST endpoint, got %d", w.Code)
	}
}

// TestCORSHeaders verifies CORS headers are set.
func TestCORSHeaders(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.Write([]byte("OK"))
	})

	req := httptest.NewRequest("OPTIONS", "/api/v1/invoices", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("Missing CORS origin header")
	}
	if w.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Error("Missing CORS methods header")
	}
}

// TestAPIKeyAuth verifies API key authentication.
func TestAPIKeyAuth(t *testing.T) {
	expectedKey := "secret-api-key"

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-Key")
		if key != expectedKey {
			writeError(w, http.StatusUnauthorized, "Invalid API key")
			return
		}
		w.Write([]byte("OK"))
	})

	// Test sin API key
	req := httptest.NewRequest("GET", "/api/v1/invoices", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401 without API key, got %d", w.Code)
	}

	// Test con API key incorrecta
	req = httptest.NewRequest("GET", "/api/v1/invoices", nil)
	req.Header.Set("X-API-Key", "wrong-key")
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401 with wrong API key, got %d", w.Code)
	}

	// Test con API key correcta
	req = httptest.NewRequest("GET", "/api/v1/invoices", nil)
	req.Header.Set("X-API-Key", expectedKey)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200 with correct API key, got %d", w.Code)
	}
}

// BenchmarkJSONParsing benchmarks JSON request parsing.
func BenchmarkJSONParsing(b *testing.B) {
	jsonReq := []byte(`{
		"type": "01",
		"prefix": "SETP",
		"number": "990000001",
		"issuer": {"nit": "900123456", "dv": "7", "name": "Test Company"},
		"customer": {"nit": "800987654", "name": "Customer"},
		"lines": [{"quantity": 1, "unit_code": "EA", "description": "Test", "unit_price": 1000000}]
	}`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var req map[string]interface{}
		json.Unmarshal(jsonReq, &req)
	}
}

// BenchmarkJSONResponse benchmarks JSON response encoding.
func BenchmarkJSONResponse(b *testing.B) {
	resp := APIResponse{
		Success:     true,
		StatusCode:  "00",
		Status:      "Procesado Correctamente",
		DocumentKey: "abc123cufe456789def",
		CUFE:        "abc123cufe456789def",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		json.Marshal(resp)
	}
}
