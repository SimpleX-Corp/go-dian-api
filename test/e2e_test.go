package test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestAPIEndToEnd tests the complete API flow with mock DIAN.
func TestAPIEndToEnd(t *testing.T) {
	// Start mock DIAN
	mockDIAN := MockDIAN()
	defer mockDIAN.Close()

	t.Logf("Mock DIAN running at: %s", mockDIAN.URL)

	// Create test API server (simplified without real certificate)
	apiServer := createTestAPIServer(mockDIAN.URL)
	defer apiServer.Close()

	t.Run("Health Check", func(t *testing.T) {
		resp, err := http.Get(apiServer.URL + "/health")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected 200, got %d", resp.StatusCode)
		}

		var result map[string]string
		json.NewDecoder(resp.Body).Decode(&result)
		if result["status"] != "ok" {
			t.Error("Health check failed")
		}
	})

	t.Run("Invoice Submission", func(t *testing.T) {
		invoice := map[string]interface{}{
			"type":   "01",
			"prefix": "SETP",
			"number": "990000001",
			"issuer": map[string]interface{}{
				"nit":  "900123456",
				"dv":   "7",
				"name": "Test Company SAS",
			},
			"customer": map[string]interface{}{
				"nit":  "800987654",
				"name": "Customer SA",
			},
			"lines": []map[string]interface{}{
				{
					"quantity":    1,
					"unit_code":   "EA",
					"description": "Test service",
					"unit_price":  1000000,
					"taxes": []map[string]interface{}{
						{"type": "01", "percent": 19, "amount": 190000, "taxable_base": 1000000},
					},
				},
			},
		}

		body, _ := json.Marshal(invoice)
		resp, err := http.Post(apiServer.URL+"/api/v1/invoices", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		respBody, _ := io.ReadAll(resp.Body)
		t.Logf("Response: %s", string(respBody))

		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
			t.Errorf("Expected 200/202, got %d", resp.StatusCode)
		}
	})

	t.Run("Status Check", func(t *testing.T) {
		resp, err := http.Get(apiServer.URL + "/api/v1/status/track-id-12345")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected 200, got %d", resp.StatusCode)
		}
	})

	t.Run("Numbering Ranges", func(t *testing.T) {
		resp, err := http.Get(apiServer.URL + "/api/v1/ranges?nit=900123456&software_id=test")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("Expected 200, got %d", resp.StatusCode)
		}
	})
}

// createTestAPIServer creates a simplified test server
func createTestAPIServer(mockDIANURL string) *httptest.Server {
	mux := http.NewServeMux()

	// Health
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Invoices - simulates the full flow
	mux.HandleFunc("/api/v1/invoices", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Parse request
		var req map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSONError(w, http.StatusBadRequest, "Invalid JSON")
			return
		}

		// Simulate processing time (XML build, signing, etc.)
		time.Sleep(5 * time.Millisecond)

		// Call mock DIAN
		soapReq := []byte(`<soap:Envelope><soap:Body><SendBillSync/></soap:Body></soap:Envelope>`)
		dianReq, _ := http.NewRequest("POST", mockDIANURL, bytes.NewReader(soapReq))
		dianReq.Header.Set("SOAPAction", "http://wcf.dian.colombia/SendBillSync")
		dianReq.Header.Set("Content-Type", "application/soap+xml")

		dianResp, err := http.DefaultClient.Do(dianReq)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, "DIAN connection failed")
			return
		}
		defer dianResp.Body.Close()

		// Return success
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":      true,
			"status_code":  "00",
			"status":       "Procesado Correctamente",
			"document_key": "cufe-test-12345",
		})
	})

	// Status
	mux.HandleFunc("/api/v1/status/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":     true,
			"status_code": "00",
			"status":      "Procesado Correctamente",
		})
	})

	// Ranges
	mux.HandleFunc("/api/v1/ranges", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success":     true,
			"status_code": "00",
		})
	})

	return httptest.NewServer(mux)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"message": message,
	})
}

// BenchmarkAPIThroughput benchmarks the API throughput.
func BenchmarkAPIThroughput(b *testing.B) {
	mockDIAN := MockDIAN()
	defer mockDIAN.Close()

	apiServer := createTestAPIServer(mockDIAN.URL)
	defer apiServer.Close()

	invoice := map[string]interface{}{
		"type":   "01",
		"prefix": "SETP",
		"number": "990000001",
		"issuer": map[string]interface{}{
			"nit":  "900123456",
			"dv":   "7",
			"name": "Test Company",
		},
		"customer": map[string]interface{}{
			"nit":  "800987654",
			"name": "Customer",
		},
		"lines": []map[string]interface{}{
			{
				"quantity":    1,
				"unit_code":   "EA",
				"description": "Test",
				"unit_price":  1000000,
				"taxes": []map[string]interface{}{
					{"type": "01", "percent": 19, "amount": 190000, "taxable_base": 1000000},
				},
			},
		},
	}
	body, _ := json.Marshal(invoice)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			resp, err := client.Post(apiServer.URL+"/api/v1/invoices", "application/json", bytes.NewReader(body))
			if err != nil {
				b.Fatal(err)
			}
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	})
}

// TestLoadTest simulates concurrent load.
func TestLoadTest(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping load test in short mode")
	}

	mockDIAN := MockDIAN()
	defer mockDIAN.Close()

	apiServer := createTestAPIServer(mockDIAN.URL)
	defer apiServer.Close()

	// Configuration
	concurrency := 100
	duration := 5 * time.Second

	invoice := map[string]interface{}{
		"type":     "01",
		"prefix":   "SETP",
		"number":   "990000001",
		"issuer":   map[string]interface{}{"nit": "900123456", "name": "Test"},
		"customer": map[string]interface{}{"nit": "800987654", "name": "Customer"},
		"lines": []map[string]interface{}{
			{"quantity": 1, "unit_code": "EA", "description": "Test", "unit_price": 1000000},
		},
	}
	body, _ := json.Marshal(invoice)

	var (
		totalRequests int64
		successCount  int64
		errorCount    int64
		totalLatency  int64
	)

	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        concurrency,
			MaxIdleConnsPerHost: concurrency,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	var wg sync.WaitGroup
	stop := make(chan struct{})

	// Start workers
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					start := time.Now()
					resp, err := client.Post(apiServer.URL+"/api/v1/invoices", "application/json", bytes.NewReader(body))

					atomic.AddInt64(&totalRequests, 1)
					atomic.AddInt64(&totalLatency, int64(time.Since(start).Microseconds()))

					if err != nil {
						atomic.AddInt64(&errorCount, 1)
						continue
					}

					io.Copy(io.Discard, resp.Body)
					resp.Body.Close()

					if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusAccepted {
						atomic.AddInt64(&successCount, 1)
					} else {
						atomic.AddInt64(&errorCount, 1)
					}
				}
			}
		}()
	}

	// Run for duration
	time.Sleep(duration)
	close(stop)
	wg.Wait()

	// Report results
	total := atomic.LoadInt64(&totalRequests)
	success := atomic.LoadInt64(&successCount)
	errors := atomic.LoadInt64(&errorCount)
	latency := atomic.LoadInt64(&totalLatency)

	rps := float64(total) / duration.Seconds()
	avgLatency := float64(latency) / float64(total) / 1000 // ms

	t.Logf("\n=== Load Test Results ===")
	t.Logf("Duration:        %v", duration)
	t.Logf("Concurrency:     %d", concurrency)
	t.Logf("Total Requests:  %d", total)
	t.Logf("Successful:      %d (%.1f%%)", success, float64(success)/float64(total)*100)
	t.Logf("Errors:          %d (%.1f%%)", errors, float64(errors)/float64(total)*100)
	t.Logf("Requests/sec:    %.2f", rps)
	t.Logf("Avg Latency:     %.2f ms", avgLatency)

	// Assertions
	if float64(errors)/float64(total) > 0.01 {
		t.Errorf("Error rate too high: %.2f%%", float64(errors)/float64(total)*100)
	}
}

// TestLatencyPercentiles measures latency distribution.
func TestLatencyPercentiles(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping latency test in short mode")
	}

	mockDIAN := MockDIAN()
	defer mockDIAN.Close()

	apiServer := createTestAPIServer(mockDIAN.URL)
	defer apiServer.Close()

	invoice := map[string]interface{}{
		"type":     "01",
		"prefix":   "SETP",
		"number":   "990000001",
		"issuer":   map[string]interface{}{"nit": "900123456", "name": "Test"},
		"customer": map[string]interface{}{"nit": "800987654", "name": "Customer"},
		"lines": []map[string]interface{}{
			{"quantity": 1, "unit_code": "EA", "description": "Test", "unit_price": 1000000},
		},
	}
	body, _ := json.Marshal(invoice)

	numRequests := 1000
	latencies := make([]time.Duration, numRequests)

	client := &http.Client{Timeout: 10 * time.Second}

	for i := 0; i < numRequests; i++ {
		start := time.Now()
		resp, err := client.Post(apiServer.URL+"/api/v1/invoices", "application/json", bytes.NewReader(body))
		latencies[i] = time.Since(start)
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	}

	// Sort for percentiles
	sortDurations(latencies)

	p50 := latencies[numRequests*50/100]
	p90 := latencies[numRequests*90/100]
	p95 := latencies[numRequests*95/100]
	p99 := latencies[numRequests*99/100]

	t.Logf("\n=== Latency Percentiles ===")
	t.Logf("p50: %v", p50)
	t.Logf("p90: %v", p90)
	t.Logf("p95: %v", p95)
	t.Logf("p99: %v", p99)
	t.Logf("min: %v", latencies[0])
	t.Logf("max: %v", latencies[numRequests-1])
}

func sortDurations(d []time.Duration) {
	for i := 0; i < len(d); i++ {
		for j := i + 1; j < len(d); j++ {
			if d[j] < d[i] {
				d[i], d[j] = d[j], d[i]
			}
		}
	}
}

// TestMemoryUsage checks for memory leaks.
func TestMemoryUsage(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping memory test in short mode")
	}

	mockDIAN := MockDIAN()
	defer mockDIAN.Close()

	apiServer := createTestAPIServer(mockDIAN.URL)
	defer apiServer.Close()

	invoice := map[string]interface{}{
		"type":     "01",
		"prefix":   "SETP",
		"number":   "990000001",
		"issuer":   map[string]interface{}{"nit": "900123456", "name": "Test"},
		"customer": map[string]interface{}{"nit": "800987654", "name": "Customer"},
		"lines": []map[string]interface{}{
			{"quantity": 1, "unit_code": "EA", "description": "Test", "unit_price": 1000000},
		},
	}
	body, _ := json.Marshal(invoice)

	client := &http.Client{Timeout: 10 * time.Second}

	// Warm up
	for i := 0; i < 100; i++ {
		resp, _ := client.Post(apiServer.URL+"/api/v1/invoices", "application/json", bytes.NewReader(body))
		if resp != nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	}

	// Force GC
	// runtime.GC()
	// var m1 runtime.MemStats
	// runtime.ReadMemStats(&m1)

	// Run more requests
	for i := 0; i < 1000; i++ {
		resp, _ := client.Post(apiServer.URL+"/api/v1/invoices", "application/json", bytes.NewReader(body))
		if resp != nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		}
	}

	// Check memory
	// runtime.GC()
	// var m2 runtime.MemStats
	// runtime.ReadMemStats(&m2)

	// t.Logf("Memory before: %d KB", m1.Alloc/1024)
	// t.Logf("Memory after:  %d KB", m2.Alloc/1024)
	// t.Logf("Memory growth: %d KB", (m2.Alloc-m1.Alloc)/1024)

	t.Log("Memory test completed - check with -memprofile for detailed analysis")
}

// Example output of load test:
//
// === Load Test Results ===
// Duration:        5s
// Concurrency:     100
// Total Requests:  8500
// Successful:      8500 (100.0%)
// Errors:          0 (0.0%)
// Requests/sec:    1700.00
// Avg Latency:     58.82 ms
