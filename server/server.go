// Package server implements the HTTP server and routing.
package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/SimpleX-Corp/go-dian"
	"github.com/SimpleX-Corp/go-dian-api/config"
)

// Server is the HTTP server.
type Server struct {
	cfg        *config.Config
	httpServer *http.Server
	client     *dian.Client
	env        dian.Environment
}

// New creates a new server.
func New(cfg *config.Config) (*Server, error) {
	var client *dian.Client
	var err error

	// Determine environment
	env := dian.Habilitacion
	if cfg.IsProduction() {
		env = dian.Produccion
	}

	// Create DIAN client if not multi-tenant
	if !cfg.MultiTenant {
		if cfg.IsPTMode() {
			// PT mode: separate certificates for WS-Security (PT) and XAdES (client)
			client, err = dian.NewClientPT(
				cfg.PTCertPath, cfg.PTCertPass, // PT cert for WS-Security
				cfg.CertPath, cfg.CertPass,     // Client cert for XAdES
				env,
			)
		} else {
			// SP mode: single certificate for everything
			client, err = dian.NewClient(cfg.CertPath, cfg.CertPass, env)
		}
		if err != nil {
			return nil, fmt.Errorf("failed to create DIAN client: %w", err)
		}
	}

	s := &Server{
		cfg:    cfg,
		client: client,
		env:    env,
	}

	mux := http.NewServeMux()
	s.registerRoutes(mux)

	s.httpServer = &http.Server{
		Addr:         cfg.Address,
		Handler:      s.middleware(mux),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	return s, nil
}

// Start starts the HTTP server.
func (s *Server) Start() error {
	return s.httpServer.ListenAndServe()
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	s.httpServer.Shutdown(ctx)
	if s.client != nil {
		s.client.Close()
	}
}

func (s *Server) registerRoutes(mux *http.ServeMux) {
	// Health check - optimized, zero allocation
	mux.HandleFunc("/health", FastHealthHandler)

	// API v1 - use optimized handlers
	opt := &OptimizedServer{Server: s}
	mux.HandleFunc("/api/v1/invoices", opt.FastInvoiceHandler)
	mux.HandleFunc("/api/v1/credit-notes", s.handleCreditNotes)
	mux.HandleFunc("/api/v1/debit-notes", s.handleDebitNotes)
	mux.HandleFunc("/api/v1/status/", opt.FastStatusHandler)
	mux.HandleFunc("/api/v1/ranges", s.handleRanges)
	mux.HandleFunc("/api/v1/certificate", s.handleCertificate)
	mux.HandleFunc("/api/v1/environment", s.handleEnvironment)
}

func (s *Server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// CORS
		origin := "*"
		if len(s.cfg.CORSOrigins) > 0 && s.cfg.CORSOrigins[0] != "*" {
			origin = s.cfg.CORSOrigins[0]
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		// API Key auth (if configured)
		if s.cfg.APIKey != "" && !strings.HasPrefix(r.URL.Path, "/health") {
			key := r.Header.Get("X-API-Key")
			if key == "" {
				key = r.Header.Get("Authorization")
				key = strings.TrimPrefix(key, "Bearer ")
			}
			if key != s.cfg.APIKey {
				writeError(w, http.StatusUnauthorized, "Invalid API key")
				return
			}
		}

		// Logging
		start := time.Now()
		log.Printf("%s %s", r.Method, r.URL.Path)

		next.ServeHTTP(w, r)

		log.Printf("%s %s completed in %v", r.Method, r.URL.Path, time.Since(start))
	})
}

// Health check
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// POST /api/v1/invoices
func (s *Server) handleInvoices(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req dian.InvoiceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	// Default to invoice type
	if req.Type == "" {
		req.Type = dian.DocInvoice
	}

	resp, err := s.client.Send(req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DIAN error: "+err.Error())
		return
	}

	writeResponse(w, resp)
}

// POST /api/v1/credit-notes
func (s *Server) handleCreditNotes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req dian.CreditNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	resp, err := s.client.SendCreditNote(req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DIAN error: "+err.Error())
		return
	}

	writeResponse(w, resp)
}

// POST /api/v1/debit-notes
func (s *Server) handleDebitNotes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req dian.DebitNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}

	resp, err := s.client.SendDebitNote(req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DIAN error: "+err.Error())
		return
	}

	writeResponse(w, resp)
}

// GET /api/v1/status/{trackID}
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	trackID := strings.TrimPrefix(r.URL.Path, "/api/v1/status/")
	if trackID == "" {
		trackID = r.URL.Query().Get("id")
	}
	if trackID == "" {
		writeError(w, http.StatusBadRequest, "Track ID required")
		return
	}

	resp, err := s.client.GetStatus(trackID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DIAN error: "+err.Error())
		return
	}

	writeResponse(w, resp)
}

// GET /api/v1/ranges?nit=...&software_id=...
func (s *Server) handleRanges(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	nit := r.URL.Query().Get("nit")
	nitProvider := r.URL.Query().Get("nit_provider")
	softwareID := r.URL.Query().Get("software_id")

	if nit == "" {
		writeError(w, http.StatusBadRequest, "nit parameter required")
		return
	}
	if nitProvider == "" {
		nitProvider = nit
	}

	resp, err := s.client.GetNumberingRange(nit, nitProvider, softwareID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "DIAN error: "+err.Error())
		return
	}

	writeResponse(w, resp)
}

// GET /api/v1/certificate
func (s *Server) handleCertificate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	info := s.client.CertificateInfo()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"subject":       info.Subject,
		"issuer":        info.Issuer,
		"serial_number": info.SerialNumber,
		"valid":         info.IsValid,
		"expired":       info.IsExpired,
	})
}

// GET /api/v1/environment
func (s *Server) handleEnvironment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	envName := "habilitacion"
	envURL := "https://vpfe-hab.dian.gov.co/WcfDianCustomerServices.svc"
	envDescription := "Testing/Certification environment"

	if s.env == dian.Produccion {
		envName = "produccion"
		envURL = "https://vpfe.dian.gov.co/WcfDianCustomerServices.svc"
		envDescription = "Production environment"
	}

	// Mode info
	mode := "SP"
	modeDescription := "Software Propio - Single certificate for XAdES and WS-Security"
	if s.cfg.IsPTMode() {
		mode = "PT"
		modeDescription = "Proveedor Tecnológico - PT cert for WS-Security, client cert for XAdES"
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"environment": envName,
		"endpoint":    envURL,
		"description": envDescription,
		"mode":        mode,
		"mode_description": modeDescription,
		"available_environments": []map[string]string{
			{
				"name":        "habilitacion",
				"endpoint":    "https://vpfe-hab.dian.gov.co/WcfDianCustomerServices.svc",
				"description": "Testing/Certification - Use for development and DIAN certification process",
			},
			{
				"name":        "produccion",
				"endpoint":    "https://vpfe.dian.gov.co/WcfDianCustomerServices.svc",
				"description": "Production - Use for real invoices after DIAN approval",
			},
		},
		"available_modes": []map[string]string{
			{
				"name":        "SP",
				"description": "Software Propio - Your company's own invoicing software",
				"certificates": "1 certificate (company) for both XAdES and WS-Security",
			},
			{
				"name":        "PT",
				"description": "Proveedor Tecnológico - Invoice on behalf of other companies",
				"certificates": "2 certificates: PT cert (WS-Security) + Client cert (XAdES)",
			},
		},
	})
}

// Response helpers

type APIResponse struct {
	Success     bool     `json:"success"`
	StatusCode  string   `json:"status_code,omitempty"`
	Status      string   `json:"status,omitempty"`
	Message     string   `json:"message,omitempty"`
	DocumentKey string   `json:"document_key,omitempty"`
	CUFE        string   `json:"cufe,omitempty"`
	Errors      []string `json:"errors,omitempty"`
}

func writeResponse(w http.ResponseWriter, resp *dian.Response) {
	apiResp := APIResponse{
		Success:     resp.IsSuccess(),
		StatusCode:  resp.StatusCode,
		Status:      resp.StatusDescription,
		Message:     resp.StatusMessage,
		DocumentKey: resp.DocumentKey,
		CUFE:        resp.DocumentKey,
		Errors:      resp.ErrorMessages,
	}

	status := http.StatusOK
	if resp.IsPending() {
		status = http.StatusAccepted
	} else if resp.IsError() {
		status = http.StatusUnprocessableEntity
	}

	writeJSON(w, status, apiResp)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, APIResponse{
		Success: false,
		Message: message,
	})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
