// Package test provides mock DIAN server for testing.
package test

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"
)

// MockDIAN creates a mock DIAN server that responds like the real one.
func MockDIAN() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate DIAN response time (50-200ms)
		time.Sleep(50 * time.Millisecond)

		body, _ := io.ReadAll(r.Body)
		bodyStr := string(body)

		// Determine response based on SOAP action
		soapAction := r.Header.Get("SOAPAction")

		w.Header().Set("Content-Type", "application/soap+xml; charset=utf-8")

		switch {
		case strings.Contains(soapAction, "SendBillSync"):
			writeSendBillResponse(w, bodyStr)
		case strings.Contains(soapAction, "SendBillAsync"):
			writeAsyncResponse(w, bodyStr)
		case strings.Contains(soapAction, "GetStatus"):
			writeStatusResponse(w)
		case strings.Contains(soapAction, "GetNumberingRange"):
			writeRangesResponse(w)
		default:
			writeErrorResponse(w, "Unknown action")
		}
	}))
}

func writeSendBillResponse(w http.ResponseWriter, body string) {
	// Extract invoice number from request for CUFE generation
	cufe := "a1b2c3d4e5f6789012345678901234567890123456789012345678901234567890123456789012345678901234"

	response := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<soap:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-envelope">
  <soap:Body>
    <SendBillSyncResponse xmlns="http://wcf.dian.colombia">
      <SendBillSyncResult>
        <b:IsValid xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">true</b:IsValid>
        <b:StatusCode xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">00</b:StatusCode>
        <b:StatusDescription xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">Procesado Correctamente</b:StatusDescription>
        <b:StatusMessage xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">Documento procesado exitosamente</b:StatusMessage>
        <b:XmlDocumentKey xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">%s</b:XmlDocumentKey>
        <b:ErrorMessage xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse" xmlns:c="http://schemas.microsoft.com/2003/10/Serialization/Arrays"/>
      </SendBillSyncResult>
    </SendBillSyncResponse>
  </soap:Body>
</soap:Envelope>`, cufe)

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(response))
}

func writeAsyncResponse(w http.ResponseWriter, body string) {
	response := `<?xml version="1.0" encoding="UTF-8"?>
<soap:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-envelope">
  <soap:Body>
    <SendBillAsyncResponse xmlns="http://wcf.dian.colombia">
      <SendBillAsyncResult>
        <b:IsValid xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">true</b:IsValid>
        <b:StatusCode xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">66</b:StatusCode>
        <b:StatusDescription xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">En proceso de validación</b:StatusDescription>
        <b:XmlDocumentKey xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">track-id-12345</b:XmlDocumentKey>
      </SendBillAsyncResult>
    </SendBillAsyncResponse>
  </soap:Body>
</soap:Envelope>`

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(response))
}

func writeStatusResponse(w http.ResponseWriter) {
	response := `<?xml version="1.0" encoding="UTF-8"?>
<soap:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-envelope">
  <soap:Body>
    <GetStatusResponse xmlns="http://wcf.dian.colombia">
      <GetStatusResult>
        <b:IsValid xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">true</b:IsValid>
        <b:StatusCode xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">00</b:StatusCode>
        <b:StatusDescription xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">Procesado Correctamente</b:StatusDescription>
      </GetStatusResult>
    </GetStatusResponse>
  </soap:Body>
</soap:Envelope>`

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(response))
}

func writeRangesResponse(w http.ResponseWriter) {
	response := `<?xml version="1.0" encoding="UTF-8"?>
<soap:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-envelope">
  <soap:Body>
    <GetNumberingRangeResponse xmlns="http://wcf.dian.colombia">
      <GetNumberingRangeResult>
        <b:IsValid xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">true</b:IsValid>
        <b:StatusCode xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">00</b:StatusCode>
        <b:StatusDescription xmlns:b="http://schemas.datacontract.org/2004/07/DianResponse">Operación exitosa</b:StatusDescription>
      </GetNumberingRangeResult>
    </GetNumberingRangeResponse>
  </soap:Body>
</soap:Envelope>`

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(response))
}

func writeErrorResponse(w http.ResponseWriter, message string) {
	response := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<soap:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-envelope">
  <soap:Body>
    <soap:Fault>
      <soap:Code><soap:Value>soap:Receiver</soap:Value></soap:Code>
      <soap:Reason><soap:Text>%s</soap:Text></soap:Reason>
    </soap:Fault>
  </soap:Body>
</soap:Envelope>`, message)

	w.WriteHeader(http.StatusInternalServerError)
	w.Write([]byte(response))
}
