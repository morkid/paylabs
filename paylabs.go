package paylabs

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"paylabs/internal"
	"paylabs/lib"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Config configuration for the Paylabs SDK
type Config struct {
	BaseURL    string
	PrivateKey string
	PublicKey  string
	PartnerID  string
	HttpConfig lib.HttpConfig
}

// Paylabs Golang SDK
// This is a Go library to integrate your application with Paylabs.
// Learn More about Paylabs, see: https://paylabs.co.id/api-reference.html.
//
// Data Signing Rules:
//
//  1. Both Paylabs and Merchant each generate a pair of keys 2048 bits RSA (PKCS8 format). And both will exchanges public key (Not private key).
//     a. Merchant must send public key to Paylabs CS email (cs@paylabs.co.id)
//     b. Upon merchant activation, there will be an email sent to merchant containing public key from Paylabs.
//
//  2. Please do minify to the body request with the following rules:
//
//     - Remove from the JSON format content all the symbols and space related characters such as \n,\r,\t , .
//
//     - If the value of the field is null, then you don't have to include such fields in the creating signature process.
//
//  3. Prepare the strings:
//
//     stringContent: HTTPMethod:EndpointUrl:Lowercase(SHA256Hex(minify(body))):TimeStamp
//
//     HTTPMethod: POST
//
//     EndpointUrl: /payment/v2.1/va/create
//
//     TimeStamp: Request header's X-TIMESTAMP
//
//  4. Signing method:
//
//     X-SIGNATURE: Base64(SHA256withRSA(stringContent, privateKey))
type Paylabs struct {
	Config     Config
	httpClient *http.Client
}

// ValidateSignature validates the signature of a request.
func (p *Paylabs) ValidateSignature(signature, body string) error {
	return internal.SHA256WithRSAValidate(p.Config.PublicKey, body, signature)
}

func (p *Paylabs) request(path string, body any) (res *http.Response, err error) {
	requestID := uuid.New()
	date := time.Now()

	var jsonBody []byte
	var req *http.Request

	jsonBody, err = json.Marshal(body)

	out := map[string]any{}
	if err == nil {
		err = json.Unmarshal(jsonBody, &out)
	}

	if err == nil {
		out["requestId"] = requestID.String()
		out["merchantId"] = p.Config.PartnerID
		jsonBody, err = json.Marshal(out)
	}

	if err == nil {
		uri := fmt.Sprintf("%s%s", p.Config.BaseURL, path)
		req, err = http.NewRequest("POST", uri, bytes.NewReader(jsonBody))
	}

	if err == nil {
		req.Header.Add("Content-type", "application/json;charset=utf-8")
		req.Header.Add("X-Request-ID", requestID.String())
		req.Header.Add("X-Partner-ID", p.Config.PartnerID)
		req.Header.Add("X-Timestamp", date.Format(time.RFC3339Nano))
		req.Header.Add("X-Signature", p.signature(req.Method, req.URL.Path, out, date))

		res, err = p.client().Do(req)
	}

	return
}

func (p *Paylabs) signature(method, path string, body any, date time.Time) string {
	var output string
	jsonBody, err := json.Marshal(body)
	if err == nil {
		forms := []string{
			method,
			path,
			internal.SHA256Hex(string(jsonBody)),
			date.Format(time.RFC3339Nano),
		}
		strSign, err := internal.SHA256WithRSA(
			p.Config.PrivateKey, strings.Join(forms, ":"))
		if err == nil {
			output = strSign
		}
	}

	return output
}

func (p *Paylabs) client() *http.Client {
	if p.httpClient == nil {
		p.httpClient = lib.NewHTTPClient(p.Config.HttpConfig)
	}

	return p.httpClient
}

// New creates a new Paylabs instance with the provided configuration.
func New(config Config) *Paylabs {
	return &Paylabs{Config: config}
}
