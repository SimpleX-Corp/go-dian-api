module github.com/SimpleX-Corp/go-dian-api

go 1.26.1

replace github.com/SimpleX-Corp/go-dian => ../go-dian

replace github.com/SimpleX-Corp/go-xades-dian => ../go-xades-dian

replace github.com/SimpleX-Corp/go-wssecurity => ../go-wssecurity

replace github.com/SimpleX-Corp/go-soap-builder => ../go-soap-builder

replace github.com/SimpleX-Corp/go-dian-client => ../go-dian-client

require github.com/SimpleX-Corp/go-dian v0.0.0-00010101000000-000000000000

require (
	github.com/SimpleX-Corp/go-dian-client v0.0.0 // indirect
	github.com/SimpleX-Corp/go-soap-builder v0.0.0 // indirect
	github.com/SimpleX-Corp/go-wssecurity v0.0.0 // indirect
	github.com/SimpleX-Corp/go-xades-dian v0.0.0 // indirect
	golang.org/x/crypto v0.25.0 // indirect
	software.sslmate.com/src/go-pkcs12 v0.7.0 // indirect
)
